package homenode

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	pokd "github.com/pokd/pokd/sdk/go"
)

// Health is the current chain view of the node.
type Health struct {
	ChainID    string `json:"chain_id"`
	Height     int64  `json:"height"`
	CatchingUp bool   `json:"catching_up"`
}

// HealthSource provides chain health (real RPC in production, fake in tests).
type HealthSource interface {
	Health(ctx context.Context) (Health, error)
}

// RPCHealth checks a CometBFT RPC endpoint.
type RPCHealth struct {
	Client *pokd.Client
}

var _ HealthSource = RPCHealth{}

// Health implements HealthSource.
func (r RPCHealth) Health(ctx context.Context) (Health, error) {
	status, err := r.Client.Status(ctx)
	if err != nil {
		return Health{}, err
	}
	return Health{
		ChainID:    status.NodeInfo.Network,
		Height:     formatHeight(status.SyncInfo.LatestBlockHeight),
		CatchingUp: status.SyncInfo.CatchingUp,
	}, nil
}

// NodeService serves the home node operator API.
type NodeService struct {
	cfg     *Config
	health  HealthSource
	cli     CLI
	started time.Time

	mu         sync.RWMutex
	registered bool
}

// NewNodeService creates the operator service.
func NewNodeService(cfg *Config, health HealthSource, cli CLI) *NodeService {
	return &NodeService{cfg: cfg, health: health, cli: cli, started: time.Now()}
}

// Handler returns the HTTP routes.
func (s *NodeService) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", s.handleHealth)
	mux.HandleFunc("GET /metrics", s.handleMetrics)
	mux.HandleFunc("GET /node", s.handleNode)
	mux.HandleFunc("POST /register", s.handleRegister)
	return mux
}

func (s *NodeService) handleHealth(w http.ResponseWriter, r *http.Request) {
	h, err := s.health.Health(r.Context())
	if err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, h)
}

func (s *NodeService) handleMetrics(w http.ResponseWriter, r *http.Request) {
	h, err := s.health.Health(r.Context())
	if err != nil {
		http.Error(w, err.Error(), http.StatusServiceUnavailable)
		return
	}
	s.mu.RLock()
	registered := s.registered
	s.mu.RUnlock()

	catching := 0
	if h.CatchingUp {
		catching = 1
	}
	reg := 0
	if registered {
		reg = 1
	}
	w.Header().Set("Content-Type", "text/plain; version=0.0.4")
	fmt.Fprintf(w, "# HELP pokd_home_node_height Latest chain height observed via RPC.\n")
	fmt.Fprintf(w, "# TYPE pokd_home_node_height gauge\npokd_home_node_height %d\n", h.Height)
	fmt.Fprintf(w, "# HELP pokd_home_node_catching_up 1 while the node is syncing.\n")
	fmt.Fprintf(w, "# TYPE pokd_home_node_catching_up gauge\npokd_home_node_catching_up %d\n", catching)
	fmt.Fprintf(w, "# HELP pokd_home_node_uptime_seconds Daemon uptime.\n")
	fmt.Fprintf(w, "# TYPE pokd_home_node_uptime_seconds gauge\npokd_home_node_uptime_seconds %.0f\n", time.Since(s.started).Seconds())
	fmt.Fprintf(w, "# HELP pokd_home_node_registered 1 when this node is registered on-chain.\n")
	fmt.Fprintf(w, "# TYPE pokd_home_node_registered gauge\npokd_home_node_registered %d\n", reg)
}

func (s *NodeService) handleNode(w http.ResponseWriter, r *http.Request) {
	resp, err := s.cli.QueryJSON("nodecapital", "node", s.cfg.NodeID)
	if err != nil {
		if isNotFound(err) {
			writeJSON(w, http.StatusNotFound, map[string]any{"error": "node not registered"})
			return
		}
		writeJSON(w, http.StatusBadGateway, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, unwrapNode(resp))
}

// unwrapNode returns the NodeRecord from the pokdd query envelope
// ({"node": {...}}), tolerating already-flat responses.
func unwrapNode(resp map[string]any) map[string]any {
	if node, ok := resp["node"].(map[string]any); ok {
		return node
	}
	return resp
}

func (s *NodeService) handleRegister(w http.ResponseWriter, r *http.Request) {
	// Fail closed: an empty configured key must never authenticate (an empty
	// header would otherwise compare equal to an empty configured key).
	if s.cfg.AdminAPIKey == "" || subtle.ConstantTimeCompare([]byte(r.Header.Get("X-Admin-Key")), []byte(s.cfg.AdminAPIKey)) != 1 {
		writeJSON(w, http.StatusUnauthorized, map[string]any{"error": "invalid admin key"})
		return
	}
	result, err := s.EnsureRegistered(r.Context())
	if err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, result)
}

// EnsureRegistered registers the node on-chain if it is not present. It is
// idempotent: an existing record with the same operator is accepted.
func (s *NodeService) EnsureRegistered(ctx context.Context) (map[string]any, error) {
	node, err := s.cli.QueryJSON("nodecapital", "node", s.cfg.NodeID)
	if err == nil {
		node = unwrapNode(node)
		operator, _ := node["operator_did"].(string)
		if operator != "" && operator != s.cfg.OperatorDID {
			return nil, fmt.Errorf("node %s is registered to a different operator", s.cfg.NodeID)
		}
		s.setRegistered(true)
		return map[string]any{"registered": true, "created": false, "node_id": s.cfg.NodeID}, nil
	}
	if !isNotFound(err) {
		return nil, err
	}

	args := buildRegisterArgs(s.cfg.NodeID, s.cfg.OperatorDID, s.cfg.NodeTypeOrHome(), s.cfg.Region, s.cfg.Services)
	resp, err := s.cli.TxJSON(args...)
	if err != nil {
		return nil, err
	}
	s.setRegistered(true)
	return map[string]any{
		"registered": true,
		"created":    true,
		"node_id":    s.cfg.NodeID,
		"txhash":     resp["txhash"],
	}, nil
}

func (s *NodeService) setRegistered(v bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.registered = v
}

func isNotFound(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "not found") || strings.Contains(msg, "notfound") || strings.Contains(msg, "key not found")
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
