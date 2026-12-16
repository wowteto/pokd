package anchor

import (
	"context"
	"crypto/sha256"
	"fmt"
	"strings"
	"sync"

	perhash "github.com/pokd/pokd/per/hash"

	"github.com/pokd/pokd/services/reality/domain"
)

// FakeAnchor is a deterministic in-memory anchor for tests/dev. It NEVER
// touches a chain; returned references are labelled by the caller through
// the fake chain id. Production wiring must use CosmosAnchor.
type FakeAnchor struct {
	ChainID string

	mu     sync.Mutex
	height int64
	count  int
	byID   map[string]*domain.AnchorRef
}

func NewFakeAnchor(chainID string) *FakeAnchor {
	if chainID == "" {
		chainID = "fake-anchor-dev"
	}
	return &FakeAnchor{ChainID: chainID, height: 100, byID: map[string]*domain.AnchorRef{}}
}

func (f *FakeAnchor) AnchorObject(ctx context.Context, intent domain.AnchorIntent) (*domain.AnchorRef, error) {
	if !strings.HasPrefix(intent.HolderDID, "did:") {
		return nil, fmt.Errorf("%w: holder DID must be a did:... value", domain.ErrValidation)
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if existing, ok := f.byID[intent.SubjectID]; ok {
		return existing, nil
	}
	digest := sha256.Sum256([]byte("pokd/reality/anchor/fake/v1\n" + intent.SubjectID + "\n" + intent.ContentHash))
	rightsID := "per:right:" + perhash.MultibaseBase32(digest[:])
	f.height++
	f.count++
	ref := &domain.AnchorRef{
		ChainID:  f.ChainID,
		Height:   f.height,
		TxHash:   fmt.Sprintf("FAKEANCHOR%d", f.count),
		RightsID: rightsID,
	}
	f.byID[intent.SubjectID] = ref
	return ref, nil
}

// Count returns how many distinct anchors were created.
func (f *FakeAnchor) Count() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.count
}
