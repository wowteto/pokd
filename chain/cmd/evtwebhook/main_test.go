package main

import (
	"testing"
)

func TestGroupAttributesAndPayloads(t *testing.T) {
	events := map[string][]string{
		"settlement_settled.settlement_id": {"abc123"},
		"settlement_settled.provider_id":   {"mock-bank"},
		"message.action":                   {"/pokd.settlement.v1.MsgSubmitConfirmation"},
		"tx.hash":                          {"DEADBEEF"},
	}
	grouped := groupAttributes(events)
	if len(grouped["settlement_settled"]) != 2 {
		t.Fatalf("expected 2 settlement attributes, got %v", grouped)
	}
	payloads := buildPayloads("pokd-localnet-1", "DEADBEEF", 42, grouped)
	if len(payloads) != 1 {
		t.Fatalf("expected 1 domain payload (message/tx filtered), got %d", len(payloads))
	}
	p := payloads[0]
	if p.EventType != "settlement_settled" || p.ChainID != "pokd-localnet-1" || p.Height != 42 {
		t.Fatalf("unexpected payload: %+v", p)
	}
	if p.Attributes["settlement_id"][0] != "abc123" {
		t.Fatalf("attribute mismatch: %+v", p.Attributes)
	}
}

func TestEventIDDeterministic(t *testing.T) {
	attrs := map[string][]string{"b": {"2"}, "a": {"1"}}
	id1 := eventID("TXHASH", 7, "settlement_settled", attrs)
	id2 := eventID("TXHASH", 7, "settlement_settled", map[string][]string{"a": {"1"}, "b": {"2"}})
	if id1 != id2 {
		t.Fatalf("event id not deterministic: %s vs %s", id1, id2)
	}
	if other := eventID("TXHASH", 8, "settlement_settled", attrs); other == id1 {
		t.Fatal("event id must change with height")
	}
}
