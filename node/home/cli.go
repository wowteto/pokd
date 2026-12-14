package homenode

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
)

// CLI runs pokdd commands for queries and transactions.
type CLI interface {
	QueryJSON(args ...string) (map[string]any, error)
	TxJSON(args ...string) (map[string]any, error)
}

// PokddCLI is a real pokdd command-line client.
type PokddCLI struct {
	Path    string
	Home    string
	ChainID string
	Node    string
	Account string
	Keyring string
}

var _ CLI = (*PokddCLI)(nil)

func (p *PokddCLI) base() []string {
	return []string{"--home", p.Home, "--node", p.Node, "--output", "json"}
}

// QueryJSON runs `pokdd query ...`.
func (p *PokddCLI) QueryJSON(args ...string) (map[string]any, error) {
	full := append([]string{"query"}, args...)
	full = append(full, p.base()...)
	out, err := run(p.Path, full...)
	if err != nil {
		return nil, err
	}
	var resp map[string]any
	if err := json.Unmarshal(out, &resp); err != nil {
		return nil, fmt.Errorf("home node: decode query output: %w", err)
	}
	return resp, nil
}

// TxJSON runs `pokdd tx ...` signed by the configured account.
func (p *PokddCLI) TxJSON(args ...string) (map[string]any, error) {
	full := append([]string{"tx"}, args...)
	full = append(full,
		"--from", p.Account, "--keyring-backend", p.Keyring,
		"--home", p.Home, "--chain-id", p.ChainID, "--node", p.Node,
		"--yes", "--gas", "400000", "--fees", "0upokd", "--output", "json",
	)
	out, err := run(p.Path, full...)
	if err != nil {
		return nil, err
	}
	var resp map[string]any
	if err := json.Unmarshal(out, &resp); err != nil {
		return nil, fmt.Errorf("home node: decode tx output: %w", err)
	}
	if code, ok := resp["code"].(float64); ok && code != 0 {
		return resp, fmt.Errorf("home node: tx rejected code=%v log=%v", resp["code"], resp["raw_log"])
	}
	return resp, nil
}

func run(name string, args ...string) ([]byte, error) {
	// #nosec G204 G702 -- name is the operator-configured pokdd binary path from
	// the operator's own config file; args are fixed pokdd subcommands built
	// internally and executed without a shell.
	cmd := exec.Command(name, args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(stderr.String())
		// CLI noise from dependency warnings is not an execution failure.
		return nil, fmt.Errorf("%s %s: %v: %s", name, strings.Join(args, " "), err, msg)
	}
	return stdout.Bytes(), nil
}

// buildRegisterArgs constructs the register-node transaction arguments.
// Pure function so argument construction is unit-testable.
func buildRegisterArgs(nodeID, operatorDID, nodeType, region string, services []string) []string {
	args := []string{
		"nodecapital", "register-node",
		"--node-id", nodeID,
		"--operator-did", operatorDID,
		"--node-type", nodeType,
		"--region", region,
	}
	for _, service := range services {
		args = append(args, "--services", service)
	}
	return args
}

// formatHeight parses a CometBFT string height.
func formatHeight(height string) int64 {
	h, err := strconv.ParseInt(height, 10, 64)
	if err != nil {
		return 0
	}
	return h
}

