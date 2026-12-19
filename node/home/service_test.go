package homenode

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type fakeHealth struct {
	h   Health
	err error
}

func (f fakeHealth) Health(_ context.Context) (Health, error) { return f.h, f.err }

type fakeCLI struct {
	node     map[string]any
	queryErr error
	txErr    error
	txCalls  [][]string
}

func (f *fakeCLI) QueryJSON(args ...string) (map[string]any, error) {
	if f.queryErr != nil {
		return nil, f.queryErr
	}
	return f.node, nil
}

func (f *fakeCLI) TxJSON(args ...string) (map[string]any, error) {
	f.txCalls = append(f.txCalls, args)
	if f.txErr != nil {
		return nil, f.txErr
	}
	return map[string]any{"txhash": "ABCDEF", "code": float64(0)}, nil
}

var notFoundErr = errors.New(`rpc error: code = NotFound desc = node node1: not found`)

func testConfig(t *testing.T) *Config {
	t.Helper()
	cfg := DefaultConfig()
	cfg.NodeID = "node1"
	cfg.OperatorDID = "did:pokd:operator1"
	cfg.ChainHome = t.TempDir()
	cfg.AdminAPIKey = "secret"
	return &cfg
}

func doRequest(handler http.Handler, method, path, adminKey string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, nil)
	if adminKey != "" {
		req.Header.Set("X-Admin-Key", adminKey)
	}
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec
}

func TestConfigValidation(t *testing.T) {
	valid := func() *Config {
		c := DefaultConfig()
		c.NodeID = "node1"
		c.OperatorDID = "did:pokd:operator1"
		c.ChainHome = "home"
		return &c
	}
	tests := []struct {
		name   string
		mutate func(*Config)
		ok     bool
	}{
		{"valid", func(*Config) {}, true},
		{"missing node id", func(c *Config) { c.NodeID = "" }, false},
		{"bad did", func(c *Config) { c.OperatorDID = "operator" }, false},
		{"missing chain home", func(c *Config) { c.ChainHome = "" }, false},
		{"bad rpc", func(c *Config) { c.RPCURL = "ftp://x" }, false},
		{"bad node type", func(c *Config) { c.NodeType = "castle" }, false},
		{"register without admin key", func(c *Config) { c.RegisterOnStart = true; c.AdminAPIKey = "" }, false},
		{"register with admin key", func(c *Config) { c.RegisterOnStart = true; c.AdminAPIKey = "k" }, true},
		{"non-loopback without admin key", func(c *Config) { c.Listen = "0.0.0.0:9099"; c.AdminAPIKey = "" }, false},
		{"non-loopback with admin key", func(c *Config) { c.Listen = "0.0.0.0:9099"; c.AdminAPIKey = "k" }, true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			cfg := valid()
			tc.mutate(cfg)
			err := cfg.Validate()
			if tc.ok && err != nil {
				t.Fatalf("expected valid, got %v", err)
			}
			if !tc.ok && err == nil {
				t.Fatal("expected validation error")
			}
		})
	}
}

func TestBuildRegisterArgs(t *testing.T) {
	args := buildRegisterArgs("node1", "did:pokd:operator1", "home", "eu-west", []string{"rpc", "storage"})
	want := []string{
		"nodecapital", "register-node",
		"--node-id", "node1",
		"--operator-did", "did:pokd:operator1",
		"--node-type", "home",
		"--region", "eu-west",
		"--services", "rpc",
		"--services", "storage",
	}
	if strings.Join(args, " ") != strings.Join(want, " ") {
		t.Fatalf("args mismatch:\n got %v\nwant %v", args, want)
	}
}

func TestHealthEndpoint(t *testing.T) {
	cfg := testConfig(t)
	svc := NewNodeService(cfg, fakeHealth{h: Health{ChainID: "pokd-localnet-1", Height: 42, CatchingUp: false}}, &fakeCLI{})
	rec := doRequest(svc.Handler(), http.MethodGet, "/health", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
	var got Health
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.Height != 42 || got.ChainID != "pokd-localnet-1" {
		t.Fatalf("unexpected health: %+v", got)
	}

	down := NewNodeService(cfg, fakeHealth{err: errors.New("connection refused")}, &fakeCLI{})
	rec = doRequest(down.Handler(), http.MethodGet, "/health", "")
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected 503, got %d", rec.Code)
	}
}

func TestMetrics(t *testing.T) {
	cfg := testConfig(t)
	svc := NewNodeService(cfg, fakeHealth{h: Health{Height: 42, CatchingUp: true}}, &fakeCLI{})
	svc.setRegistered(true)
	rec := doRequest(svc.Handler(), http.MethodGet, "/metrics", "")
	body := rec.Body.String()
	for _, want := range []string{
		"pokd_home_node_height 42",
		"pokd_home_node_catching_up 1",
		"pokd_home_node_registered 1",
		"pokd_home_node_uptime_seconds",
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("metrics missing %q:\n%s", want, body)
		}
	}
}

func TestNodeEndpoint(t *testing.T) {
	cfg := testConfig(t)
	registered := &fakeCLI{node: map[string]any{"node": map[string]any{"node_id": "node1", "operator_did": "did:pokd:operator1", "node_type": "home", "status": "active"}}}
	svc := NewNodeService(cfg, fakeHealth{}, registered)
	rec := doRequest(svc.Handler(), http.MethodGet, "/node", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "operator1") {
		t.Fatalf("unexpected body: %s", rec.Body.String())
	}

	missing := NewNodeService(cfg, fakeHealth{}, &fakeCLI{queryErr: notFoundErr})
	rec = doRequest(missing.Handler(), http.MethodGet, "/node", "")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", rec.Code)
	}
}

func TestRegisterAuthorizationAndIdempotency(t *testing.T) {
	cfg := testConfig(t)
	cli := &fakeCLI{queryErr: notFoundErr}
	svc := NewNodeService(cfg, fakeHealth{}, cli)
	handler := svc.Handler()

	if rec := doRequest(handler, http.MethodPost, "/register", ""); rec.Code != http.StatusUnauthorized {
		t.Fatalf("missing key: expected 401, got %d", rec.Code)
	}
	// Empty configured key must fail closed even with an empty header
	// (regression: empty==empty would otherwise authenticate).
	cfgNoKey := testConfig(t)
	cfgNoKey.AdminAPIKey = ""
	svcNoKey := NewNodeService(cfgNoKey, fakeHealth{}, &fakeCLI{queryErr: notFoundErr})
	if rec := doRequest(svcNoKey.Handler(), http.MethodPost, "/register", ""); rec.Code != http.StatusUnauthorized {
		t.Fatalf("empty configured key: expected 401, got %d", rec.Code)
	}
	if rec := doRequest(handler, http.MethodPost, "/register", "wrong"); rec.Code != http.StatusUnauthorized {
		t.Fatalf("wrong key: expected 401, got %d", rec.Code)
	}

	rec := doRequest(handler, http.MethodPost, "/register", "secret")
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	if len(cli.txCalls) != 1 {
		t.Fatalf("expected 1 tx, got %d", len(cli.txCalls))
	}
	var result map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if result["created"] != true {
		t.Fatalf("expected created=true: %v", result)
	}

	// Now the node exists on-chain: no second tx.
	cli.queryErr = nil
	cli.node = map[string]any{"node": map[string]any{"node_id": "node1", "operator_did": "did:pokd:operator1"}}
	rec = doRequest(handler, http.MethodPost, "/register", "secret")
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	if len(cli.txCalls) != 1 {
		t.Fatalf("idempotency broken: %d txs", len(cli.txCalls))
	}
}

func TestRegisterRejectsForeignOperator(t *testing.T) {
	cfg := testConfig(t)
	cli := &fakeCLI{node: map[string]any{"node": map[string]any{"node_id": "node1", "operator_did": "did:pokd:someone-else"}}}
	svc := NewNodeService(cfg, fakeHealth{}, cli)
	rec := doRequest(svc.Handler(), http.MethodPost, "/register", "secret")
	if rec.Code != http.StatusBadGateway {
		t.Fatalf("expected 502, got %d: %s", rec.Code, rec.Body.String())
	}
	if len(cli.txCalls) != 0 {
		t.Fatal("must not register a node owned by another operator")
	}
}
