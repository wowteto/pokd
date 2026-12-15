// realityd runs the POKD Reality MVP service (AI Network v4 Phase 2).
//
// Default isolated dev port is 127.0.0.1:8090 — deliberately NOT the original
// testnet gateway port (8080) or node RPC (26657).
package main

import (
	"flag"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	_ "github.com/lib/pq" // PostgreSQL driver (registered for -store postgres)

	"github.com/pokd/pokd/services/reality"
)

func main() {
	listen := flag.String("listen", "127.0.0.1:8090", "listen address")
	storeKind := flag.String("store", "file", "store: mem|file|postgres")
	storeFile := flag.String("file", "reality-store.json", "file store path (store=file)")
	dbConn := flag.String("db", "", "postgres connection string (store=postgres)")
	rpcURL := flag.String("rpc", "", "CometBFT RPC URL, e.g. http://127.0.0.1:26657 (empty = off-chain mode)")
	fakeChain := flag.Bool("fake-chain", false, "use in-memory fake chain adapter (dev/tests only)")
	token := flag.String("token", "", "optional shared API token (X-POKD-Token)")
	secretsFlag := flag.String("provider-secrets", "", "comma list provider=secret for webhook HMAC")
	flag.Parse()

	var store reality.Store
	var err error
	switch *storeKind {
	case "mem":
		store = reality.NewMemStore()
	case "file":
		fs, ferr := reality.NewFileStore(*storeFile)
		if ferr != nil {
			log.Fatalf("file store: %v", ferr)
		}
		store = fs
	case "postgres":
		if *dbConn == "" {
			log.Fatal("-db connection string required for postgres store")
		}
		db, derr := sqlOpen(*dbConn)
		if derr != nil {
			log.Fatalf("postgres: %v", derr)
		}
		ss, serr := reality.NewSQLStore(db, "postgres")
		if serr != nil {
			log.Fatalf("sql store: %v", serr)
		}
		store = ss
	default:
		log.Fatalf("unknown -store %q", *storeKind)
	}
	_ = err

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
	payments := reality.NewManualAdapter(secrets)
	if os.Getenv("REALITY_ALLOW_INSECURE_DEV") == "1" {
		payments.AllowInsecureDev = true
		log.Println("WARNING: REALITY_ALLOW_INSECURE_DEV=1 (webhooks accept unsigned provider — local dev only)")
	}

	srv := reality.NewServer(store, payments)
	srv.Config.Token = *token
	if *rpcURL != "" {
		srv.Chain = &reality.CosmosAdapter{RPCURL: *rpcURL}
	} else if *fakeChain {
		srv.Chain = reality.NewFakeAdapter("pokd-reality-dev")
	}

	httpSrv := &http.Server{
		Addr:              *listen,
		Handler:           srv.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       120 * time.Second,
	}
	log.Printf("pokd-reality listening on %s (store=%s, profile D: no EVM)", *listen, *storeKind)
	log.Fatal(httpSrv.ListenAndServe())
}
