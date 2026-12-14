package adapter_test

import (
	"context"
	"testing"

	"github.com/pokd/pokd/services/settlement-adapters"
)

func request() adapter.PaymentRequest {
	return adapter.PaymentRequest{
		IdempotencyKey: "settle-1",
		SettlementID:   "settlement-abc",
		PayerRef:       "payer",
		PayeeRef:       "payee",
		Amount:         5000,
		Currency:       "USD",
	}
}

func TestIdempotentCreatePayment(t *testing.T) {
	a := adapter.NewMockAdapter("mock-bank")
	ctx := context.Background()

	first, err := a.CreatePayment(ctx, request())
	if err != nil {
		t.Fatal(err)
	}
	if first.Status != adapter.StatusSucceeded || len(first.ConfirmationHash) != 32 {
		t.Fatalf("unexpected first result: %+v", first)
	}

	second, err := a.CreatePayment(ctx, request())
	if err != nil {
		t.Fatal(err)
	}
	if second.ProviderRef != first.ProviderRef {
		t.Fatalf("idempotency broken: %q != %q", second.ProviderRef, first.ProviderRef)
	}
}

func TestQueryPayment(t *testing.T) {
	a := adapter.NewMockAdapter("mock-bank")
	ctx := context.Background()

	created, err := a.CreatePayment(ctx, request())
	if err != nil {
		t.Fatal(err)
	}
	queried, err := a.QueryPayment(ctx, created.ProviderRef)
	if err != nil {
		t.Fatal(err)
	}
	if queried.ProviderRef != created.ProviderRef {
		t.Fatalf("query mismatch: %+v", queried)
	}

	if _, err := a.QueryPayment(ctx, "missing"); err == nil {
		t.Fatal("expected error for unknown payment")
	}
}

func TestFailureInjection(t *testing.T) {
	a := adapter.NewMockAdapter("mock-bank")
	ctx := context.Background()
	a.FailNext()

	if _, err := a.CreatePayment(ctx, request()); err == nil {
		t.Fatal("expected injected failure")
	}
	// Retry succeeds and remains idempotent afterwards.
	result, err := a.CreatePayment(ctx, request())
	if err != nil {
		t.Fatal(err)
	}
	if result.Status != adapter.StatusSucceeded {
		t.Fatalf("unexpected status: %s", result.Status)
	}
}

func TestValidation(t *testing.T) {
	a := adapter.NewMockAdapter("mock-bank")
	ctx := context.Background()

	bad := request()
	bad.Amount = 0
	if _, err := a.CreatePayment(ctx, bad); err == nil {
		t.Fatal("expected amount validation error")
	}

	bad = request()
	bad.IdempotencyKey = ""
	if _, err := a.CreatePayment(ctx, bad); err == nil {
		t.Fatal("expected idempotency validation error")
	}
}
