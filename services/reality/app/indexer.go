package app

import (
	"fmt"

	"github.com/pokd/pokd/services/reality/domain"
	"github.com/pokd/pokd/services/reality/ports"
)

// Indexer projects chain blocks into the store with checkpoints and
// reorganization rollback. It is an ecosystem consumer: it depends only on
// ports.Store, so any chain feed shape can drive it.
type Indexer struct {
	store ports.Store
}

func NewIndexer(store ports.Store) *Indexer { return &Indexer{store: store} }

// ApplyBlock records a block's transactions. If a different hash was already
// applied at this height (reorg-shaped feed), projections at >= height are
// rolled back first, then the new block is applied.
func (ix *Indexer) ApplyBlock(height int64, hash string, txs []*domain.TxResult) (reorg bool, err error) {
	cp, err := ix.store.Checkpoint()
	if err != nil {
		return false, err
	}
	if cp.Blocks == nil {
		cp.Blocks = map[int64]string{}
	}
	if existing, ok := cp.Blocks[height]; ok && existing != hash {
		var evts []*domain.ProjectedEvent
		if err := ix.store.List(domain.KindIndexerEvts, &evts); err != nil {
			return false, err
		}
		for _, e := range evts {
			if e.Height >= height {
				if err := ix.store.Delete(domain.KindIndexerEvts, e.ID); err != nil {
					return false, err
				}
			}
		}
		for h := range cp.Blocks {
			if h >= height {
				delete(cp.Blocks, h)
			}
		}
		reorg = true
	}
	cp.Blocks[height] = hash
	cp.Height = height
	cp.Hash = hash
	for _, tx := range txs {
		ev := &domain.ProjectedEvent{
			ID:     fmt.Sprintf("%d:%s", height, tx.Hash),
			Height: height, Hash: hash, TxHash: tx.Hash, Kind: "tx",
		}
		if err := ix.store.Put(domain.KindIndexerEvts, ev.ID, ev); err != nil {
			return reorg, err
		}
	}
	if err := ix.store.SetCheckpoint(cp); err != nil {
		return reorg, err
	}
	return reorg, nil
}

// Events returns projected events.
func (ix *Indexer) Events() ([]*domain.ProjectedEvent, error) {
	var evts []*domain.ProjectedEvent
	if err := ix.store.List(domain.KindIndexerEvts, &evts); err != nil {
		return nil, err
	}
	return evts, nil
}
