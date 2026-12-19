package adapter_test

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"math/big"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/pokd/pokd/services/settlement-adapters"
)

func evmMockServer(t *testing.T, txValueHex string, status string) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Method string `json:"method"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		w.Header().Set("Content-Type", "application/json")
		switch req.Method {
		case "eth_getTransactionByHash":
			_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":1,"result":{"hash":"0xabc","from":"0x1111111111111111111111111111111111111111","to":"0x2222222222222222222222222222222222222222","value":"` + txValueHex + `"}}`))
		case "eth_getTransactionReceipt":
			_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":1,"result":{"status":"` + status + `","to":"0x2222222222222222222222222222222222222222","from":"0x1111111111111111111111111111111111111111","blockNumber":"0x64"}}`))
		default:
			_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":1,"result":null}`))
		}
	}))
}

func TestEVMVerifierAcceptsValidPayment(t *testing.T) {
	// 5000 units at 18 decimals = 0x1388 * 10^18? Use smaller: 1 token = 10^18 wei.
	amount := new(big.Int).Exp(big.NewInt(10), big.NewInt(18), nil)
	srv := evmMockServer(t, "0xde0b6b3a7640000", "0x1") // 1e18 wei
	defer srv.Close()

	v := adapter.NewEVMVerifier(srv.URL)
	hash, err := v.VerifyPayment(context.Background(), "0xabc", "0x2222222222222222222222222222222222222222", amount)
	if err != nil {
		t.Fatal(err)
	}
	if len(hash) != 32 {
		t.Fatalf("confirmation hash must be 32 bytes, got %d", len(hash))
	}
}

func TestEVMVerifierRejectsUnderpaymentAndRevert(t *testing.T) {
	srv := evmMockServer(t, "0xde0b6b3a7640000", "0x1")
	defer srv.Close()
	v := adapter.NewEVMVerifier(srv.URL)

	two := new(big.Int).Exp(big.NewInt(2), big.NewInt(18), nil)
	// fix: 2e18
	two.Mul(two, big.NewInt(1))
	_ = two
	bigAmount := new(big.Int).Mul(big.NewInt(2), new(big.Int).Exp(big.NewInt(10), big.NewInt(18), nil))
	if _, err := v.VerifyPayment(context.Background(), "0xabc", "0x2222222222222222222222222222222222222222", bigAmount); err == nil {
		t.Fatal("expected underpayment rejection")
	}

	srv2 := evmMockServer(t, "0xde0b6b3a7640000", "0x0")
	defer srv2.Close()
	v2 := adapter.NewEVMVerifier(srv2.URL)
	one := new(big.Int).Exp(big.NewInt(10), big.NewInt(18), nil)
	if _, err := v2.VerifyPayment(context.Background(), "0xabc", "0x2222222222222222222222222222222222222222", one); err == nil {
		t.Fatal("expected revert rejection")
	}

	if _, err := v.VerifyPayment(context.Background(), "0xabc", "0x3333333333333333333333333333333333333333", one); err == nil {
		t.Fatal("expected wrong-payee rejection")
	}
}

func TestWebhookVerification(t *testing.T) {
	secret := "test-secret"
	body := []byte(`{"idempotency_key":"settle-1","provider_ref":"psp-tx-9","status":"succeeded","amount":5000,"currency":"USD"}`)
	sig := hex.EncodeToString(adapter.ComputeWebhookSignature(body, secret))

	verifier := adapter.WebhookVerifier{Secret: secret}
	ev, err := verifier.Verify(body, sig)
	if err != nil {
		t.Fatal(err)
	}
	if ev.ProviderRef != "psp-tx-9" || ev.Amount != 5000 {
		t.Fatalf("unexpected event: %+v", ev)
	}
	if len(ev.ConfirmationHashForEvent()) != 32 {
		t.Fatal("confirmation hash must be 32 bytes")
	}

	// Tampered body fails.
	tampered := []byte(strings.Replace(string(body), "5000", "9000", 1))
	if _, err := verifier.Verify(tampered, sig); err == nil {
		t.Fatal("expected signature mismatch")
	}

	// Wrong secret fails.
	bad := adapter.WebhookVerifier{Secret: "wrong"}
	if _, err := bad.Verify(body, sig); err == nil {
		t.Fatal("expected wrong-secret rejection")
	}
}

// Audit R3-03: exact EVM verification binds the payer address.
func TestEVMExactPayerBinding(t *testing.T) {
	srv := evmMockServer(t, "0xde0b6b3a7640000", "0x1") // 1e18 wei, from 0x1111..., to 0x2222...
	defer srv.Close()
	v := adapter.NewEVMVerifier(srv.URL)
	one := new(big.Int).Exp(big.NewInt(10), big.NewInt(18), nil)

	if _, err := v.VerifyPaymentExact(context.Background(), "0xabc",
		"0x2222222222222222222222222222222222222222",
		"0x1111111111111111111111111111111111111111", one, 0); err != nil {
		t.Fatalf("correct payer must verify: %v", err)
	}
	if _, err := v.VerifyPaymentExact(context.Background(), "0xabc",
		"0x2222222222222222222222222222222222222222",
		"0x9999999999999999999999999999999999999999", one, 0); err == nil {
		t.Fatal("expected payer mismatch rejection (R3-03)")
	}
	two := new(big.Int).Mul(big.NewInt(2), one)
	if _, err := v.VerifyPaymentExact(context.Background(), "0xabc",
		"0x2222222222222222222222222222222222222222",
		"0x1111111111111111111111111111111111111111", two, 0); err == nil {
		t.Fatal("expected exact-amount rejection")
	}
}

func TestEVMERC20TransferAndChainIDAndHTTPStatus(t *testing.T) {
	usdcContract := "0xa0b86991c6218b36c1d19d4a2e9eb0ce3606eb48"
	payer := "0x1111111111111111111111111111111111111111"
	payee := "0x2222222222222222222222222222222222222222"
	payerTopic := "0x0000000000000000000000001111111111111111111111111111111111111111"
	payeeTopic := "0x0000000000000000000000002222222222222222222222222222222222222222"
	wrongPayeeTopic := "0x0000000000000000000000003333333333333333333333333333333333333333"
	// 5000000 (5 USDC in 6 decimals) = 0x4c4b40
	amountData := "0x00000000000000000000000000000000000000000000000000000000004c4b40"

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Method string `json:"method"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		w.Header().Set("Content-Type", "application/json")
		switch req.Method {
		case "eth_chainId":
			_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":1,"result":"0x1"}`))
		case "eth_blockNumber":
			_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":1,"result":"0x70"}`))
		case "eth_getTransactionByHash":
			_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":1,"result":{"hash":"0xerc","from":"` + payer + `","to":"` + usdcContract + `","value":"0x0"}}`))
		case "eth_getTransactionReceipt":
			_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":1,"result":{"status":"0x1","to":"` + usdcContract + `","from":"` + payer + `","blockNumber":"0x64","logs":[{"address":"` + usdcContract + `","topics":["0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef","` + payerTopic + `","` + wrongPayeeTopic + `"],"data":"` + amountData + `"},{"address":"` + usdcContract + `","topics":["0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef","` + payerTopic + `","` + payeeTopic + `"],"data":"` + amountData + `"}]}}`))
		}
	}))
	defer srv.Close()

	v := adapter.NewEVMVerifier(srv.URL)
	if err := v.CheckChainID(context.Background(), "0x1"); err != nil {
		t.Fatalf("CheckChainID(0x1): %v", err)
	}
	if err := v.CheckChainID(context.Background(), "0x2"); err == nil {
		t.Fatal("expected chain ID mismatch rejection")
	}
	hash, err := v.VerifyERC20Transfer(context.Background(), "0xerc", usdcContract, payee, payer, big.NewInt(5000000), 12)
	if err != nil {
		t.Fatalf("VerifyERC20Transfer: %v", err)
	}
	if len(hash) != 32 {
		t.Fatalf("expected 32-byte hash, got %d", len(hash))
	}
	// Too high confirmation requirement must fail.
	if _, err := v.VerifyERC20Transfer(context.Background(), "0xerc", usdcContract, payee, payer, big.NewInt(5000000), 50); err == nil {
		t.Fatal("expected insufficient confirmations rejection")
	}

	errSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "gateway down", http.StatusBadGateway)
	}))
	defer errSrv.Close()
	if _, err := adapter.NewEVMVerifier(errSrv.URL).ChainID(context.Background()); err == nil {
		t.Fatal("expected non-2xx HTTP error")
	}
}
