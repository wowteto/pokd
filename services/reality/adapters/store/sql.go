package store

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"github.com/pokd/pokd/services/reality/domain"
)

// SQLStore is a portable database/sql repository (records table + JSON
// payloads). It runs against PostgreSQL (driver registered by the binary,
// e.g. _ "github.com/lib/pq") or any driver accepting the sqlite dialect
// branch. The normalized production schema target is migrations/001_init.sql;
// this store intentionally uses a portable subset so the same code serves
// local development and PostgreSQL.
type SQLStore struct {
	db       *sql.DB
	postgres bool
}

func NewSQLStore(db *sql.DB, dialect string) (*SQLStore, error) {
	s := &SQLStore{db: db, postgres: strings.EqualFold(dialect, "postgres")}
	if err := s.EnsureSchema(); err != nil {
		return nil, err
	}
	return s, nil
}

// q converts ? placeholders to $1..$n for PostgreSQL.
func (s *SQLStore) q(query string) string {
	if !s.postgres {
		return query
	}
	var b strings.Builder
	n := 0
	for _, r := range query {
		if r == '?' {
			n++
			b.WriteString("$" + strconv.Itoa(n))
		} else {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func (s *SQLStore) EnsureSchema() error {
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS reality_records (kind TEXT NOT NULL, id TEXT NOT NULL, payload TEXT NOT NULL, PRIMARY KEY (kind, id))`,
		`CREATE TABLE IF NOT EXISTS reality_idempotency (k TEXT PRIMARY KEY, request_hash TEXT NOT NULL, status INTEGER NOT NULL, body TEXT NOT NULL)`,
		`CREATE TABLE IF NOT EXISTS reality_audit (id TEXT PRIMARY KEY, payload TEXT NOT NULL)`,
		`CREATE TABLE IF NOT EXISTS reality_checkpoints (id INTEGER PRIMARY KEY, payload TEXT NOT NULL)`,
	}
	for _, st := range stmts {
		if _, err := s.db.Exec(st); err != nil {
			return err
		}
	}
	return nil
}

func (s *SQLStore) upsert(query string, args ...any) error {
	_, err := s.db.Exec(s.q(query), args...)
	return err
}

func (s *SQLStore) Put(kind, id string, v any) error {
	bz, err := json.Marshal(v)
	if err != nil {
		return err
	}
	if s.postgres {
		return s.upsert(`INSERT INTO reality_records(kind,id,payload) VALUES(?,?,?)
			ON CONFLICT(kind,id) DO UPDATE SET payload=EXCLUDED.payload`, kind, id, string(bz))
	}
	return s.upsert(`INSERT OR REPLACE INTO reality_records(kind,id,payload) VALUES(?,?,?)`, kind, id, string(bz))
}

func (s *SQLStore) Get(kind, id string, out any) (bool, error) {
	var payload string
	err := s.db.QueryRow(s.q(`SELECT payload FROM reality_records WHERE kind=? AND id=?`), kind, id).Scan(&payload)
	if err == sql.ErrNoRows {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, json.Unmarshal([]byte(payload), out)
}

func (s *SQLStore) List(kind string, out any) error {
	rows, err := s.db.Query(s.q(`SELECT payload FROM reality_records WHERE kind=? ORDER BY id`), kind)
	if err != nil {
		return err
	}
	defer rows.Close()
	merged := []json.RawMessage{}
	for rows.Next() {
		var p string
		if err := rows.Scan(&p); err != nil {
			return err
		}
		merged = append(merged, json.RawMessage(p))
	}
	if err := rows.Err(); err != nil {
		return err
	}
	bz, err := json.Marshal(merged)
	if err != nil {
		return err
	}
	return json.Unmarshal(bz, out)
}

func (s *SQLStore) Delete(kind, id string) error {
	_, err := s.db.Exec(s.q(`DELETE FROM reality_records WHERE kind=? AND id=?`), kind, id)
	return err
}

func (s *SQLStore) IdempotencyGet(key string) (*domain.IdemRecord, bool, error) {
	var rh, body string
	var status int
	err := s.db.QueryRow(s.q(`SELECT request_hash,status,body FROM reality_idempotency WHERE k=?`), key).Scan(&rh, &status, &body)
	if err == sql.ErrNoRows {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	return &domain.IdemRecord{Key: key, RequestHash: rh, Status: status, Body: body}, true, nil
}

func (s *SQLStore) IdempotencyPut(rec *domain.IdemRecord) error {
	if s.postgres {
		return s.upsert(`INSERT INTO reality_idempotency(k,request_hash,status,body) VALUES(?,?,?,?)
			ON CONFLICT(k) DO UPDATE SET request_hash=EXCLUDED.request_hash,status=EXCLUDED.status,body=EXCLUDED.body`,
			rec.Key, rec.RequestHash, rec.Status, rec.Body)
	}
	return s.upsert(`INSERT OR REPLACE INTO reality_idempotency(k,request_hash,status,body) VALUES(?,?,?,?)`,
		rec.Key, rec.RequestHash, rec.Status, rec.Body)
}

func (s *SQLStore) AuditAdd(ev *domain.AuditEvent) error {
	bz, err := json.Marshal(ev)
	if err != nil {
		return err
	}
	if s.postgres {
		return s.upsert(`INSERT INTO reality_audit(id,payload) VALUES(?,?)
			ON CONFLICT(id) DO UPDATE SET payload=EXCLUDED.payload`, ev.ID, string(bz))
	}
	return s.upsert(`INSERT OR REPLACE INTO reality_audit(id,payload) VALUES(?,?)`, ev.ID, string(bz))
}

func (s *SQLStore) AuditList() ([]*domain.AuditEvent, error) {
	rows, err := s.db.Query(`SELECT payload FROM reality_audit ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var evs []*domain.AuditEvent
	for rows.Next() {
		var p string
		if err := rows.Scan(&p); err != nil {
			return nil, err
		}
		var ev domain.AuditEvent
		if err := json.Unmarshal([]byte(p), &ev); err != nil {
			return nil, err
		}
		evs = append(evs, &ev)
	}
	return evs, rows.Err()
}

func (s *SQLStore) Checkpoint() (*domain.Checkpoint, error) {
	var payload string
	err := s.db.QueryRow(`SELECT payload FROM reality_checkpoints WHERE id=1`).Scan(&payload)
	if err == sql.ErrNoRows {
		return &domain.Checkpoint{Blocks: map[int64]string{}}, nil
	}
	if err != nil {
		return nil, err
	}
	var cp domain.Checkpoint
	if err := json.Unmarshal([]byte(payload), &cp); err != nil {
		return nil, err
	}
	if cp.Blocks == nil {
		cp.Blocks = map[int64]string{}
	}
	return &cp, nil
}

func (s *SQLStore) SetCheckpoint(cp *domain.Checkpoint) error {
	bz, err := json.Marshal(cp)
	if err != nil {
		return fmt.Errorf("checkpoint marshal: %w", err)
	}
	if s.postgres {
		return s.upsert(`INSERT INTO reality_checkpoints(id,payload) VALUES(1,?)
			ON CONFLICT(id) DO UPDATE SET payload=EXCLUDED.payload`, string(bz))
	}
	return s.upsert(`INSERT OR REPLACE INTO reality_checkpoints(id,payload) VALUES(1,?)`, string(bz))
}

func (s *SQLStore) Close() error { return s.db.Close() }
