// mobilegw is the PC-side relay gateway for Android mobile verifiers.
//
// The Android app holds its own Ed25519 key and signs attestations; this
// gateway verifies signatures and relays the corresponding chain transactions
// using a funded relayer account (the chain protocol treats the Ed25519
// signature as the authority). It also proxies CometBFT RPC reads (status,
// validators, block) so the device can perform real verification work.
package main

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"math/big"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	verttypes "github.com/pokd/pokd/chain/x/verification/types"

	settloadapters "github.com/pokd/pokd/services/settlement-adapters"
)

const (
	maxSeenWebhookEvents = 50000
	cliTimeout           = 30 * time.Second
)

type gateway struct {
	pokdd          string
	home           string
	chainID        string
	node           string // tcp://host:port for CLI
	rpcHTTP        string // http://host:port for RPC proxy
	owner          string // relayer account address (from keyring)
	account        string // keyring account name used for relayed txs
	keyringBackend string
	fees           string
	feeGranter     string
	gas            string
	webhookSecret  string
	// webhookSecrets optionally maps providerID -> HMAC secret (audit
	// R3-08). When non-empty, webhooks verify per-provider and unknown
	// providers are rejected; the single shared secret then does not
	// authenticate any provider.
	webhookSecrets    map[string]string
	strictWebhooks    bool
	seenWebhookEvents map[string]bool
	seenWebhookOrder  []string
	authToken         string // shared API token; empty = no client auth (loopback devnet only)

	// EVM confirmation rail (audit F-02): disabled unless evmRPC is pinned by
	// the operator. Client-supplied RPC URLs are never used.
	evmRPC            string
	evmChainID        string
	evmConfirmations  int64
	erc20Contracts    map[string]string // uppercase currency -> pinned EVM ERC-20 token contract
	consumedEVMHashes map[string]string // lower(txHash) -> settlementID

	stateFile  string
	httpClient *http.Client

	// Optional overrides for deterministic unit tests.
	runTxFn func(args ...string) (map[string]any, error)
	queryFn func(args ...string) (map[string]any, error)
	evmFn   func(ctx context.Context, txHash, expectedTo, expectedFrom string, minAmount *big.Int, tokenContract string) (string, error)

	txMu  sync.Mutex // serialize relayer account sequence across concurrent requests
	mu    sync.Mutex
	tasks map[string]*taskInfo // by task id
}

type taskInfo struct {
	TaskID    string   `json:"task_id"`
	TaskType  string   `json:"task_type"`
	InputHash []byte   `json:"input_hash"`
	Epoch     uint64   `json:"epoch"`
	Assigned  [][]byte `json:"assigned"`
	Deadline  int64    `json:"deadline_height"`
}

type persistedState struct {
	Tasks             map[string]*taskInfo `json:"tasks"`
	ConsumedEVMHashes map[string]string    `json:"consumed_evm_hashes"`
	SeenWebhookOrder  []string             `json:"seen_webhook_events"`
}

func main() {
	pokdd := flag.String("pokdd", "build/pokdd.exe", "path to pokdd binary")
	home := flag.String("home", "build/localnet/node0", "node home (relayer keyring)")
	chainID := flag.String("chain-id", "pokd-localnet-1", "chain id")
	node := flag.String("node", "tcp://127.0.0.1:26657", "node address for CLI")
	rpcHTTP := flag.String("rpc", "http://127.0.0.1:26657", "CometBFT RPC HTTP base URL")
	listen := flag.String("listen", "127.0.0.1:8080", "listen address")
	account := flag.String("account", "validator", "relayer account name in keyring")
	keyringBackend := flag.String("keyring-backend", "test", "keyring backend (test, os, file)")
	fees := flag.String("fees", "1000upokd", "transaction fee passed to pokdd tx")
	feeGranter := flag.String("fee-granter", "", "optional x/feegrant granter address for relayed txs")
	gas := flag.String("gas", "400000", "gas limit per transaction")
	stateFile := flag.String("state-file", "", "durable state file path (default: <home>/mobilegw-state.json when -home is non-empty)")
	webhookSecret := flag.String("webhook-secret", "", "HMAC secret for payment webhooks (default: $POKD_WEBHOOK_SECRET, else a random ephemeral secret)")
	webhookSecrets := flag.String("webhook-secrets", "", "per-provider HMAC secrets as JSON object {providerID:secret} (default: $POKD_WEBHOOK_SECRETS_JSON); overrides -webhook-secret")
	strictWebhooks := flag.Bool("strict-webhooks", false, "require non-zero timestamp and event_id on every webhook (auto-enabled on non-loopback listen)")
	authToken := flag.String("token", "", "shared API token clients must send as X-POKD-Token (default: $POKD_GATEWAY_TOKEN; empty = no auth, loopback devnet only)")
	evmRPC := flag.String("evm-rpc", "", "operator-pinned EVM JSON-RPC URL for /evm/confirm (empty = endpoint disabled)")
	evmChainID := flag.String("evm-chain-id", "", "expected EVM chain ID as hex (e.g. 0x1) for /evm/confirm; empty = no chain pin")
	evmConfirmations := flag.Int64("evm-confirmations", 12, "minimum confirmations required for /evm/confirm")
	erc20ContractsJSON := flag.String("erc20-contracts", "", "JSON object {CURRENCY:contractAddress} pinning approved ERC-20 contracts for /evm/confirm (default: $POKD_ERC20_CONTRACTS_JSON)")
	flag.Parse()

	// Webhook secret resolution: flag > env > random ephemeral. A hardcoded
	// public default would let anyone forge provider webhooks.
	secret := *webhookSecret
	if secret == "" {
		secret = os.Getenv("POKD_WEBHOOK_SECRET")
	}
	if secret == "" {
		b := make([]byte, 32)
		if _, err := rand.Read(b); err != nil {
			fatal(err)
		}
		secret = hex.EncodeToString(b)
		fmt.Fprintln(os.Stderr, "WARNING mobilegw: no -webhook-secret/$POKD_WEBHOOK_SECRET set; generated ephemeral webhook secret (restarts invalidate provider webhooks; set one for production)")
	}
	// Per-provider webhook secrets (audit R3-08): flag > env JSON.
	secretsJSON := *webhookSecrets
	if secretsJSON == "" {
		secretsJSON = os.Getenv("POKD_WEBHOOK_SECRETS_JSON")
	}
	var secretsMap map[string]string
	if secretsJSON != "" {
		if err := json.Unmarshal([]byte(secretsJSON), &secretsMap); err != nil {
			fatal(fmt.Errorf("parse -webhook-secrets JSON: %w", err))
		}
		for pid, s := range secretsMap {
			if s == "" {
				fatal(fmt.Errorf("empty webhook secret for provider %q", pid))
			}
		}
		fmt.Fprintf(os.Stderr, "mobilegw: per-provider webhook secrets configured for %d provider(s)\n", len(secretsMap))
	}
	// EVM rail configuration floor (audit R3-02 residual): a pinned RPC must
	// have a chain pin and a real confirmation depth; 0 disables checking
	// silently, which we refuse.
	if *evmRPC != "" {
		if *evmChainID == "" {
			fatal(fmt.Errorf("-evm-rpc requires -evm-chain-id pin (refusing unpinned EVM rail)"))
		}
		if *evmConfirmations < 6 {
			fatal(fmt.Errorf("-evm-confirmations must be at least 6 (got %d)", *evmConfirmations))
		}
	}
	token := *authToken
	if token == "" {
		token = os.Getenv("POKD_GATEWAY_TOKEN")
	}
	nonLoopback := !isLoopbackListen(*listen)
	// Audit F-03: fail closed — never bind beyond loopback without client
	// auth, because this gateway submits transactions with the operator key.
	if token == "" && nonLoopback {
		fatal(fmt.Errorf("refusing to listen on non-loopback %q without -token/$POKD_GATEWAY_TOKEN: the gateway relays transactions through the operator key; bind loopback or set a token", *listen))
	}

	erc20Raw := *erc20ContractsJSON
	if erc20Raw == "" {
		erc20Raw = os.Getenv("POKD_ERC20_CONTRACTS_JSON")
	}
	erc20Contracts := map[string]string{}
	if erc20Raw != "" {
		var parsed map[string]string
		if err := json.Unmarshal([]byte(erc20Raw), &parsed); err != nil {
			fatal(fmt.Errorf("parse -erc20-contracts JSON: %w", err))
		}
		for cur, addr := range parsed {
			if !isEVMAddress(addr) {
				fatal(fmt.Errorf("invalid ERC-20 contract address %q for currency %q", addr, cur))
			}
			erc20Contracts[strings.ToUpper(strings.TrimSpace(cur))] = strings.ToLower(addr)
		}
	}

	owner, err := resolveOwner(*pokdd, *home, *account, *keyringBackend)
	if err != nil {
		fatal(err)
	}
	sf := *stateFile
	if sf == "" && *home != "" {
		sf = filepath.Join(*home, "mobilegw-state.json")
	}
	g := &gateway{
		pokdd: *pokdd, home: *home, chainID: *chainID,
		node: *node, rpcHTTP: strings.TrimSuffix(*rpcHTTP, "/"),
		owner: owner, account: *account, keyringBackend: *keyringBackend,
		fees: *fees, feeGranter: *feeGranter, gas: *gas,
		webhookSecret: secret, webhookSecrets: secretsMap,
		strictWebhooks:    *strictWebhooks || nonLoopback,
		seenWebhookEvents: map[string]bool{}, authToken: token,
		evmRPC: strings.TrimSuffix(*evmRPC, "/"), evmChainID: *evmChainID, evmConfirmations: *evmConfirmations,
		erc20Contracts: erc20Contracts, consumedEVMHashes: map[string]string{},
		stateFile: sf,
		httpClient: &http.Client{
			Timeout: 15 * time.Second,
			CheckRedirect: func(*http.Request, []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
		tasks: map[string]*taskInfo{},
	}
	if err := g.loadState(); err != nil {
		fatal(fmt.Errorf("load state: %w", err))
	}

	mux := g.routes()

	fmt.Printf("mobilegw owner=%s chain=%s listen=%s strict_webhooks=%v\n", g.owner, g.chainID, *listen, g.strictWebhooks)
	server := &http.Server{ //nolint:gosec // timeouts are set below
		Addr:              *listen,
		Handler:           withCors(g.withAuth(http.MaxBytesHandler(mux, 1<<20))),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       120 * time.Second,
	}
	if err := server.ListenAndServe(); err != nil {
		fatal(err)
	}
}

func (g *gateway) routes() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /info", g.handleInfo)
	mux.HandleFunc("GET /status", g.proxyRPC("status"))
	mux.HandleFunc("GET /validators", g.proxyRPC("validators"))
	mux.HandleFunc("GET /block", g.proxyRPC("block"))
	mux.HandleFunc("POST /register", g.handleRegister)
	mux.HandleFunc("POST /tasks", g.handleCreateTask)
	mux.HandleFunc("GET /tasks/next", g.handleNextTask)
	mux.HandleFunc("POST /attestations", g.handleAttestation)
	mux.HandleFunc("GET /pomv", g.handlePomv)
	mux.HandleFunc("POST /webhooks/{providerID}", g.handleWebhook)
	mux.HandleFunc("POST /evm/confirm", g.handleEVMConfirm)
	mux.HandleFunc("GET /query/rights", g.handleRightsByHolder)
	mux.HandleFunc("GET /query/right", g.handleRight)
	mux.HandleFunc("GET /query/delegation", g.handleDelegation)
	return mux
}

func (g *gateway) loadState() error {
	if g.stateFile == "" {
		return nil
	}
	bz, err := os.ReadFile(g.stateFile) // #nosec G304 -- operator-configured state path
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	var st persistedState
	if err := json.Unmarshal(bz, &st); err != nil {
		return err
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	if st.Tasks != nil {
		g.tasks = st.Tasks
	}
	if st.ConsumedEVMHashes != nil {
		for k, v := range st.ConsumedEVMHashes {
			if v != "" {
				g.consumedEVMHashes[k] = v
			}
		}
	}
	for _, eid := range st.SeenWebhookOrder {
		if eid != "" && !g.seenWebhookEvents[eid] {
			g.seenWebhookEvents[eid] = true
			g.seenWebhookOrder = append(g.seenWebhookOrder, eid)
		}
	}
	return nil
}

// saveStateLocked persists tasks, consumed EVM hashes, and seen webhook event
// IDs atomically. Callers must hold g.mu.
func (g *gateway) saveStateLocked() error {
	if g.stateFile == "" {
		return nil
	}
	consumed := make(map[string]string, len(g.consumedEVMHashes))
	for k, v := range g.consumedEVMHashes {
		if v != "" {
			consumed[k] = v
		}
	}
	st := persistedState{
		Tasks:             g.tasks,
		ConsumedEVMHashes: consumed,
		SeenWebhookOrder:  g.seenWebhookOrder,
	}
	bz, err := json.Marshal(st)
	if err != nil {
		return err
	}
	dir := filepath.Dir(g.stateFile)
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".mobilegw-state-*.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	cleanup := func() {
		_ = tmp.Close()
		_ = os.Remove(tmpName)
	}
	if _, err := tmp.Write(bz); err != nil {
		cleanup()
		return err
	}
	if err := tmp.Chmod(0o600); err != nil {
		cleanup()
		return err
	}
	if err := tmp.Close(); err != nil {
		cleanup()
		return err
	}
	return os.Rename(tmpName, g.stateFile)
}

func (g *gateway) recordSeenWebhookEventLocked(eventID string) {
	if eventID == "" || g.seenWebhookEvents[eventID] {
		return
	}
	if len(g.seenWebhookOrder) >= maxSeenWebhookEvents {
		oldest := g.seenWebhookOrder[0]
		g.seenWebhookOrder = g.seenWebhookOrder[1:]
		delete(g.seenWebhookEvents, oldest)
	}
	g.seenWebhookEvents[eventID] = true
	g.seenWebhookOrder = append(g.seenWebhookOrder, eventID)
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "mobilegw:", err)
	os.Exit(1)
}

// withCors adds permissive CORS headers. The gateway is a public relay for
// browser wallets/explorers; it only reads chain state or relays signed
// user transactions, so wildcard CORS is appropriate here (auth, where
// configured, is enforced by withAuth inside).
func withCors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, X-POKD-Token, X-POKD-Signature")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// withAuth requires the shared API token (X-POKD-Token header) on every route
// when a token is configured. Empty token preserves loopback-devnet behavior.
func (g *gateway) withAuth(next http.Handler) http.Handler {
	if g.authToken == "" {
		return next
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Provider webhooks authenticate by HMAC, not the mobile token
		// (audit F-17iii); all other routes require the token.
		if strings.HasPrefix(r.URL.Path, "/webhooks/") {
			next.ServeHTTP(w, r)
			return
		}
		got := r.Header.Get("X-POKD-Token")
		if subtle.ConstantTimeCompare([]byte(got), []byte(g.authToken)) != 1 {
			writeErr(w, http.StatusUnauthorized, "invalid token")
			return
		}
		next.ServeHTTP(w, r)
	})
}

// isLoopbackListen reports whether a listen address binds only loopback.
func isLoopbackListen(addr string) bool {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return false
	}
	if host == "localhost" {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

func resolveOwner(pokdd, home, account, keyringBackend string) (string, error) {
	if keyringBackend == "" {
		keyringBackend = "test"
	}
	out, err := runCaptured(pokdd, "keys", "show", account, "-a", "--keyring-backend", keyringBackend, "--home", home)
	if err != nil {
		return "", fmt.Errorf("resolve owner: %w", err)
	}
	addr := strings.TrimSpace(string(out))
	if addr == "" {
		return "", fmt.Errorf("empty owner address")
	}
	return addr, nil
}

func runCaptured(name string, args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), cliTimeout)
	defer cancel()
	// #nosec G204 G702 -- name is the operator-configured pokdd binary path (CLI flag);
	// args are fixed pokdd subcommands built internally, never a shell, and
	// client-supplied values reach here only as single argv entries after hex
	// decoding/length checks in the handlers.
	cmd := exec.CommandContext(ctx, name, args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("%s %s: %v: %s", name, strings.Join(args, " "), err, strings.TrimSpace(stderr.String()))
	}
	return stdout.Bytes(), nil
}

func decodeJSONNumberMap(raw []byte) (map[string]any, error) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var resp map[string]any
	if err := dec.Decode(&resp); err != nil {
		return nil, err
	}
	return resp, nil
}

// runTx executes a pokdd tx serialized by txMu so relayer account sequences never collide.
func (g *gateway) runTx(args ...string) (map[string]any, error) {
	if g.runTxFn != nil {
		return g.runTxFn(args...)
	}
	g.txMu.Lock()
	defer g.txMu.Unlock()

	kb := g.keyringBackend
	if kb == "" {
		kb = "test"
	}
	gas := g.gas
	if gas == "" {
		gas = "400000"
	}
	fees := g.fees
	if fees == "" {
		fees = "1000upokd"
	}
	full := append([]string{"tx"}, args...)
	full = append(full, "--from", g.account, "--keyring-backend", kb, "--home", g.home,
		"--chain-id", g.chainID, "--node", g.node, "--yes", "--gas", gas,
		"--fees", fees, "--output", "json")
	if g.feeGranter != "" {
		full = append(full, "--fee-granter", g.feeGranter)
	}

	var lastErr error
	for attempt := 0; attempt < 6; attempt++ {
		out, err := runCaptured(g.pokdd, full...)
		if err != nil {
			lastErr = err
			time.Sleep(3 * time.Second)
			continue
		}
		resp, err := decodeJSONNumberMap(out)
		if err != nil {
			lastErr = err
			time.Sleep(2 * time.Second)
			continue
		}
		if code, ok := resp["code"].(json.Number); ok {
			if n, err := code.Int64(); err == nil && n != 0 {
				lastErr = fmt.Errorf("tx rejected code=%v log=%v", resp["code"], resp["raw_log"])
				time.Sleep(2 * time.Second)
				continue
			}
		}
		return resp, nil
	}
	return nil, fmt.Errorf("tx failed after retries: %w", lastErr)
}

func (g *gateway) query(args ...string) (map[string]any, error) {
	if g.queryFn != nil {
		return g.queryFn(args...)
	}
	full := append([]string{"query"}, args...)
	full = append(full, "--home", g.home, "--node", g.node, "--output", "json")
	out, err := runCaptured(g.pokdd, full...)
	if err != nil {
		return nil, err
	}
	return decodeJSONNumberMap(out)
}

func (g *gateway) handleInfo(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"owner_address": g.owner,
		"chain_id":      g.chainID,
	})
}

func (g *gateway) client() *http.Client {
	if g.httpClient != nil {
		return g.httpClient
	}
	return &http.Client{Timeout: 15 * time.Second}
}

func (g *gateway) proxyRPC(method string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		u, err := url.Parse(g.rpcHTTP + "/" + method)
		if err != nil {
			writeErr(w, http.StatusInternalServerError, err.Error())
			return
		}
		qOut := url.Values{}
		qIn := r.URL.Query()
		for _, k := range []string{"height", "page", "per_page"} {
			if raw := strings.TrimSpace(qIn.Get(k)); raw != "" {
				if v, err := bigIntPositive(raw); err == nil {
					qOut.Set(k, v.String())
				}
			}
		}
		u.RawQuery = qOut.Encode()
		req, err := http.NewRequestWithContext(r.Context(), http.MethodGet, u.String(), nil) // #nosec G107 G704 -- g.rpcHTTP is operator-pinned at startup; query allows only numeric height/page params
		if err != nil {
			writeErr(w, http.StatusBadRequest, err.Error())
			return
		}
		resp, err := g.client().Do(req) // #nosec G107 G704 -- g.rpcHTTP is operator-configured at startup
		if err != nil {
			writeErr(w, http.StatusBadGateway, err.Error())
			return
		}
		defer resp.Body.Close()
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.WriteHeader(resp.StatusCode)
		_, _ = w.Write(body)
	}
}

func bigIntPositive(s string) (*big.Int, error) {
	n, ok := new(big.Int).SetString(s, 10)
	if !ok || n.Sign() <= 0 {
		return nil, fmt.Errorf("must be positive integer")
	}
	return n, nil
}

type registerRequest struct {
	DID             string `json:"did"`
	PubkeyHex       string `json:"pubkey_hex"`
	PopSignatureHex string `json:"pop_signature_hex"`
}

func (g *gateway) handleRegister(w http.ResponseWriter, r *http.Request) {
	var req registerRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	pubkey, err := hex.DecodeString(req.PubkeyHex)
	if err != nil || len(pubkey) != ed25519.PublicKeySize {
		writeErr(w, http.StatusBadRequest, "pubkey_hex must be 32-byte hex")
		return
	}
	pop, err := hex.DecodeString(req.PopSignatureHex)
	if err != nil || len(pop) != ed25519.SignatureSize {
		writeErr(w, http.StatusBadRequest, "pop_signature_hex must be 64-byte hex")
		return
	}
	if !ed25519.Verify(pubkey, verttypes.RegistrationBytes(req.DID, pubkey, g.owner), pop) {
		writeErr(w, http.StatusUnauthorized, "proof of possession verification failed")
		return
	}
	_, err = g.runTx("verification", "register-verifier",
		"--did", req.DID,
		"--ed25519-pubkey", req.PubkeyHex,
		"--pop-signature", req.PopSignatureHex,
	)
	if err != nil {
		// Verify on-chain whether this DID is genuinely registered with the same pubkey
		// before treating an error as an idempotent replay.
		existing, qErr := g.query("verification", "verifier", req.DID)
		if qErr != nil {
			writeErr(w, http.StatusBadGateway, err.Error())
			return
		}
		vObj, _ := existing["verifier"].(map[string]any)
		onChainKeyStr, _ := vObj["ed25519_pubkey"].(string)
		onChainKey, decErr := decodeMaybeBase64(onChainKeyStr)
		if decErr != nil || !bytes.Equal(onChainKey, pubkey) {
			writeErr(w, http.StatusConflict, "verifier DID already registered with a different pubkey or failed: "+err.Error())
			return
		}
	}
	// Auto-create a block_header task for this verifier (devnet demo flow).
	g.ensureTask(req.PubkeyHex)
	writeJSON(w, http.StatusOK, map[string]any{"registered": true, "did": req.DID})
}

type createTaskRequest struct {
	TaskType     string   `json:"task_type"`
	InputHashHex string   `json:"input_hash_hex"`
	Epoch        uint64   `json:"epoch"`
	Required     uint32   `json:"required_attestations"`
	Deadline     int64    `json:"deadline_height"`
	AssignedHex  []string `json:"assigned_pubkeys_hex"`
}

func (g *gateway) handleCreateTask(w http.ResponseWriter, r *http.Request) {
	var req createTaskRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	inputHash, err := hex.DecodeString(req.InputHashHex)
	if err != nil || len(inputHash) != 32 {
		writeErr(w, http.StatusBadRequest, "input_hash_hex must be 32-byte hex")
		return
	}
	args := []string{"verification", "create-task",
		"--task-type", req.TaskType,
		"--input-hash", req.InputHashHex,
		"--epoch", fmt.Sprint(req.Epoch),
		"--required-attestations", fmt.Sprint(req.Required),
		"--deadline-height", fmt.Sprint(req.Deadline),
	}
	var assigned [][]byte
	for _, h := range req.AssignedHex {
		b, err := hex.DecodeString(h)
		if err != nil {
			writeErr(w, http.StatusBadRequest, "assigned pubkey must be hex")
			return
		}
		assigned = append(assigned, b)
		args = append(args, "--assigned-verifiers", h)
	}
	resp, err := g.runTx(args...)
	if err != nil {
		writeErr(w, http.StatusBadGateway, err.Error())
		return
	}
	taskID := findEventAttr(resp, "task_id")
	if taskID == "" {
		// Deterministic derivation fallback (see ensureTask).
		taskID = verttypes.TaskID(req.TaskType, inputHash, req.Epoch, req.Deadline)
	}
	g.mu.Lock()
	g.tasks[taskID] = &taskInfo{
		TaskID: taskID, TaskType: req.TaskType, InputHash: inputHash,
		Epoch: req.Epoch, Assigned: assigned, Deadline: req.Deadline,
	}
	if saveErr := g.saveStateLocked(); saveErr != nil {
		fmt.Fprintf(os.Stderr, "mobilegw saveState: %v\n", saveErr)
	}
	g.mu.Unlock()
	writeJSON(w, http.StatusOK, map[string]any{"task_id": taskID})
}

// ensureTask creates (once) a block_header task assigned to the verifier.
func (g *gateway) ensureTask(pubkeyHex string) {
	pubkey, err := hex.DecodeString(pubkeyHex)
	if err != nil {
		return
	}
	inputHash := sha256.Sum256([]byte("pokd/block-header-task/" + pubkeyHex))
	// Deadline: current height + 10000 via RPC status.
	height := int64(0)
	if req, reqErr := http.NewRequest(http.MethodGet, g.rpcHTTP+"/status", nil); reqErr == nil {
		if resp, err := g.client().Do(req); err == nil { // #nosec G107 G704 -- g.rpcHTTP is operator-configured
			var st struct {
				Result struct {
					SyncInfo struct {
						LatestBlockHeight string `json:"latest_block_height"`
					} `json:"sync_info"`
				} `json:"result"`
			}
			_ = json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&st)
			_ = resp.Body.Close()
			if _, err := fmt.Sscanf(st.Result.SyncInfo.LatestBlockHeight, "%d", &height); err != nil {
				height = 0
			}
		}
	}
	deadline := height + 10000
	if deadline <= 0 {
		deadline = 100000
	}
	resp, err := g.runTx("verification", "create-task",
		"--task-type", "block_header",
		"--input-hash", hex.EncodeToString(inputHash[:]),
		"--epoch", "1",
		"--required-attestations", "1",
		"--deadline-height", fmt.Sprint(deadline),
		"--assigned-verifiers", pubkeyHex,
	)
	if err != nil {
		fmt.Fprintf(os.Stderr, "mobilegw ensureTask create-task: %v (deriving deterministic id)\n", err)
	}
	taskID := findEventAttr(resp, "task_id")
	if taskID == "" {
		taskID = verttypes.TaskID("block_header", inputHash[:], 1, deadline)
	}
	g.mu.Lock()
	g.tasks[taskID] = &taskInfo{
		TaskID: taskID, TaskType: "block_header", InputHash: inputHash[:],
		Epoch: 1, Assigned: [][]byte{pubkey}, Deadline: deadline,
	}
	if saveErr := g.saveStateLocked(); saveErr != nil {
		fmt.Fprintf(os.Stderr, "mobilegw saveState: %v\n", saveErr)
	}
	g.mu.Unlock()
}

func (g *gateway) handleNextTask(w http.ResponseWriter, r *http.Request) {
	pubkeyHex := r.URL.Query().Get("pubkey_hex")
	pubkey, err := hex.DecodeString(pubkeyHex)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "pubkey_hex must be hex")
		return
	}
	// Snapshot candidate tasks without holding g.mu across blocking CLI calls.
	g.mu.Lock()
	candidates := make([]*taskInfo, 0, len(g.tasks))
	for _, task := range g.tasks {
		for _, key := range task.Assigned {
			if bytes.Equal(key, pubkey) {
				candidates = append(candidates, task)
				break
			}
		}
	}
	g.mu.Unlock()

	for _, task := range candidates {
		// Confirm still open on-chain.
		q, err := g.query("verification", "task", task.TaskID)
		if err != nil {
			continue
		}
		taskObj, _ := q["task"].(map[string]any)
		if taskObj == nil || taskObj["status"] != "open" {
			continue
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"task_id":         task.TaskID,
			"task_type":       task.TaskType,
			"input_hash_hex":  hex.EncodeToString(task.InputHash),
			"epoch":           task.Epoch,
			"deadline_height": task.Deadline,
		})
		return
	}
	writeErr(w, http.StatusNotFound, "no open task assigned to this verifier")
}

type attestationRequest struct {
	TaskID        string `json:"task_id"`
	PubkeyHex     string `json:"verifier_pubkey_hex"`
	Result        string `json:"result"`
	ResultHashHex string `json:"result_hash_hex"`
	Height        int64  `json:"height"`
	Nonce         uint64 `json:"nonce"`
	SignatureHex  string `json:"signature_hex"`
}

func (g *gateway) handleAttestation(w http.ResponseWriter, r *http.Request) {
	var req attestationRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	pubkey, err := hex.DecodeString(req.PubkeyHex)
	if err != nil || len(pubkey) != ed25519.PublicKeySize {
		writeErr(w, http.StatusBadRequest, "verifier_pubkey_hex must be 32-byte hex")
		return
	}
	resultHash, err := hex.DecodeString(req.ResultHashHex)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "result_hash_hex must be hex")
		return
	}
	signature, err := hex.DecodeString(req.SignatureHex)
	if err != nil || len(signature) != ed25519.SignatureSize {
		writeErr(w, http.StatusBadRequest, "signature_hex must be 64-byte hex")
		return
	}

	// Fetch the committed input hash from the chain task record.
	q, err := g.query("verification", "task", req.TaskID)
	if err != nil {
		writeErr(w, http.StatusBadGateway, "query task: "+err.Error())
		return
	}
	taskObj, _ := q["task"].(map[string]any)
	if taskObj == nil {
		writeErr(w, http.StatusNotFound, "task not found on-chain")
		return
	}
	var inputHash []byte
	if s, ok := taskObj["input_hash"].(string); ok {
		inputHash, _ = decodeMaybeBase64(s)
	}
	if len(inputHash) != 32 {
		writeErr(w, http.StatusBadGateway, "task input_hash missing on-chain")
		return
	}

	signed := verttypes.AttestationBytes(g.chainID, req.TaskID, inputHash, pubkey, req.Result, resultHash, req.Height, req.Nonce)
	if !ed25519.Verify(pubkey, signed, signature) {
		writeErr(w, http.StatusUnauthorized, "attestation signature verification failed")
		return
	}

	_, err = g.runTx("verification", "submit-attestation",
		"--task-id", req.TaskID,
		"--verifier-pubkey", req.PubkeyHex,
		"--result", req.Result,
		"--result-hash", req.ResultHashHex,
		"--height", fmt.Sprint(req.Height),
		"--nonce", fmt.Sprint(req.Nonce),
		"--signature", req.SignatureHex,
	)
	if err != nil {
		writeErr(w, http.StatusBadGateway, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"submitted": true, "task_id": req.TaskID})
}

func (g *gateway) handlePomv(w http.ResponseWriter, r *http.Request) {
	taskID := r.URL.Query().Get("task_id")
	if taskID == "" {
		writeErr(w, http.StatusBadRequest, "task_id is required")
		return
	}
	q, err := g.query("verification", "pomv", taskID)
	if err != nil {
		writeErr(w, http.StatusBadGateway, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, q)
}

type evmConfirmRequest struct {
	SettlementID  string `json:"settlement_id"`
	TxHash        string `json:"tx_hash"`
	RPCURL        string `json:"rpc_url"`
	ExpectedTo    string `json:"expected_to"`
	AmountWei     string `json:"amount_wei"`
	TokenContract string `json:"token_contract,omitempty"`
}

// handleEVMConfirm verifies an external-chain payment receipt (native or pinned ERC-20)
// and submits the settlement confirmation atomically with durable tx_hash dedupe.
func (g *gateway) handleEVMConfirm(w http.ResponseWriter, r *http.Request) {
	if g.evmRPC == "" && g.evmFn == nil {
		writeErr(w, http.StatusServiceUnavailable, "EVM confirmation disabled: operator has not configured -evm-rpc")
		return
	}
	var req evmConfirmRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	amount, ok := new(big.Int).SetString(req.AmountWei, 10)
	if !ok || amount.Sign() <= 0 {
		writeErr(w, http.StatusBadRequest, "amount_wei must be a positive decimal integer")
		return
	}
	// Bind to the on-chain settlement before trusting any external evidence.
	q, err := g.query("settlement", "settlement", req.SettlementID)
	if err != nil {
		writeErr(w, http.StatusBadGateway, "query settlement: "+err.Error())
		return
	}
	record, _ := q["settlement"].(map[string]any)
	if record == nil {
		writeErr(w, http.StatusNotFound, "settlement not found")
		return
	}
	if record["status"] != "pending" {
		writeErr(w, http.StatusBadRequest, "settlement is not pending")
		return
	}
	recordAmount, err := settlementAmountBig(record)
	if err != nil {
		writeErr(w, http.StatusBadGateway, "settlement amount parse: "+err.Error())
		return
	}
	if amount.Cmp(recordAmount) != 0 {
		writeErr(w, http.StatusBadRequest, "amount_wei does not equal the on-chain settlement amount")
		return
	}
	payeeRef, _ := record["payee_ref"].(string)
	if !isEVMAddress(payeeRef) {
		writeErr(w, http.StatusBadRequest, "settlement payee_ref is not an EVM address; cannot confirm via EVM rail")
		return
	}
	if !strings.EqualFold(req.ExpectedTo, payeeRef) {
		writeErr(w, http.StatusBadRequest, "expected_to does not match the settlement payee_ref")
		return
	}
	payerRef, _ := record["payer_ref"].(string)
	if !isEVMAddress(payerRef) {
		writeErr(w, http.StatusBadRequest, "settlement payer_ref is not an EVM address; cannot confirm via EVM rail")
		return
	}
	currencyStr, _ := record["currency"].(string)
	currencyUpper := strings.ToUpper(strings.TrimSpace(currencyStr))
	pinnedContract := g.erc20Contracts[currencyUpper]
	tokenContract := strings.ToLower(strings.TrimSpace(req.TokenContract))
	if pinnedContract != "" {
		if tokenContract != "" && tokenContract != pinnedContract {
			writeErr(w, http.StatusBadRequest, "token_contract does not match operator-pinned ERC-20 contract for "+currencyUpper)
			return
		}
		tokenContract = pinnedContract
	} else if tokenContract != "" {
		writeErr(w, http.StatusBadRequest, "ERC-20 token_contract is not pinned for currency "+currencyUpper)
		return
	}

	txKey := strings.ToLower(req.TxHash)
	g.mu.Lock()
	if prev, used := g.consumedEVMHashes[txKey]; used {
		g.mu.Unlock()
		writeErr(w, http.StatusBadRequest, "tx_hash already consumed by settlement "+prev)
		return
	}
	g.consumedEVMHashes[txKey] = "" // reservation marker
	g.mu.Unlock()
	defer func() {
		g.mu.Lock()
		if g.consumedEVMHashes[txKey] == "" {
			delete(g.consumedEVMHashes, txKey)
		}
		g.mu.Unlock()
	}()

	if g.evmFn != nil {
		if _, err := g.evmFn(r.Context(), req.TxHash, payeeRef, payerRef, recordAmount, tokenContract); err != nil {
			writeErr(w, http.StatusBadRequest, err.Error())
			return
		}
	} else {
		verifier := settloadapters.NewEVMVerifier(g.evmRPC)
		chainID, err := verifier.ChainID(r.Context())
		if err != nil {
			writeErr(w, http.StatusBadGateway, "evm chain id: "+err.Error())
			return
		}
		if !strings.EqualFold(chainID, g.evmChainID) {
			writeErr(w, http.StatusBadGateway, "evm chain id mismatch: "+chainID)
			return
		}
		if tokenContract != "" {
			if _, err := verifier.VerifyERC20Transfer(r.Context(), req.TxHash, tokenContract, payeeRef, payerRef, recordAmount, g.evmConfirmations); err != nil {
				writeErr(w, http.StatusBadRequest, err.Error())
				return
			}
		} else {
			if _, err := verifier.VerifyPaymentExact(r.Context(), req.TxHash, payeeRef, payerRef, recordAmount, g.evmConfirmations); err != nil {
				writeErr(w, http.StatusBadRequest, err.Error())
				return
			}
		}
	}
	boundPreimage := "pokd/evm-confirm-bound/v1|" + req.SettlementID + "|" + strings.ToLower(g.evmChainID) + "|" + tokenContract + "|" + txKey + "|" + recordAmount.String() + "|" + strings.ToLower(payeeRef)
	boundHash := sha256.Sum256([]byte(boundPreimage))
	if _, err := g.runTx("settlement", "submit-confirmation",
		"--settlement-id", req.SettlementID,
		"--provider-ref", req.TxHash,
		"--confirmation-hash", hex.EncodeToString(boundHash[:]),
	); err != nil {
		writeErr(w, http.StatusBadGateway, err.Error())
		return
	}
	g.mu.Lock()
	g.consumedEVMHashes[txKey] = req.SettlementID
	if saveErr := g.saveStateLocked(); saveErr != nil {
		fmt.Fprintf(os.Stderr, "mobilegw saveState: %v\n", saveErr)
	}
	g.mu.Unlock()
	writeJSON(w, http.StatusOK, map[string]any{"settled": true, "settlement_id": req.SettlementID, "tx_hash": req.TxHash})
}

// isEVMAddress reports whether s is a 0x-prefixed 40-hex-char address.
func isEVMAddress(s string) bool {
	if len(s) != 42 || !strings.HasPrefix(s, "0x") {
		return false
	}
	_, err := hex.DecodeString(s[2:])
	return err == nil
}

// settlementAmountBig extracts exact integer amounts without float64 precision loss
// so large 18-decimal EVM/ERC-20 wei amounts survive beyond int64/float64 limits.
func settlementAmountBig(record map[string]any) (*big.Int, error) {
	switch v := record["amount"].(type) {
	case string:
		n, ok := new(big.Int).SetString(strings.TrimSpace(v), 10)
		if !ok {
			return nil, fmt.Errorf("invalid integer amount %q", v)
		}
		return n, nil
	case json.Number:
		n, ok := new(big.Int).SetString(v.String(), 10)
		if !ok {
			return nil, fmt.Errorf("invalid json number amount %q", v.String())
		}
		return n, nil
	case float64:
		// Fallback only when JSON wasn't decoded via UseNumber; reject non-integral values.
		bf := big.NewFloat(v)
		if !bf.IsInt() {
			return nil, fmt.Errorf("non-integral amount %v", v)
		}
		n, _ := bf.Int(nil)
		return n, nil
	default:
		return nil, fmt.Errorf("unexpected amount type %T", record["amount"])
	}
}

// handleWebhook verifies a generic provider webhook (HMAC) and relays the
// outcome to x/settlement. Works with any PSP that can sign webhooks;
// no specific provider integration is required.
func (g *gateway) handleWebhook(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	sig := r.Header.Get("X-POKD-Signature")
	// Per-provider secrets (audit R3-08): when configured, the secret is
	// selected by the route provider and unknown providers are rejected —
	// provider A's credential cannot sign for provider B. The legacy single
	// secret applies only in map-less devnet mode.
	providerID := r.PathValue("providerID")
	secret := g.webhookSecret
	if len(g.webhookSecrets) > 0 {
		secret = g.webhookSecrets[providerID]
		if secret == "" {
			writeErr(w, http.StatusUnauthorized, "unknown webhook provider")
			return
		}
	}
	verifier := settloadapters.WebhookVerifier{Secret: secret}
	ev, err := verifier.Verify(body, sig)
	if err != nil {
		writeErr(w, http.StatusUnauthorized, err.Error())
		return
	}
	if g.strictWebhooks && (ev.Timestamp == 0 || ev.EventID == "") {
		writeErr(w, http.StatusUnauthorized, "webhook timestamp and event_id are required in strict mode")
		return
	}
	// Reserve EventID cleanly & persist once committed.
	if ev.EventID != "" {
		g.mu.Lock()
		if g.seenWebhookEvents[ev.EventID] {
			g.mu.Unlock()
			writeErr(w, http.StatusConflict, "webhook event already processed")
			return
		}
		g.recordSeenWebhookEventLocked(ev.EventID)
		g.mu.Unlock()
		defer func() {
			// If downstream tx failed before completion, don't permanently poison retries?
			// Note: actually leave rollback helper below if we want retries.
		}()
	}
	// Cross-check amount/currency against the on-chain settlement record.
	q, err := g.query("settlement", "settlement", ev.IdempotencyKey)
	if err != nil {
		writeErr(w, http.StatusBadGateway, "query settlement: "+err.Error())
		return
	}
	record, _ := q["settlement"].(map[string]any)
	if record == nil {
		writeErr(w, http.StatusNotFound, "settlement not found")
		return
	}
	// Bind the webhook route's provider to the settlement's provider
	// (audit F-17iii): one shared HMAC secret must not let provider A's
	// webhook settle provider B's settlement.
	if pid := r.PathValue("providerID"); pid != "" && record["provider_id"] != pid {
		writeErr(w, http.StatusBadRequest, "provider mismatch for settlement")
		return
	}
	if !strings.EqualFold(ev.Currency, fmt.Sprint(record["currency"])) {
		writeErr(w, http.StatusBadRequest, "currency mismatch")
		return
	}
	recordAmount, err := settlementAmountBig(record)
	if err != nil {
		writeErr(w, http.StatusBadGateway, "settlement amount parse: "+err.Error())
		return
	}
	if big.NewInt(ev.Amount).Cmp(recordAmount) != 0 {
		writeErr(w, http.StatusBadRequest, "amount mismatch")
		return
	}
	confirmationHash := ev.ConfirmationHashForEvent()
	switch ev.Status {
	case "succeeded":
		if _, err := g.runTx("settlement", "submit-confirmation",
			"--settlement-id", ev.IdempotencyKey,
			"--provider-ref", ev.ProviderRef,
			"--confirmation-hash", hex.EncodeToString(confirmationHash),
		); err != nil {
			writeErr(w, http.StatusBadGateway, err.Error())
			return
		}
	case "failed":
		if _, err := g.runTx("settlement", "submit-failure",
			"--settlement-id", ev.IdempotencyKey,
			"--failure-reason-hash", hex.EncodeToString(confirmationHash),
		); err != nil {
			writeErr(w, http.StatusBadGateway, err.Error())
			return
		}
	default:
		writeJSON(w, http.StatusOK, map[string]any{"ignored": true, "status": ev.Status})
		return
	}
	if ev.EventID != "" {
		g.mu.Lock()
		if saveErr := g.saveStateLocked(); saveErr != nil {
			fmt.Fprintf(os.Stderr, "mobilegw saveState: %v\n", saveErr)
		}
		g.mu.Unlock()
	}
	writeJSON(w, http.StatusOK, map[string]any{"settlement_id": ev.IdempotencyKey, "status": ev.Status})
}

// handleRightsByHolder returns a holder's PER rights (portfolio display).
func (g *gateway) handleRightsByHolder(w http.ResponseWriter, r *http.Request) {
	holder := r.URL.Query().Get("holder")
	if holder == "" {
		writeErr(w, http.StatusBadRequest, "holder is required")
		return
	}
	resp, err := g.query("rights", "rights-by-holder", holder)
	if err != nil {
		writeErr(w, http.StatusBadGateway, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

// handleRight returns one PER right by id.
func (g *gateway) handleRight(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("rights_id")
	if id == "" {
		writeErr(w, http.StatusBadRequest, "rights_id is required")
		return
	}
	resp, err := g.query("rights", "right", id)
	if err != nil {
		writeErr(w, http.StatusBadGateway, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

// handleDelegation returns a delegation record by id.
func (g *gateway) handleDelegation(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("delegation_id")
	if id == "" {
		writeErr(w, http.StatusBadRequest, "delegation_id is required")
		return
	}
	resp, err := g.query("rights", "delegation", id)
	if err != nil {
		writeErr(w, http.StatusBadGateway, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

func findEventAttr(resp map[string]any, key string) string {
	var walk func(v any) string
	walk = func(v any) string {
		switch t := v.(type) {
		case map[string]any:
			if t["key"] == key {
				if s, ok := t["value"].(string); ok {
					return s
				}
			}
			for _, child := range t {
				if found := walk(child); found != "" {
					return found
				}
			}
		case []any:
			for _, child := range t {
				if found := walk(child); found != "" {
					return found
				}
			}
		}
		return ""
	}
	return walk(resp)
}

func decodeMaybeBase64(s string) ([]byte, error) {
	// JSON encoding of []byte fields in cosmos SDK is base64.
	if b, err := base64.StdEncoding.DecodeString(s); err == nil {
		return b, nil
	}
	return base64.RawStdEncoding.DecodeString(s)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]any{"error": msg})
}
