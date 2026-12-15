package app

import (
	"testing"

	"github.com/pokd/pokd/services/reality/adapters/store"
	"github.com/pokd/pokd/services/reality/domain"
)

func TestIndexerReorg(t *testing.T) {
	st := store.NewMemStore()
	ix := NewIndexer(st)
	tx1 := &domain.TxResult{Hash: "txA", Height: 5}
	reorg, err := ix.ApplyBlock(5, "hashA", []*domain.TxResult{tx1})
	if err != nil || reorg {
		t.Fatalf("apply A reorg=%v err=%v", reorg, err)
	}
	reorg, err = ix.ApplyBlock(5, "hashB", []*domain.TxResult{{Hash: "txB", Height: 5}})
	if err != nil || !reorg {
		t.Fatalf("apply B reorg=%v err=%v", reorg, err)
	}
	evts, _ := ix.Events()
	if len(evts) != 1 || evts[0].TxHash != "txB" || evts[0].Hash != "hashB" {
		t.Fatalf("events after reorg: %+v", evts)
	}
	cp, _ := st.Checkpoint()
	if cp.Height != 5 || cp.Hash != "hashB" {
		t.Fatalf("checkpoint %+v", cp)
	}
}
