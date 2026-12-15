package domain

import "errors"

// ErrEVMNotSupported is returned by EVM-named adapter methods under Profile D
// (Phase Zero proved POKD has no EVM at any layer). Explicit documented
// deviation — never a silent fake success.
var ErrEVMNotSupported = errors.New("EVM not supported on POKD chain (Profile D): no eth_* namespace; use Cosmos RPC methods")

// TxResult is the adapter-level transaction result (chain vocabulary).
type TxResult struct {
	Hash   string `json:"hash"`
	Height int64  `json:"height"`
	Code   uint32 `json:"code"`
	Log    string `json:"log,omitempty"`
	RawLog string `json:"raw_log,omitempty"`
}
