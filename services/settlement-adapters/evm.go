package adapter

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"strings"
	"time"
)

// EVMVerifier verifies a payment receipt on any EVM chain via public JSON-RPC.
// No API keys or provider accounts are required: the payer transfers funds
// directly to the payee address, and anyone can verify the receipt.
type EVMVerifier struct {
	RPCURL string
	Client *http.Client
}

// NewEVMVerifier creates a verifier for an RPC endpoint (any EVM chain).
func NewEVMVerifier(rpcURL string) *EVMVerifier {
	return &EVMVerifier{RPCURL: strings.TrimSuffix(rpcURL, "/"), Client: &http.Client{Timeout: 30 * time.Second}}
}

// EVMReceipt is the subset of eth_getTransactionReceipt we verify.
type EVMReceipt struct {
	Status      string `json:"status"` // "0x1" success
	To          string `json:"to"`
	From        string `json:"from"`
	BlockNumber string `json:"blockNumber"`
}

// EVMTransaction is the subset of eth_getTransactionByHash we verify.
type EVMTransaction struct {
	Hash  string `json:"hash"`
	From  string `json:"from"`
	To    string `json:"to"`
	Value string `json:"value"` // hex wei
}

// VerifyPayment checks that txHash exists, succeeded, pays expectedTo at
// least minAmountWei. It returns the confirmation evidence hash binding the
// tx hash, chain receipt block, amount and payee.
func (v *EVMVerifier) VerifyPayment(ctx context.Context, txHash, expectedTo string, minAmountWei *big.Int) ([]byte, error) {
	tx, err := v.getTransaction(ctx, txHash)
	if err != nil {
		return nil, err
	}
	if !strings.EqualFold(tx.Hash, txHash) {
		return nil, fmt.Errorf("evm: tx hash mismatch %s != %s", tx.Hash, txHash)
	}
	if !strings.EqualFold(tx.To, expectedTo) {
		return nil, fmt.Errorf("evm: tx pays %s, expected %s", tx.To, expectedTo)
	}
	amount, ok := new(big.Int).SetString(strings.TrimPrefix(tx.Value, "0x"), 16)
	if !ok {
		return nil, fmt.Errorf("evm: invalid tx value %q", tx.Value)
	}
	if amount.Cmp(minAmountWei) < 0 {
		return nil, fmt.Errorf("evm: tx value %s below required %s", amount, minAmountWei)
	}
	receipt, err := v.getReceipt(ctx, txHash)
	if err != nil {
		return nil, err
	}
	if receipt.Status != "0x1" {
		return nil, fmt.Errorf("evm: tx reverted (status %s)", receipt.Status)
	}
	if !strings.EqualFold(receipt.To, expectedTo) {
		return nil, fmt.Errorf("evm: receipt to %s != expected %s", receipt.To, expectedTo)
	}
	return ConfirmationHash("evm", txHash, receipt.BlockNumber, amount.String(), expectedTo), nil
}

func parseHexUint(s string) (*big.Int, bool) {
	return new(big.Int).SetString(strings.TrimPrefix(s, "0x"), 16)
}

// ChainID returns the eth_chainId of the configured endpoint (hex string).
func (v *EVMVerifier) ChainID(ctx context.Context) (string, error) {
	var id string
	if err := v.rpc(ctx, "eth_chainId", []any{}, &id); err != nil {
		return "", err
	}
	return id, nil
}

// VerifyPaymentExact is the strict variant used for settlement binding
// (audit F-02): the returned tx must be the requested hash, pay exactly
// exactAmountWei to expectedTo, have a successful receipt, and be buried at
// least minConfirmations blocks deep. When expectedFrom is non-empty the
// payer (tx.From and receipt.From) must match it (audit R3-03).
func (v *EVMVerifier) VerifyPaymentExact(ctx context.Context, txHash, expectedTo, expectedFrom string, exactAmountWei *big.Int, minConfirmations int64) ([]byte, error) {
	tx, err := v.getTransaction(ctx, txHash)
	if err != nil {
		return nil, err
	}
	if !strings.EqualFold(tx.Hash, txHash) {
		return nil, fmt.Errorf("evm: tx hash mismatch %s != %s", tx.Hash, txHash)
	}
	if expectedFrom != "" && !strings.EqualFold(tx.From, expectedFrom) {
		return nil, fmt.Errorf("evm: tx payer %s != expected %s", tx.From, expectedFrom)
	}
	if !strings.EqualFold(tx.To, expectedTo) {
		return nil, fmt.Errorf("evm: tx pays %s, expected %s", tx.To, expectedTo)
	}
	amount, ok := parseHexUint(tx.Value)
	if !ok {
		return nil, fmt.Errorf("evm: invalid tx value %q", tx.Value)
	}
	if amount.Cmp(exactAmountWei) != 0 {
		return nil, fmt.Errorf("evm: tx value %s != exact required %s", amount, exactAmountWei)
	}
	receipt, err := v.getReceipt(ctx, txHash)
	if err != nil {
		return nil, err
	}
	if receipt.Status != "0x1" {
		return nil, fmt.Errorf("evm: tx reverted (status %s)", receipt.Status)
	}
	if !strings.EqualFold(receipt.To, expectedTo) {
		return nil, fmt.Errorf("evm: receipt to %s != expected %s", receipt.To, expectedTo)
	}
	if expectedFrom != "" && receipt.From != "" && !strings.EqualFold(receipt.From, expectedFrom) {
		return nil, fmt.Errorf("evm: receipt payer %s != expected %s", receipt.From, expectedFrom)
	}
	blockNum, ok := parseHexUint(receipt.BlockNumber)
	if !ok {
		return nil, fmt.Errorf("evm: invalid receipt block %q", receipt.BlockNumber)
	}
	if minConfirmations > 0 {
		var tipStr string
		if err := v.rpc(ctx, "eth_blockNumber", []any{}, &tipStr); err != nil {
			return nil, err
		}
		tip, ok := parseHexUint(tipStr)
		if !ok {
			return nil, fmt.Errorf("evm: invalid block number %q", tipStr)
		}
		confirmations := new(big.Int).Sub(tip, blockNum)
		if confirmations.Cmp(big.NewInt(minConfirmations-1)) < 0 {
			return nil, fmt.Errorf("evm: only %s confirmations, need %d", confirmations, minConfirmations)
		}
	}
	return ConfirmationHash("evm", txHash, receipt.BlockNumber, amount.String(), expectedTo), nil
}

func (v *EVMVerifier) rpc(ctx context.Context, method string, params []any, out any) error {
	body, _ := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": 1, "method": method, "params": params})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, v.RPCURL, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := v.Client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	var rpcResp struct {
		Result json.RawMessage `json:"result"`
		Error  *struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal(data, &rpcResp); err != nil {
		return err
	}
	if rpcResp.Error != nil {
		return fmt.Errorf("evm rpc %s: %s", method, rpcResp.Error.Message)
	}
	if len(rpcResp.Result) == 0 || string(rpcResp.Result) == "null" {
		return fmt.Errorf("evm rpc %s: not found", method)
	}
	return json.Unmarshal(rpcResp.Result, out)
}

func (v *EVMVerifier) getTransaction(ctx context.Context, hash string) (*EVMTransaction, error) {
	var tx EVMTransaction
	if err := v.rpc(ctx, "eth_getTransactionByHash", []any{hash}, &tx); err != nil {
		return nil, err
	}
	return &tx, nil
}

func (v *EVMVerifier) getReceipt(ctx context.Context, hash string) (*EVMReceipt, error) {
	var receipt EVMReceipt
	if err := v.rpc(ctx, "eth_getTransactionReceipt", []any{hash}, &receipt); err != nil {
		return nil, err
	}
	return &receipt, nil
}

// ConfirmationHash derives the on-chain confirmation evidence hash from the
// verified payment facts. The same function is used by every rail so the
// evidence format is uniform.
func ConfirmationHash(rail, ref, blockOrRef, amount, payee string) []byte {
	h := sha256.Sum256([]byte("pokd/settlement/confirmation/v1|" + rail + "|" + ref + "|" + blockOrRef + "|" + amount + "|" + strings.ToLower(payee)))
	return h[:]
}
