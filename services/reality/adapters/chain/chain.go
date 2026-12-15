package chain

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/pokd/pokd/services/reality/domain"
)

// CosmosAdapter and FakeAdapter implement ports.ChainAdapter. TxResult and
// ErrEVMNotSupported are domain vocabulary (domain/).

// CosmosAdapter talks CometBFT JSON-RPC over HTTP. No chain id / RPC URL is
// hard-coded; both come from configuration.
type CosmosAdapter struct {
	RPCURL string
	HTTP   *http.Client
}

func (a *CosmosAdapter) client() *http.Client {
	if a.HTTP != nil {
		return a.HTTP
	}
	return &http.Client{Timeout: 15 * time.Second}
}

type rpcRequest struct {
	JSONRPC string `json:"jsonrpc"`
	ID      int    `json:"id"`
	Method  string `json:"method"`
	Params  any    `json:"params,omitempty"`
}

func (a *CosmosAdapter) callRPC(ctx context.Context, method string, params any) (json.RawMessage, error) {
	reqBz, err := json.Marshal(rpcRequest{JSONRPC: "2.0", ID: 1, Method: method, Params: params})
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimRight(a.RPCURL, "/")+"/", bytes.NewReader(reqBz))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := a.client().Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<22))
	if err != nil {
		return nil, err
	}
	var env struct {
		Result json.RawMessage `json:"result"`
		Error  *struct {
			Code    int    `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal(body, &env); err != nil {
		return nil, fmt.Errorf("rpc %s: %w", method, err)
	}
	if env.Error != nil {
		return nil, fmt.Errorf("rpc %s error %d: %s", method, env.Error.Code, env.Error.Message)
	}
	return env.Result, nil
}

func (a *CosmosAdapter) ChainID(ctx context.Context) (string, error) {
	res, err := a.callRPC(ctx, "status", nil)
	if err != nil {
		return "", err
	}
	var st struct {
		NodeInfo struct {
			Network string `json:"network"`
		} `json:"node_info"`
	}
	if err := json.Unmarshal(res, &st); err != nil {
		return "", err
	}
	return st.NodeInfo.Network, nil
}

func (a *CosmosAdapter) LatestBlock(ctx context.Context) (int64, string, error) {
	res, err := a.callRPC(ctx, "status", nil)
	if err != nil {
		return 0, "", err
	}
	var st struct {
		SyncInfo struct {
			LatestBlockHeight string `json:"latest_block_height"`
			LatestBlockHash   string `json:"latest_block_hash"`
		} `json:"sync_info"`
	}
	if err := json.Unmarshal(res, &st); err != nil {
		return 0, "", err
	}
	var h int64
	if _, err := fmt.Sscanf(st.SyncInfo.LatestBlockHeight, "%d", &h); err != nil {
		return 0, "", err
	}
	return h, st.SyncInfo.LatestBlockHash, nil
}

func (a *CosmosAdapter) GetCode(ctx context.Context, address string) (string, error) {
	return "", domain.ErrEVMNotSupported
}

func (a *CosmosAdapter) Call(ctx context.Context, to string, data []byte) ([]byte, error) {
	return nil, domain.ErrEVMNotSupported
}

func (a *CosmosAdapter) EstimateGas(ctx context.Context, tx []byte) (uint64, error) {
	return 0, domain.ErrEVMNotSupported
}

func (a *CosmosAdapter) SubmitTransaction(ctx context.Context, txBytes []byte) (string, error) {
	res, err := a.callRPC(ctx, "broadcast_tx_commit", map[string]any{"tx": txBytes})
	if err != nil {
		return "", err
	}
	var out struct {
		Hash string `json:"hash"`
	}
	if err := json.Unmarshal(res, &out); err != nil {
		return "", err
	}
	return out.Hash, nil
}

func (a *CosmosAdapter) GetReceipt(ctx context.Context, txHash string) (*domain.TxResult, error) {
	res, err := a.callRPC(ctx, "tx", map[string]any{"hash": txHash})
	if err != nil {
		return nil, err
	}
	var out struct {
		Hash     string `json:"hash"`
		Height   int64  `json:"height"`
		TxResult struct {
			Code uint32 `json:"code"`
			Log  string `json:"log"`
		} `json:"tx_result"`
	}
	if err := json.Unmarshal(res, &out); err != nil {
		return nil, err
	}
	return &domain.TxResult{Hash: out.Hash, Height: out.Height, Code: out.TxResult.Code, Log: out.TxResult.Log}, nil
}

func (a *CosmosAdapter) GetLogs(ctx context.Context, query string) ([]*domain.TxResult, error) {
	res, err := a.callRPC(ctx, "tx_search", map[string]any{"query": query, "page": 1, "per_page": 30})
	if err != nil {
		return nil, err
	}
	var out struct {
		Txs []struct {
			Hash     string `json:"hash"`
			Height   int64  `json:"height"`
			TxResult struct {
				Code uint32 `json:"code"`
				Log  string `json:"log"`
			} `json:"tx_result"`
		} `json:"txs"`
	}
	if err := json.Unmarshal(res, &out); err != nil {
		return nil, err
	}
	results := make([]*domain.TxResult, 0, len(out.Txs))
	for _, t := range out.Txs {
		results = append(results, &domain.TxResult{Hash: t.Hash, Height: t.Height, Code: t.TxResult.Code, Log: t.TxResult.Log})
	}
	return results, nil
}

func (a *CosmosAdapter) FinalityStatus(ctx context.Context) (string, error) {
	res, err := a.callRPC(ctx, "status", nil)
	if err != nil {
		return "", err
	}
	var st struct {
		SyncInfo struct {
			CatchingUp bool `json:"catching_up"`
		} `json:"sync_info"`
	}
	if err := json.Unmarshal(res, &st); err != nil {
		return "", err
	}
	if st.SyncInfo.CatchingUp {
		return "catching_up", nil
	}
	return "final", nil // CometBFT deterministic finality once committed
}

// --- FakeAdapter for tests/dev (in-memory, deterministic) ---

type FakeAdapter struct {
	mu     sync.Mutex
	Chain  string
	Height int64
	Hash   string
	Txs    map[string]*domain.TxResult
}

func NewFakeAdapter(chainID string) *FakeAdapter {
	return &FakeAdapter{Chain: chainID, Height: 1, Hash: "HASH1", Txs: map[string]*domain.TxResult{}}
}

func (f *FakeAdapter) ChainID(ctx context.Context) (string, error) { return f.Chain, nil }

func (f *FakeAdapter) LatestBlock(ctx context.Context) (int64, string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.Height, f.Hash, nil
}

func (f *FakeAdapter) GetCode(ctx context.Context, address string) (string, error) {
	return "", domain.ErrEVMNotSupported
}

func (f *FakeAdapter) Call(ctx context.Context, to string, data []byte) ([]byte, error) {
	return nil, domain.ErrEVMNotSupported
}

func (f *FakeAdapter) EstimateGas(ctx context.Context, tx []byte) (uint64, error) {
	return 0, domain.ErrEVMNotSupported
}

func (f *FakeAdapter) SubmitTransaction(ctx context.Context, txBytes []byte) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	hash := fmt.Sprintf("FAKETX%d", len(f.Txs)+1)
	f.Txs[hash] = &domain.TxResult{Hash: hash, Height: f.Height}
	return hash, nil
}

func (f *FakeAdapter) GetReceipt(ctx context.Context, txHash string) (*domain.TxResult, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if t, ok := f.Txs[txHash]; ok {
		return t, nil
	}
	return nil, domain.ErrNotFound
}

func (f *FakeAdapter) GetLogs(ctx context.Context, query string) ([]*domain.TxResult, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := []*domain.TxResult{}
	for _, t := range f.Txs {
		out = append(out, t)
	}
	return out, nil
}

func (f *FakeAdapter) FinalityStatus(ctx context.Context) (string, error) { return "final", nil }

// Advance moves the fake chain forward (tests/indexer feeds).
func (f *FakeAdapter) Advance(hash string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.Height++
	f.Hash = hash
}
