package chain

import (
	"context"
	"errors"
	"testing"

	"github.com/pokd/pokd/services/reality/domain"
)

func TestProfileDEVMMethods(t *testing.T) {
	ctx := context.Background()
	fake := NewFakeAdapter("pokd-test")
	if _, err := fake.GetCode(ctx, "0xabc"); !errors.Is(err, domain.ErrEVMNotSupported) {
		t.Fatalf("fake GetCode err=%v", err)
	}
	if _, err := fake.Call(ctx, "0xabc", nil); !errors.Is(err, domain.ErrEVMNotSupported) {
		t.Fatalf("fake Call err=%v", err)
	}
	if _, err := fake.EstimateGas(ctx, nil); !errors.Is(err, domain.ErrEVMNotSupported) {
		t.Fatalf("fake EstimateGas err=%v", err)
	}
	cosmos := &CosmosAdapter{RPCURL: "http://127.0.0.1:1"}
	if _, err := cosmos.GetCode(ctx, "pokd1abc"); !errors.Is(err, domain.ErrEVMNotSupported) {
		t.Fatalf("cosmos GetCode err=%v", err)
	}
	if id, err := fake.ChainID(ctx); err != nil || id != "pokd-test" {
		t.Fatalf("chain id %q %v", id, err)
	}
}
