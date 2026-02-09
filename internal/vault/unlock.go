package vault

import (
	"database/sql"
	"errors"
	"fmt"
	"time"
)

// ErrUnlockRequired indicates that a sensitive operation requires an active unlock session.
var ErrUnlockRequired = errors.New("vault is locked; run 'vibevault unlock --ttl 1h'")

// CreateUnlockSession creates a time-limited unlock session.
func (s *Store) CreateUnlockSession(ttl time.Duration) error {
	if err := ValidateTTL(ttl); err != nil {
		return err
	}
	now := time.Now().UTC()
	expiresAt := now.Add(ttl)
	_, err := s.db.Exec(`INSERT INTO unlock_sessions (expires_at) VALUES (?)`, expiresAt)
	if err != nil {
		return fmt.Errorf("create unlock session: %w", err)
	}
	// Clean up expired sessions
	if _, err := s.db.Exec(`DELETE FROM unlock_sessions WHERE expires_at < ?`, now); err != nil {
		return fmt.Errorf("cleanup expired unlock sessions: %w", err)
	}
	return nil
}

// IsUnlocked returns true if there is an active (non-expired) unlock session.
func (s *Store) IsUnlocked() (bool, error) {
	now := time.Now().UTC()
	// Clean up expired
	if _, err := s.db.Exec(`DELETE FROM unlock_sessions WHERE expires_at < ?`, now); err != nil {
		return false, fmt.Errorf("cleanup expired unlock sessions: %w", err)
	}

	var count int
	err := s.db.QueryRow(`SELECT COUNT(*) FROM unlock_sessions WHERE expires_at > ?`, now).Scan(&count)
	if err != nil {
		return false, fmt.Errorf("check unlock: %w", err)
	}
	return count > 0, nil
}

// RequireUnlocked returns ErrUnlockRequired if there is no active unlock session.
func (s *Store) RequireUnlocked() error {
	unlocked, err := s.IsUnlocked()
	if err != nil {
		return err
	}
	if !unlocked {
		return ErrUnlockRequired
	}
	return nil
}

// RevokeUnlock deletes all unlock sessions.
func (s *Store) RevokeUnlock() error {
	_, err := s.db.Exec(`DELETE FROM unlock_sessions`)
	if err != nil {
		return fmt.Errorf("revoke unlock: %w", err)
	}
	return nil
}

// GetUnlockExpiry returns the latest unlock session expiry time, if any.
func (s *Store) GetUnlockExpiry() (*time.Time, error) {
	var raw sql.NullString
	err := s.db.QueryRow(`SELECT MAX(expires_at) FROM unlock_sessions WHERE expires_at > ?`, time.Now().UTC()).Scan(&raw)
	if err != nil {
		return nil, fmt.Errorf("get unlock expiry: %w", err)
	}
	if !raw.Valid || raw.String == "" {
		return nil, nil
	}
	// SQLite stores timestamps as strings; try common layouts
	for _, layout := range []string{
		time.RFC3339Nano,
		time.RFC3339,
		"2006-01-02T15:04:05Z",
		"2006-01-02 15:04:05.999999999 +0000 UTC",
		"2006-01-02 15:04:05.999999999-07:00",
		"2006-01-02 15:04:05.999999999Z07:00",
		"2006-01-02 15:04:05",
	} {
		if t, err := time.Parse(layout, raw.String); err == nil {
			return &t, nil
		}
	}
	return nil, fmt.Errorf("get unlock expiry: cannot parse time %q", raw.String)
}
