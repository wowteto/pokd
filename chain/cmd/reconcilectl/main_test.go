package main

import (
	"crypto/sha256"
	"encoding/json"
	"testing"
)

func TestReconcileValidAndCorruptCrossModuleStates(t *testing.T) {
	confHash := make([]byte, 32)
	copy(confHash, sha256.New().Sum([]byte("ok")))

	validDoc := map[string]any{
		"chain_id": "pokd-mainnet-1",
		"app_state": map[string]any{
			"authority": map[string]any{
				"params": map[string]any{"max_power_bps": 3000, "authority": "pokd1qqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqv7j0u2"},
				"validators": []any{
					map[string]any{"operator_id": "op1", "power": "1"},
					map[string]any{"operator_id": "op2", "power": "1"},
					map[string]any{"operator_id": "op3", "power": "1"},
					map[string]any{"operator_id": "op4", "power": "1"},
				},
			},
			"settlement": map[string]any{
				"settlements": []any{
					map[string]any{
						"settlement_id": "s1", "rights_id": "r1", "amount": "500", "currency": "USD",
						"status": "settled", "provider_ref": "pr-1", "confirmation_hash": confHash,
					},
				},
			},
			"economics": map[string]any{
				"budgets": []any{map[string]any{"budget_id": "b1", "total_amount": "1000", "spent_amount": "500"}},
				"rewards": []any{map[string]any{
					"reward_id": "rw1", "settlement_id": "s1", "amount": "500", "currency": "USD", "state": "settled",
				}},
			},
			"nodecapital": map[string]any{
				"revenues": []any{map[string]any{
					"revenue_id": "rv1", "settlement_id": "s1", "gross_amount": "500",
					"distributable_profit": "500", "operator_share": "400", "backer_share": "100", "state": "settled",
				}},
			},
			"rights": map[string]any{
				"rights": []any{map[string]any{"rights_id": "r1", "state": "settled"}},
			},
			"sponsorship": map[string]any{
				"sponsors": []any{map[string]any{
					"sponsor_id": "sp1", "account_address": "pokd1sp", "budget_upokd": "1000", "spent_total_upokd": "250", "status": "active",
				}},
				"reserved_budgets": []any{map[string]any{"account_address": "pokd1sp", "reserved_upokd": "750"}},
			},
		},
	}

	raw, _ := json.Marshal(validDoc)
	rep, err := reconcileBytes("valid.json", raw)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !rep.Passed || len(rep.Findings) != 0 {
		t.Fatalf("expected clean pass, got findings: %+v", rep.Findings)
	}

	// Corrupt state: reward amount mismatches linked settlement + reserved budget drifts.
	badDoc := validDoc
	appState := badDoc["app_state"].(map[string]any)
	appState["economics"].(map[string]any)["rewards"].([]any)[0].(map[string]any)["amount"] = "9999"
	appState["sponsorship"].(map[string]any)["reserved_budgets"].([]any)[0].(map[string]any)["reserved_upokd"] = "100"

	badRaw, _ := json.Marshal(badDoc)
	badRep, err := reconcileBytes("bad.json", badRaw)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if badRep.Passed || len(badRep.Findings) < 2 {
		t.Fatalf("expected >= 2 findings, got %+v", badRep.Findings)
	}
}
