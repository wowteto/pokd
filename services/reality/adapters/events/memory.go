// Package events provides ecosystem adapter implementations of ports.EventBus.
package events

import (
	"context"
	"sync"

	"github.com/pokd/pokd/services/reality/domain"
)

// MemoryBus is an in-process event bus: it records every published event and
// fans out synchronously to subscribers. Suitable for single-binary deploys
// and tests; distributed deployments can substitute a queue-backed bus
// behind the same ports.EventBus interface without touching producers.
type MemoryBus struct {
	mu   sync.Mutex
	evts []domain.Event
	subs []func(domain.Event)
}

func NewMemoryBus() *MemoryBus { return &MemoryBus{} }

// Subscribe registers a consumer handler. Handlers run on the publisher's
// goroutine; they must be fast and must not fail the publisher.
func (b *MemoryBus) Subscribe(fn func(domain.Event)) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.subs = append(b.subs, fn)
}

func (b *MemoryBus) Publish(ctx context.Context, ev domain.Event) error {
	if ev.ID == "" {
		ev.ID = domain.NewID("evt")
	}
	b.mu.Lock()
	b.evts = append(b.evts, ev)
	subs := append([]func(domain.Event){}, b.subs...)
	b.mu.Unlock()
	for _, fn := range subs {
		fn(ev)
	}
	return nil
}

// List returns a copy of all published events (ports.EventLister).
func (b *MemoryBus) List() []domain.Event {
	b.mu.Lock()
	defer b.mu.Unlock()
	out := make([]domain.Event, len(b.evts))
	copy(out, b.evts)
	return out
}
