package vault

import (
	"crypto/hmac"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"fmt"
	"strings"
	"time"
)

// AuditEntry represents a single audit log entry.
type AuditEntry struct {
	ID        int64     `json:"id"`
	Action    string    `json:"action"`
	Client    string    `json:"client,omitempty"`
	Project   string    `json:"project,omitempty"`
	Variables string    `json:"variables,omitempty"`
	Timestamp time.Time `json:"timestamp"`
	PrevHash  string    `json:"prev_hash,omitempty"`
	EntryHash string    `json:"entry_hash,omitempty"`
}

// LogAudit records an action in the audit log.
func (s *Store) LogAudit(action, client, project string, variables []string) error {
	vars := strings.Join(variables, ",")
	now := time.Now().UTC()
	prevHash, err := s.lastAuditHash()
	if err != nil {
		return err
	}
	entryHash := s.computeAuditHash(action, client, project, vars, now, prevHash)
	_, err = s.db.Exec(
		`INSERT INTO audit_log (action, client, project, variables, timestamp, prev_hash, entry_hash) VALUES (?, ?, ?, ?, ?, ?, ?)`,
		action, client, project, vars, now, prevHash, entryHash,
	)
	if err != nil {
		return fmt.Errorf("log audit: %w", err)
	}
	return nil
}

// GetAuditLog returns the most recent audit entries.
func (s *Store) GetAuditLog(limit int) ([]AuditEntry, error) {
	if limit <= 0 {
		limit = 20
	}

	rows, err := s.db.Query(
		`SELECT id, action, client, project, variables, timestamp, prev_hash, entry_hash FROM audit_log ORDER BY id DESC LIMIT ?`,
		limit,
	)
	if err != nil {
		return nil, fmt.Errorf("query audit log: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var entries []AuditEntry
	for rows.Next() {
		var e AuditEntry
		if err := rows.Scan(&e.ID, &e.Action, &e.Client, &e.Project, &e.Variables, &e.Timestamp, &e.PrevHash, &e.EntryHash); err != nil {
			return nil, fmt.Errorf("scan audit entry: %w", err)
		}
		entries = append(entries, e)
	}
	return entries, rows.Err()
}

// VerifyAuditChain checks the HMAC chain for all audit entries.
func (s *Store) VerifyAuditChain() (bool, []int64, error) {
	rows, err := s.db.Query(
		`SELECT id, action, client, project, variables, timestamp, prev_hash, entry_hash FROM audit_log ORDER BY id ASC`,
	)
	if err != nil {
		return false, nil, fmt.Errorf("query audit log: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var badIDs []int64
	var prevHash string
	for rows.Next() {
		var e AuditEntry
		if err := rows.Scan(&e.ID, &e.Action, &e.Client, &e.Project, &e.Variables, &e.Timestamp, &e.PrevHash, &e.EntryHash); err != nil {
			return false, nil, fmt.Errorf("scan audit entry: %w", err)
		}

		if e.PrevHash != prevHash {
			badIDs = append(badIDs, e.ID)
		}
		expected := s.computeAuditHash(e.Action, e.Client, e.Project, e.Variables, e.Timestamp, e.PrevHash)
		if e.EntryHash == "" || expected != e.EntryHash {
			badIDs = append(badIDs, e.ID)
		}
		prevHash = e.EntryHash
	}
	if err := rows.Err(); err != nil {
		return false, nil, err
	}
	return len(badIDs) == 0, badIDs, nil
}

func (s *Store) lastAuditHash() (string, error) {
	var hash sql.NullString
	err := s.db.QueryRow(`SELECT entry_hash FROM audit_log ORDER BY id DESC LIMIT 1`).Scan(&hash)
	if err == sql.ErrNoRows {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("query audit hash: %w", err)
	}
	if !hash.Valid {
		return "", nil
	}
	return hash.String, nil
}

func (s *Store) computeAuditHash(action, client, project, variables string, ts time.Time, prevHash string) string {
	payload := strings.Join([]string{
		prevHash,
		ts.UTC().Format(time.RFC3339Nano),
		action,
		client,
		project,
		variables,
	}, "|")
	h := hmac.New(sha256.New, s.key)
	h.Write([]byte(payload))
	return hex.EncodeToString(h.Sum(nil))
}

func (s *Store) ensureAuditHashColumns() error {
	cols := map[string]struct{}{}
	rows, err := s.db.Query(`PRAGMA table_info(audit_log)`)
	if err != nil {
		return fmt.Errorf("audit_log schema: %w", err)
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var cid int
		var name string
		var ctype string
		var notnull int
		var dflt sql.NullString
		var pk int
		if err := rows.Scan(&cid, &name, &ctype, &notnull, &dflt, &pk); err != nil {
			return fmt.Errorf("audit_log schema scan: %w", err)
		}
		cols[name] = struct{}{}
	}
	if _, ok := cols["prev_hash"]; !ok {
		if _, err := s.db.Exec(`ALTER TABLE audit_log ADD COLUMN prev_hash TEXT`); err != nil {
			return fmt.Errorf("add audit_log.prev_hash: %w", err)
		}
	}
	if _, ok := cols["entry_hash"]; !ok {
		if _, err := s.db.Exec(`ALTER TABLE audit_log ADD COLUMN entry_hash TEXT`); err != nil {
			return fmt.Errorf("add audit_log.entry_hash: %w", err)
		}
	}
	return nil
}
