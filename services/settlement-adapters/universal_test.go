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
