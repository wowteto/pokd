package main

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	verttypes "github.com/pokd/pokd/chain/x/verification/types"
	settloadapters "github.com/pokd/pokd/services/settlement-adapters"
)

func TestMobilegwDurableStateEVMConfirmERC20AndStrictWebhooks(t *testing.T) {
	statePath := filepath.Join(t.TempDir(), "mobilegw-state.json")
	var txCalls [][]string

	newGW := func() *gateway {
		return &gateway{
			chainID:           "pokd-test-1",
			owner:             "pokd1relayer",
			webhookSecret:     "whsec",
			strictWebhooks:    true,
			seenWebhookEvents: map[string]bool{},
			evmRPC:            "http://127.0.0.1:8545",
			evmChainID:        "0x1",
			evmConfirmations:  12,
			erc20Contracts:    map[string]string{"USDC": "0xa0b86991c6218b36c1d19d4a2e9eb0ce3606eb48"},
			consumedEVMHashes: map[string]string{},
			stateFile:         statePath,
			tasks:             map[string]*taskInfo{},
			queryFn: func(args ...string) (map[string]any, error) {
				if args[0] == "settlement" && args[1] == "settlement" {
					id := args[2]
					if id == "s-erc20" {
						return map[string]any{
							"settlement": map[string]any{
								"status":      "pending",
								"amount":      "1500000",
								"currency":    "USDC",
								"provider_id": "evm-usdc",
								"payee_ref":   "0x1111111111111111111111111111111111111111",
								"payer_ref":   "0x2222222222222222222222222222222222222222",
							},
						}, nil
					}
					return map[string]any{
						"settlement": map[string]any{
							"status":      "pending",
							"amount":      "25000",
							"currency":    "USD",
							"provider_id": "bank",
							"payee_ref":   "acct-1",
							"payer_ref":   "acct-2",
						},
					}, nil
				}
				return map[string]any{}, nil
			},
			runTxFn: func(args ...string) (map[string]any, error) {
				txCalls = append(txCalls, args)
				return map[string]any{"txhash": "TX1"}, nil
			},
			evmFn: func(_ context.Context, _ string, _ string, _ string, _ *big.Int, tokenContract string) (string, error) {
				if tokenContract != "0xa0b86991c6218b36c1d19d4a2e9eb0ce3606eb48" {
					return "", errors.New("unexpected token contract")
				}
				return "0xok", nil
			},
		}
	}

	g := newGW()
	mux := g.routes()

	// Unpinned / wrong ERC-20 token contract must fail.
	badEVMBody, _ := json.Marshal(evmConfirmRequest{
		SettlementID:  "s-erc20",
		TxHash:        "0xdeadbeef",
		ExpectedTo:    "0x1111111111111111111111111111111111111111",
		AmountWei:     "1500000",
		TokenContract: "0x9999999999999999999999999999999999999999",
	})
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/evm/confirm", bytes.NewReader(badEVMBody)))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 on unpinned contract, got %d (%s)", rec.Code, rec.Body.String())
	}

	// Valid pinned ERC-20 confirm succeeds and persists txHash to disk.
	okEVMBody, _ := json.Marshal(evmConfirmRequest{
		SettlementID: "s-erc20",
		TxHash:       "0xDEADBEEF",
		ExpectedTo:   "0x1111111111111111111111111111111111111111",
		AmountWei:    "1500000",
	})
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/evm/confirm", bytes.NewReader(okEVMBody)))
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on ERC-20 confirm, got %d (%s)", rec.Code, rec.Body.String())
	}

	// Strict webhooks reject missing Timestamp/EventID.
	legacyEv, _ := json.Marshal(settloadapters.WebhookEvent{
		IdempotencyKey: "s-bank", ProviderRef: "pr1", Status: "succeeded", Amount: 25000, Currency: "USD",
	})
	legacySig := hex.EncodeToString(settloadapters.ComputeWebhookSignature(legacyEv, "whsec"))
	req := httptest.NewRequest(http.MethodPost, "/webhooks/bank", bytes.NewReader(legacyEv))
	req.Header.Set("X-POKD-Signature", legacySig)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 in strict webhook mode without timestamp/event_id, got %d", rec.Code)
	}

	// Strict webhook with Timestamp + EventID succeeds.
	goodEv, _ := json.Marshal(settloadapters.WebhookEvent{
		IdempotencyKey: "s-bank", ProviderRef: "pr1", Status: "succeeded", Amount: 25000, Currency: "USD",
		Timestamp: time.Now().Unix(), EventID: "evt-1",
	})
	goodSig := hex.EncodeToString(settloadapters.ComputeWebhookSignature(goodEv, "whsec"))
	req = httptest.NewRequest(http.MethodPost, "/webhooks/bank", bytes.NewReader(goodEv))
	req.Header.Set("X-POKD-Signature", goodSig)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on valid strict webhook, got %d (%s)", rec.Code, rec.Body.String())
	}

	// Simulate restart: new gateway loads persisted state and blocks BOTH replays.
	g2 := newGW()
	if err := g2.loadState(); err != nil {
		t.Fatal(err)
	}
	mux2 := g2.routes()

	rec = httptest.NewRecorder()
	mux2.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/evm/confirm", bytes.NewReader(okEVMBody)))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected restarted gateway to reject consumed EVM hash, got %d", rec.Code)
	}

	req2 := httptest.NewRequest(http.MethodPost, "/webhooks/bank", bytes.NewReader(goodEv))
	req2.Header.Set("X-POKD-Signature", goodSig)
	rec = httptest.NewRecorder()
	mux2.ServeHTTP(rec, req2)
	if rec.Code != http.StatusConflict {
		t.Fatalf("expected restarted gateway to reject replayed webhook event, got %d", rec.Code)
	}
}

func TestHandleRegisterKeyMismatchRejectsInsteadOfIgnoringError(t *testing.T) {
	pub1, priv1, _ := ed25519.GenerateKey(rand.Reader)
	pub2, _, _ := ed25519.GenerateKey(rand.Reader)
	did := "did:pokd:v-test"
	owner := "pokd1relayer"
	pop := ed25519.Sign(priv1, verttypes.RegistrationBytes(did, pub1, owner))

	g := &gateway{
		owner: owner,
		queryFn: func(args ...string) (map[string]any, error) {
			return map[string]any{
				"verifier": map[string]any{
					"did":            did,
					"ed25519_pubkey": base64.StdEncoding.EncodeToString(pub2),
				},
			}, nil
		},
		runTxFn: func(args ...string) (map[string]any, error) {
			return nil, fmt.Errorf("duplicate verifier")
		},
		tasks: map[string]*taskInfo{},
	}
	body, _ := json.Marshal(registerRequest{
		DID:             did,
		PubkeyHex:       hex.EncodeToString(pub1),
		PopSignatureHex: hex.EncodeToString(pop),
	})
	rec := httptest.NewRecorder()
	g.routes().ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/register", bytes.NewReader(body)))
	if rec.Code != http.StatusConflict {
		t.Fatalf("expected 409 conflict when DID belongs to different pubkey, got %d (%s)", rec.Code, rec.Body.String())
	}
}
