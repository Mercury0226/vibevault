package vault

import (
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
}

// LogAudit records an action in the audit log.
func (s *Store) LogAudit(action, client, project string, variables []string) error {
	vars := strings.Join(variables, ",")
	_, err := s.db.Exec(
		`INSERT INTO audit_log (action, client, project, variables) VALUES (?, ?, ?, ?)`,
		action, client, project, vars,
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
		`SELECT id, action, client, project, variables, timestamp FROM audit_log ORDER BY id DESC LIMIT ?`,
		limit,
	)
	if err != nil {
		return nil, fmt.Errorf("query audit log: %w", err)
	}
	defer rows.Close()

	var entries []AuditEntry
	for rows.Next() {
		var e AuditEntry
		if err := rows.Scan(&e.ID, &e.Action, &e.Client, &e.Project, &e.Variables, &e.Timestamp); err != nil {
			return nil, fmt.Errorf("scan audit entry: %w", err)
		}
		entries = append(entries, e)
	}
	return entries, rows.Err()
}
