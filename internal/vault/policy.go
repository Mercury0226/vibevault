package vault

import (
	"database/sql"
	"fmt"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

// PolicyRule represents a per-client, per-project, per-operation rule.
type PolicyRule struct {
	ID          int64
	ClientID    string
	ProjectRoot string
	Operation   string
	Allowed     bool
	CreatedAt   time.Time
}

// NormalizeProjectRoot normalizes a project root for policy storage.
func NormalizeProjectRoot(projectRoot string) (string, error) {
	if strings.TrimSpace(projectRoot) == "" {
		return "", fmt.Errorf("project root is required")
	}
	abs, err := filepath.Abs(projectRoot)
	if err != nil {
		return "", fmt.Errorf("normalize project root: %w", err)
	}
	abs = filepath.Clean(abs)
	if runtime.GOOS == "windows" {
		abs = strings.ToLower(abs)
	}
	return abs, nil
}

// SetPolicyRule upserts a policy rule for a client/project/operation.
func (s *Store) SetPolicyRule(clientID, projectRoot, operation string, allowed bool) error {
	normalized, err := NormalizeProjectRoot(projectRoot)
	if err != nil {
		return err
	}
	allowedInt := 0
	if allowed {
		allowedInt = 1
	}
	_, err = s.db.Exec(`
		INSERT INTO policy_rules (client_id, project_root, operation, allowed, created_at)
		VALUES (?, ?, ?, ?, CURRENT_TIMESTAMP)
		ON CONFLICT(client_id, project_root, operation) DO UPDATE SET
			allowed = excluded.allowed
	`, clientID, normalized, operation, allowedInt)
	if err != nil {
		return fmt.Errorf("set policy rule: %w", err)
	}
	return nil
}

// IsPolicyAllowed checks whether the given client/project/operation is allowed.
func (s *Store) IsPolicyAllowed(clientID, projectRoot, operation string) (bool, error) {
	normalized, err := NormalizeProjectRoot(projectRoot)
	if err != nil {
		return false, err
	}
	var allowedInt int
	err = s.db.QueryRow(
		`SELECT allowed FROM policy_rules WHERE client_id = ? AND project_root = ? AND operation = ?`,
		clientID, normalized, operation,
	).Scan(&allowedInt)
	if err == sql.ErrNoRows {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("check policy rule: %w", err)
	}
	return allowedInt == 1, nil
}

// ListPolicyRules returns policy rules, optionally filtered by client or project.
func (s *Store) ListPolicyRules(clientID, projectRoot string) ([]PolicyRule, error) {
	var args []interface{}
	where := []string{}
	if strings.TrimSpace(clientID) != "" {
		where = append(where, "client_id = ?")
		args = append(args, clientID)
	}
	if strings.TrimSpace(projectRoot) != "" {
		normalized, err := NormalizeProjectRoot(projectRoot)
		if err != nil {
			return nil, err
		}
		where = append(where, "project_root = ?")
		args = append(args, normalized)
	}
	query := `SELECT id, client_id, project_root, operation, allowed, created_at FROM policy_rules`
	if len(where) > 0 {
		query = query + " WHERE " + strings.Join(where, " AND ")
	}
	query = query + " ORDER BY client_id, project_root, operation"

	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("list policy rules: %w", err)
	}
	defer rows.Close()

	var out []PolicyRule
	for rows.Next() {
		var r PolicyRule
		var allowedInt int
		if err := rows.Scan(&r.ID, &r.ClientID, &r.ProjectRoot, &r.Operation, &allowedInt, &r.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan policy rule: %w", err)
		}
		r.Allowed = allowedInt == 1
		out = append(out, r)
	}
	return out, rows.Err()
}
