package homenode

import (
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/url"
	"os"
	"strings"
)

// Config configures a POKD home node operator daemon.
type Config struct {
	// NodeID is the on-chain node record id (x/nodecapital).
	NodeID string `json:"node_id"`
	// OperatorDID is the DID controlling the node (registered in x/identity).
	OperatorDID string `json:"operator_did"`
	// CLIPath is the pokdd binary used for queries and registration.
	CLIPath string `json:"cli_path"`
	// ChainHome is the pokdd home directory holding the operator keyring.
	ChainHome string `json:"chain_home"`
	// ChainID, Node and Account are CLI connection/signing settings.
	ChainID    string `json:"chain_id"`
	Node       string `json:"node"`
	Account    string `json:"account"`
	Keyring    string `json:"keyring_backend"`
	Fees       string `json:"fees"`
	Gas        string `json:"gas"`
	FeeGranter string `json:"fee_granter"`
	// RPCURL is the CometBFT RPC endpoint used for health checks.
	RPCURL string `json:"rpc_url"`
	// Listen is the daemon HTTP listen address.
	Listen string `json:"listen"`
	// Services are advertised capabilities (e.g. rpc, storage, availability).
	Services []string `json:"services"`
	// Region is a coarse, non-personal region code (e.g. "eu-west").
	Region string `json:"region"`
	// NodeType is registered on-chain; defaults to "home".
	NodeType string `json:"node_type"`
	// AdminAPIKey protects state-changing endpoints (POST /register).
	// Devnet only: prefer an environment-provided value in production.
	AdminAPIKey string `json:"admin_api_key"`
	// RegisterOnStart registers the node on-chain at startup if missing.
	RegisterOnStart bool `json:"register_on_start"`
}

// DefaultConfig returns a devnet-oriented default configuration.
func DefaultConfig() Config {
	return Config{
		CLIPath:  "pokdd",
		ChainID:  "pokd-localnet-1",
		Node:     "tcp://127.0.0.1:26657",
		Keyring:  "test",
		Fees:     "1000upokd",
		Gas:      "400000",
		RPCURL:   "http://127.0.0.1:26657",
		Listen:   "127.0.0.1:9099",
		NodeType: "home",
		Services: []string{"rpc", "availability"},
		Region:   "local",
		Account:  "validator",
	}
}

// LoadConfig reads a JSON config file and applies defaults. The path comes
// from the operator's own CLI flag on their machine; no remote input reaches it.
func LoadConfig(path string) (*Config, error) {
	bz, err := os.ReadFile(path) // #nosec G304 -- operator-supplied local config path (CLI flag), not remote input
	if err != nil {
		return nil, err
	}
	cfg := DefaultConfig()
	if err := json.Unmarshal(bz, &cfg); err != nil {
		return nil, fmt.Errorf("home node: parse config: %w", err)
	}
	if envKey := os.Getenv("POKD_HOME_ADMIN_KEY"); envKey != "" {
		cfg.AdminAPIKey = envKey
	}
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	return &cfg, nil
}

// Validate checks required fields and formats.
func (c *Config) Validate() error {
	if c.NodeID == "" {
		return errors.New("home node: node_id is required")
	}
	if len(c.OperatorDID) < 8 || !strings.HasPrefix(c.OperatorDID, "did:") {
		return errors.New("home node: operator_did must be a DID")
	}
	if c.CLIPath == "" || c.ChainHome == "" {
		return errors.New("home node: cli_path and chain_home are required")
	}
	if c.ChainID == "" || c.Node == "" {
		return errors.New("home node: chain_id and node are required")
	}
	if c.Account == "" || c.Keyring == "" {
		return errors.New("home node: account and keyring_backend are required")
	}
	if u, err := url.Parse(c.RPCURL); err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return errors.New("home node: rpc_url must be an http(s) URL")
	}
	if c.Listen == "" {
		return errors.New("home node: listen is required")
	}
	switch c.NodeType {
	case "", "mobile", "home", "validator", "edge":
	default:
		return fmt.Errorf("home node: invalid node_type %q", c.NodeType)
	}
	if c.RegisterOnStart && c.AdminAPIKey == "" {
		// Registration is a state-changing action; it is exposed over HTTP.
		return errors.New("home node: admin_api_key is required when register_on_start is enabled")
	}
	if !isLoopbackListen(c.Listen) && c.AdminAPIKey == "" {
		return fmt.Errorf("home node: admin_api_key ($POKD_HOME_ADMIN_KEY) is required when listening on non-loopback %q", c.Listen)
	}
	return nil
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

// NodeTypeOrHome returns the configured node type or "home".
func (c *Config) NodeTypeOrHome() string {
	if c.NodeType == "" {
		return "home"
	}
	return c.NodeType
}
