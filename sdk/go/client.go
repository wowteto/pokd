// Package pokd provides a minimal, dependency-free client for a POKD node.
//
// It speaks the CometBFT JSON-RPC API (status, validators, block, tx) so it
// works against any POKD node without generated protobuf clients. Application
// queries are available via the node's gRPC/REST endpoints; see the chain
// README for enabling the API server.
package pokd

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// Client talks to a POKD CometBFT RPC endpoint.
type Client struct {
	BaseURL string
	HTTP    *http.Client
}

// NewClient creates a client for an RPC base URL such as http://localhost:26657.
func NewClient(baseURL string) *Client {
	return &Client{
		BaseURL: baseURL,
		HTTP:    &http.Client{Timeout: 30 * time.Second},
	}
}

// Status is the result of the CometBFT `status` method (subset).
type Status struct {
	NodeInfo struct {
		Network string `json:"network"`
	} `json:"node_info"`
	SyncInfo struct {
		LatestBlockHeight string `json:"latest_block_height"`
		CatchingUp        bool   `json:"catching_up"`
	} `json:"sync_info"`
	ValidatorInfo struct {
		Address string `json:"address"`
	} `json:"validator_info"`
}

// Validator is one entry of the `validators` result (subset).
type Validator struct {
	Address     string `json:"address"`
	PubKey      PubKey `json:"pub_key"`
	VotingPower string `json:"voting_power"`
	Name        string `json:"name"`
}

// PubKey is a CometBFT public key (subset).
type PubKey struct {
	Type  string `json:"type"`
	Value string `json:"value"`
}

// Status calls the `status` RPC method.
func (c *Client) Status(ctx context.Context) (*Status, error) {
	var out struct {
		Result Status `json:"result"`
	}
	if err := c.call(ctx, "status", nil, &out); err != nil {
		return nil, err
	}
	return &out.Result, nil
}

// Validators calls the `validators` RPC method for a height (0 = latest).
func (c *Client) Validators(ctx context.Context, height int64) ([]Validator, error) {
	params := map[string]any{}
	if height > 0 {
		params["height"] = fmt.Sprintf("%d", height)
	}
	var out struct {
		Result struct {
			Validators []Validator `json:"validators"`
		} `json:"result"`
	}
	if err := c.call(ctx, "validators", params, &out); err != nil {
		return nil, err
	}
	return out.Result.Validators, nil
}

// Block calls the `block` RPC method and returns the raw block JSON.
func (c *Client) Block(ctx context.Context, height int64) (json.RawMessage, error) {
	params := map[string]any{}
	if height > 0 {
		params["height"] = fmt.Sprintf("%d", height)
	}
	var out struct {
		Result struct {
			Block json.RawMessage `json:"block"`
		} `json:"result"`
	}
	if err := c.call(ctx, "block", params, &out); err != nil {
		return nil, err
	}
	return out.Result.Block, nil
}

// TxByHash calls the `tx` RPC method for a transaction hash.
func (c *Client) TxByHash(ctx context.Context, hash string) (json.RawMessage, error) {
	var out struct {
		Result json.RawMessage `json:"result"`
	}
	if err := c.call(ctx, "tx", map[string]any{"hash": hash}, &out); err != nil {
		return nil, err
	}
	return out.Result, nil
}

// BroadcastTxSync broadcasts a raw transaction through `broadcast_tx_sync`.
// txBytes must be the protobuf-encoded Cosmos SDK transaction.
func (c *Client) BroadcastTxSync(ctx context.Context, txBytes []byte) (json.RawMessage, error) {
	var out struct {
		Result json.RawMessage `json:"result"`
	}
	params := map[string]any{"tx": encodeBase64(txBytes)}
	if err := c.call(ctx, "broadcast_tx_sync", params, &out); err != nil {
		return nil, err
	}
	return out.Result, nil
}

func (c *Client) call(ctx context.Context, method string, params any, out any) error {
	body := map[string]any{"jsonrpc": "2.0", "id": 1, "method": method}
	if params != nil {
		body["params"] = params
	}
	bz, err := json.Marshal(body)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.BaseURL, bytes.NewReader(bz))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("pokd sdk: %s: HTTP %d: %s", method, resp.StatusCode, string(data))
	}
	var rpcErr struct {
		Error *struct {
			Code    int    `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal(data, &rpcErr); err == nil && rpcErr.Error != nil {
		return fmt.Errorf("pokd sdk: %s: %s", method, rpcErr.Error.Message)
	}
	return json.Unmarshal(data, out)
}
