// realityd is the composition root of the decoupled Reality ecosystem.
//
// It selects concrete adapters behind ports interfaces and injects them into
// app.Service — the only place adapters are named. Ecosystem entrypoints
// (REST here, future MCP/workers) reuse the same app.Service core.
//
// Default isolated dev port: 127.0.0.1:8090 — deliberately NOT the original
// testnet gateway (8080) or node RPC (26657).
package main

import (
	"database/sql"
	"flag"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	_ "github.com/lib/pq" // PostgreSQL driver

	"github.com/pokd/pokd/services/reality/adapters/anchor"
	"github.com/pokd/pokd/services/reality/adapters/chain"
	"github.com/pokd/pokd/services/reality/adapters/events"
	"github.com/pokd/pokd/services/reality/adapters/payment"
	"github.com/pokd/pokd/services/reality/adapters/store"
	"github.com/pokd/pokd/services/reality/api"
	"github.com/pokd/pokd/services/reality/app"
	"github.com/pokd/pokd/services/reality/ports"
)

func main() {
	listen := flag.String("listen", "127.0.0.1:8090", "listen address")
	storeKind := flag.String("store", "file", "store adapter: mem|file|postgres")
	storeFile := flag.String("file", "reality-store.json", "file store path (store=file)")
	dbConn := flag.String("db", "", "postgres connection string (store=postgres)")
	rpcURL := flag.String("rpc", "", "CometBFT RPC URL, e.g. http://127.0.0.1:26657 (empty = off-chain mode)")
	fakeChain := flag.Bool("fake-chain", false, "use in-memory fake chain adapter (dev/tests only)")
	token := flag.String("token", "", "optional shared API token (X-POKD-Token)")
	secretsFlag := flag.String("provider-secrets", "", "comma list provider=secret for webhook HMAC")
	anchorKind := flag.String("anchor", "off", "anchor adapter: off|fake|cosmos (real PKD chain PER anchoring)")
	anchorKey := flag.String("anchor-key", "", "anchor account secp256k1 private key hex (anchor=cosmos)")
	anchorIssuer := flag.String("anchor-issuer-did", "did:pokd:reality-anchor", "issuer DID for anchored PER definitions")
	anchorJurisdiction := flag.String("anchor-jurisdiction", "CH", "issuer jurisdiction ISO alpha-2")
	anchorDebugTx := flag.String("anchor-debug-txfile", "", "dev diagnostics: write last broadcast tx hex to this file")
	flag.Parse()

	tokenVal := *token
	if tokenVal == "" {
		tokenVal = os.Getenv("POKD_REALITY_TOKEN")
	}
	if tokenVal == "" && !isLoopbackListen(*listen) {
		log.Fatalf("refusing to listen on non-loopback %q without -token/$POKD_REALITY_TOKEN", *listen)
	}

	// --- store adapter ---
	var st ports.Store
	switch *storeKind {
	case "mem":
		st = store.NewMemStore()
	case "file":
		fs, err := store.NewFileStore(*storeFile)
		if err != nil {
			log.Fatalf("file store: %v", err)
		}
		st = fs
	case "postgres":
		if *dbConn == "" {
			log.Fatal("-db connection string required for postgres store")
		}
		db, err := sql.Open("postgres", *dbConn)
		if err != nil {
			log.Fatalf("postgres: %v", err)
		}
		db.SetMaxOpenConns(10)
		ss, err := store.NewSQLStore(db, "postgres")
		if err != nil {
			log.Fatalf("sql store: %v", err)
		}
		st = ss
	default:
		log.Fatalf("unknown -store %q", *storeKind)
	}

	// --- payment adapter ---
	secrets := map[string]string{}
	for _, kv := range strings.Split(*secretsFlag, ",") {
		kv = strings.TrimSpace(kv)
		if kv == "" {
			continue
		}
		k, v, ok := strings.Cut(kv, "=")
		if ok {
			secrets[strings.TrimSpace(k)] = v
		}
	}
	var payments *payment.ManualAdapter
	if *storeKind == "file" && *storeFile != "" {
		payPath := filepath.Join(filepath.Dir(*storeFile), "reality-payments.json")
		p, err := payment.NewManualAdapterWithState(secrets, payPath)
		if err != nil {
			log.Fatalf("manual payment state: %v", err)
		}
		payments = p
	} else {
		payments = payment.NewManualAdapter(secrets)
	}
	if os.Getenv("REALITY_ALLOW_INSECURE_DEV") == "1" {
		if !isLoopbackListen(*listen) {
			log.Fatal("REALITY_ALLOW_INSECURE_DEV=1 is forbidden when listening on non-loopback address")
		}
		payments.AllowInsecureDev = true
		log.Println("WARNING: REALITY_ALLOW_INSECURE_DEV=1 (webhooks accept unsigned provider — local dev only)")
	}

	// --- application service (domain logic over ports only) ---
	svc := app.NewService(st, payments, events.NewMemoryBus())

	// --- chain adapter (optional ecosystem dependency) ---
	chainName := "off-chain (none)"
	if *rpcURL != "" {
		svc.Chain = &chain.CosmosAdapter{RPCURL: *rpcURL}
		chainName = "cosmos-rpc " + *rpcURL
	} else if *fakeChain {
		svc.Chain = chain.NewFakeAdapter("pokd-reality-dev")
		chainName = "fake (dev only)"
	}

	// --- anchor adapter (optional ecosystem dependency) ---
	anchorName := "off"
	switch *anchorKind {
	case "off":
	case "fake":
		svc.Anchor = anchor.NewFakeAnchor("fake-anchor-dev")
		anchorName = "fake(dev)"
	case "cosmos":
		if *anchorKey == "" {
			log.Fatal("-anchor-key required for anchor=cosmos")
		}
		ca := &anchor.CosmosAnchor{
			RPCURL: *rpcURL, IssuerDID: *anchorIssuer,
			Jurisdiction: *anchorJurisdiction, PrivKeyHex: *anchorKey,
			DebugTxFile: *anchorDebugTx,
		}
		if *rpcURL == "" {
			log.Fatal("-rpc required for anchor=cosmos")
		}
		if addr, err := ca.SignerAddress(); err == nil {
			log.Printf("anchor signer address: %s issuer: %s", addr, *anchorIssuer)
		}
		svc.Anchor = ca
		anchorName = "cosmos"
	default:
		log.Fatalf("unknown -anchor %q", *anchorKind)
	}

	// --- transport ---
	srv := api.NewServer(svc)
	srv.Config.Token = tokenVal

	httpSrv := &http.Server{ //nolint:gosec // timeouts configured
		Addr:              *listen,
		Handler:           srv.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       120 * time.Second,
	}
	log.Printf("pokd-reality listening on %s | store=%s chain=%s payment=manual-hmac bus=memory anchor=%s profile=D(no EVM)",
		*listen, *storeKind, chainName, anchorName)
	log.Fatal(httpSrv.ListenAndServe())
}

func isLoopbackListen(addr string) bool {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return false
	}
	if strings.EqualFold(host, "localhost") {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}
