package reality

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"sync"
	"time"
)

// Record kinds for the generic repository.
const (
	KindObjects      = "objects"
	KindOffers       = "offers"
	KindQuotes       = "quotes"
	KindDemands      = "demands"
	KindMatches      = "matches"
	KindRights       = "rights"
	KindAgents       = "agents"
	KindOrders       = "orders"
	KindFulfillments = "fulfillments"
	KindProofs       = "proofs"
	KindDisputes     = "disputes"
	KindBounties     = "bounties"
	KindAudit        = "audit"
	KindIndexerEvts  = "indexer_events"
)

// Store is the repository interface. The chain remains the source of
// commitment truth; the store is a rebuildable projection.
type Store interface {
	Put(kind, id string, v any) error
	Get(kind, id string, out any) (bool, error)
	List(kind string, out any) error // out must be pointer to slice
	Delete(kind, id string) error
	IdempotencyGet(key string) (*IdemRecord, bool, error)
	IdempotencyPut(rec *IdemRecord) error
	AuditAdd(ev *AuditEvent) error
	AuditList() ([]*AuditEvent, error)
	Checkpoint() (*Checkpoint, error)
	SetCheckpoint(cp *Checkpoint) error
	Close() error
}

// NewID returns a prefixed random id.
func NewID(prefix string) string {
	b := make([]byte, 12)
	_, _ = rand.Read(b)
	return prefix + "_" + hex.EncodeToString(b)
}

// --- MemStore ---

type MemStore struct {
	mu   sync.Mutex
	data map[string]map[string]json.RawMessage // kind -> id -> payload
	idem map[string]*IdemRecord
	cp   *Checkpoint
}

func NewMemStore() *MemStore {
	return &MemStore{data: map[string]map[string]json.RawMessage{}, idem: map[string]*IdemRecord{}}
}

func (s *MemStore) Put(kind, id string, v any) error {
	bz, err := json.Marshal(v)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.data[kind] == nil {
		s.data[kind] = map[string]json.RawMessage{}
	}
	s.data[kind][id] = bz
	return nil
}

func (s *MemStore) Get(kind, id string, out any) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	m, ok := s.data[kind]
	if !ok {
		return false, nil
	}
	bz, ok := m[id]
	if !ok {
		return false, nil
	}
	return true, json.Unmarshal(bz, out)
}

func (s *MemStore) List(kind string, out any) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	m := s.data[kind]
	ids := make([]string, 0, len(m))
	for id := range m {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	merged := make([]json.RawMessage, 0, len(ids))
	for _, id := range ids {
		merged = append(merged, m[id])
	}
	bz, err := json.Marshal(merged)
	if err != nil {
		return err
	}
	return json.Unmarshal(bz, out)
}

func (s *MemStore) Delete(kind, id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if m, ok := s.data[kind]; ok {
		delete(m, id)
	}
	return nil
}

func (s *MemStore) IdempotencyGet(key string) (*IdemRecord, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	r, ok := s.idem[key]
	return r, ok, nil
}

func (s *MemStore) IdempotencyPut(rec *IdemRecord) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.idem[rec.Key] = rec
	return nil
}

func (s *MemStore) AuditAdd(ev *AuditEvent) error { return s.Put(KindAudit, ev.ID, ev) }

func (s *MemStore) AuditList() ([]*AuditEvent, error) {
	var evs []*AuditEvent
	if err := s.List(KindAudit, &evs); err != nil {
		return nil, err
	}
	sort.Slice(evs, func(i, j int) bool { return evs[i].At.Before(evs[j].At) })
	return evs, nil
}

func (s *MemStore) Checkpoint() (*Checkpoint, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.cp == nil {
		return &Checkpoint{Blocks: map[int64]string{}}, nil
	}
	cp := *s.cp
	cp.Blocks = map[int64]string{}
	for k, v := range s.cp.Blocks {
		cp.Blocks[k] = v
	}
	return &cp, nil
}

func (s *MemStore) SetCheckpoint(cp *Checkpoint) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.cp = cp
	return nil
}

func (s *MemStore) Close() error { return nil }

// --- FileStore: MemStore with JSON snapshot persistence (durable local dev) ---

type fileSnapshot struct {
	Data map[string]map[string]json.RawMessage `json:"data"`
	Idem map[string]*IdemRecord                `json:"idem"`
	CP   *Checkpoint                           `json:"checkpoint,omitempty"`
}

type FileStore struct {
	*MemStore
	path string
}

func NewFileStore(path string) (*FileStore, error) {
	fs := &FileStore{MemStore: NewMemStore(), path: path}
	if bz, err := os.ReadFile(path); err == nil {
		var snap fileSnapshot
		if err := json.Unmarshal(bz, &snap); err != nil {
			return nil, fmt.Errorf("load file store: %w", err)
		}
		if snap.Data != nil {
			fs.data = snap.Data
		}
		if snap.Idem != nil {
			fs.idem = snap.Idem
		}
		fs.cp = snap.CP
	} else if !os.IsNotExist(err) {
		return nil, err
	}
	return fs, nil
}

func (s *FileStore) flushLocked() error {
	snap := fileSnapshot{Data: s.data, Idem: s.idem, CP: s.cp}
	bz, err := json.Marshal(snap)
	if err != nil {
		return err
	}
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, bz, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, s.path)
}

func (s *FileStore) persist() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.flushLocked()
}

func (s *FileStore) Put(kind, id string, v any) error {
	if err := s.MemStore.Put(kind, id, v); err != nil {
		return err
	}
	return s.persist()
}

func (s *FileStore) Delete(kind, id string) error {
	if err := s.MemStore.Delete(kind, id); err != nil {
		return err
	}
	return s.persist()
}

func (s *FileStore) IdempotencyPut(rec *IdemRecord) error {
	if err := s.MemStore.IdempotencyPut(rec); err != nil {
		return err
	}
	return s.persist()
}

func (s *FileStore) AuditAdd(ev *AuditEvent) error {
	if err := s.MemStore.AuditAdd(ev); err != nil {
		return err
	}
	return s.persist()
}

func (s *FileStore) SetCheckpoint(cp *Checkpoint) error {
	if err := s.MemStore.SetCheckpoint(cp); err != nil {
		return err
	}
	return s.persist()
}

// NowUTC is a small helper for timestamps.
func NowUTC() time.Time { return time.Now().UTC() }
