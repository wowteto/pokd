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

const erc20TransferTopic = "0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef"

// EVMLog is an Ethereum transaction log entry checked for ERC-20 transfers.
type EVMLog struct {
	Address string   `json:"address"`
	Topics  []string `json:"topics"`
	Data    string   `json:"data"`
}

// EVMReceipt is the subset of eth_getTransactionReceipt we verify.
type EVMReceipt struct {
	Status      string   `json:"status"` // "0x1" success
	To          string   `json:"to"`
	From        string   `json:"from"`
	BlockNumber string   `json:"blockNumber"`
	Logs        []EVMLog `json:"logs"`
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

// CheckChainID verifies that the connected EVM RPC matches expectedHexChainID
// (e.g. "0x1" mainnet, "0x2105" Base, "0xaa36a7" Sepolia).
func (v *EVMVerifier) CheckChainID(ctx context.Context, expectedHexChainID string) error {
	if strings.TrimSpace(expectedHexChainID) == "" {
		return fmt.Errorf("evm: expected chain id is required")
	}
	actual, err := v.ChainID(ctx)
	if err != nil {
		return err
	}
	if !strings.EqualFold(strings.TrimSpace(actual), strings.TrimSpace(expectedHexChainID)) {
		return fmt.Errorf("evm: chain id mismatch %s != %s", actual, expectedHexChainID)
	}
	return nil
}

// VerifyERC20Transfer verifies an ERC-20 Transfer(from, to, value) event log
// on a confirmed, succeeded receipt for tokenContract with exactAmount transfer
// value (arbitrary uint256 precision, avoiding int64 truncation).
func (v *EVMVerifier) VerifyERC20Transfer(ctx context.Context, txHash, tokenContract, expectedTo, expectedFrom string, exactAmount *big.Int, minConfirmations int64) ([]byte, error) {
	if !isHexAddr(tokenContract) || !isHexAddr(expectedTo) {
		return nil, fmt.Errorf("evm: valid token_contract and expectedTo addresses required")
	}
	if expectedFrom != "" && !isHexAddr(expectedFrom) {
		return nil, fmt.Errorf("evm: invalid expectedFrom address %q", expectedFrom)
	}
	if exactAmount == nil || exactAmount.Sign() <= 0 {
		return nil, fmt.Errorf("evm: positive exactAmount required")
	}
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
	receipt, err := v.getReceipt(ctx, txHash)
	if err != nil {
		return nil, err
	}
	if receipt.Status != "0x1" {
		return nil, fmt.Errorf("evm: tx reverted (status %s)", receipt.Status)
	}
	transferred := new(big.Int)
	matchedLogs := 0
	for _, lg := range receipt.Logs {
		if !strings.EqualFold(lg.Address, tokenContract) || len(lg.Topics) < 3 {
			continue
		}
		if !strings.EqualFold(lg.Topics[0], erc20TransferTopic) {
			continue
		}
		fromAddr, okFrom := topicToAddress(lg.Topics[1])
		toAddr, okTo := topicToAddress(lg.Topics[2])
		if !okFrom || !okTo {
			continue
		}
		if expectedFrom != "" && !strings.EqualFold(fromAddr, expectedFrom) {
			continue
		}
		if !strings.EqualFold(toAddr, expectedTo) {
			continue
		}
		val, ok := parseHexUint(lg.Data)
		if !ok {
			return nil, fmt.Errorf("evm: invalid erc20 log data %q", lg.Data)
		}
		transferred.Add(transferred, val)
		matchedLogs++
	}
	if matchedLogs == 0 || transferred.Cmp(exactAmount) != 0 {
		return nil, fmt.Errorf("evm: erc20 transfer total %s != expected %s", transferred.String(), exactAmount.String())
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
	return ConfirmationHash("erc20:"+strings.ToLower(tokenContract), txHash, receipt.BlockNumber, transferred.String(), expectedTo), nil
}

func isHexAddr(s string) bool {
	if len(s) != 42 || !strings.HasPrefix(strings.ToLower(s), "0x") {
		return false
	}
	for _, c := range s[2:] {
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')) {
			return false
		}
	}
	return true
}

func topicToAddress(topic string) (string, bool) {
	t := strings.TrimPrefix(strings.ToLower(strings.TrimSpace(topic)), "0x")
	if len(t) != 64 {
		return "", false
	}
	addr := "0x" + t[24:]
	return addr, isHexAddr(addr)
}

func (v *EVMVerifier) rpc(ctx context.Context, method string, params []any, out any) error {
	if v.Client == nil {
		v.Client = &http.Client{Timeout: 30 * time.Second}
	}
	body, err := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": 1, "method": method, "params": params})
	if err != nil {
		return err
	}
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
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("evm rpc %s: http status %d", method, resp.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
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
