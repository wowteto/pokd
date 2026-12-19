package store

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"sync"

	"github.com/pokd/pokd/services/reality/domain"
)

// Store implementations (MemStore/FileStore) live here; the repository
// interface itself is ports.Store. Record-kind constants are domain
// vocabulary (domain.Kind*).

// --- MemStore ---

type MemStore struct {
	mu   sync.Mutex
	data map[string]map[string]json.RawMessage // kind -> id -> payload
	idem map[string]*domain.IdemRecord
	cp   *domain.Checkpoint
}

func NewMemStore() *MemStore {
	return &MemStore{data: map[string]map[string]json.RawMessage{}, idem: map[string]*domain.IdemRecord{}}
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

func (s *MemStore) IdempotencyGet(key string) (*domain.IdemRecord, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	r, ok := s.idem[key]
	return r, ok, nil
}

func (s *MemStore) IdempotencyPut(rec *domain.IdemRecord) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.idem[rec.Key] = rec
	return nil
}

func (s *MemStore) AuditAdd(ev *domain.AuditEvent) error { return s.Put(domain.KindAudit, ev.ID, ev) }

func (s *MemStore) AuditList() ([]*domain.AuditEvent, error) {
	var evs []*domain.AuditEvent
	if err := s.List(domain.KindAudit, &evs); err != nil {
		return nil, err
	}
	sort.Slice(evs, func(i, j int) bool { return evs[i].At.Before(evs[j].At) })
	return evs, nil
}

func (s *MemStore) Checkpoint() (*domain.Checkpoint, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.cp == nil {
		return &domain.Checkpoint{Blocks: map[int64]string{}}, nil
	}
	cp := *s.cp
	cp.Blocks = map[int64]string{}
	for k, v := range s.cp.Blocks {
		cp.Blocks[k] = v
	}
	return &cp, nil
}

func (s *MemStore) SetCheckpoint(cp *domain.Checkpoint) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.cp = cp
	return nil
}

func (s *MemStore) Close() error { return nil }

// --- FileStore: MemStore with JSON snapshot persistence (durable local dev) ---

type fileSnapshot struct {
	Data map[string]map[string]json.RawMessage `json:"data"`
	Idem map[string]*domain.IdemRecord         `json:"idem"`
	CP   *domain.Checkpoint                    `json:"checkpoint,omitempty"`
}

type FileStore struct {
	*MemStore
	path string
}

func NewFileStore(path string) (*FileStore, error) {
	fs := &FileStore{MemStore: NewMemStore(), path: path}
	if bz, err := os.ReadFile(path); err == nil { // #nosec G304 -- path is the operator-configured FileStore snapshot path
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
	dir := filepath.Dir(s.path)
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".reality-store-*.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	if _, err := tmp.Write(bz); err != nil {
		_ = tmp.Close()
		_ = os.Remove(tmpName)
		return err
	}
	_ = tmp.Chmod(0o600)
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmpName)
		return err
	}
	return os.Rename(tmpName, s.path)
}

func (s *FileStore) Put(kind, id string, v any) error {
	raw, err := json.Marshal(v)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.data[kind] == nil {
		s.data[kind] = map[string]json.RawMessage{}
	}
	s.data[kind][id] = json.RawMessage(raw)
	return s.flushLocked()
}

func (s *FileStore) Delete(kind, id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.data[kind] != nil {
		delete(s.data[kind], id)
	}
	return s.flushLocked()
}

func (s *FileStore) IdempotencyPut(rec *domain.IdemRecord) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.idem[rec.Key] = rec
	return s.flushLocked()
}

func (s *FileStore) AuditAdd(ev *domain.AuditEvent) error {
	return s.Put(domain.KindAudit, ev.ID, ev)
}

func (s *FileStore) SetCheckpoint(cp *domain.Checkpoint) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.cp = cp
	return s.flushLocked()
}
