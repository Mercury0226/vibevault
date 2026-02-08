package vault

import (
	"errors"
	"fmt"
	"time"
)

// ErrUnlockRequired indicates that a sensitive operation requires an active unlock session.
var ErrUnlockRequired = errors.New("vault is locked; run 'vibekey unlock --ttl 1h'")

// CreateUnlockSession creates a time-limited unlock session.
func (s *Store) CreateUnlockSession(ttl time.Duration) error {
	expiresAt := time.Now().Add(ttl)
	_, err := s.db.Exec(`INSERT INTO unlock_sessions (expires_at) VALUES (?)`, expiresAt)
	if err != nil {
		return fmt.Errorf("create unlock session: %w", err)
	}
	// Clean up expired sessions
	s.db.Exec(`DELETE FROM unlock_sessions WHERE expires_at < CURRENT_TIMESTAMP`)
	return nil
}

// IsUnlocked returns true if there is an active (non-expired) unlock session.
func (s *Store) IsUnlocked() (bool, error) {
	// Clean up expired
	s.db.Exec(`DELETE FROM unlock_sessions WHERE expires_at < CURRENT_TIMESTAMP`)

	var count int
	err := s.db.QueryRow(`SELECT COUNT(*) FROM unlock_sessions WHERE expires_at > CURRENT_TIMESTAMP`).Scan(&count)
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
	var expiry time.Time
	err := s.db.QueryRow(`SELECT MAX(expires_at) FROM unlock_sessions WHERE expires_at > CURRENT_TIMESTAMP`).Scan(&expiry)
	if err != nil {
		return nil, nil // no active session
	}
	if expiry.IsZero() {
		return nil, nil
	}
	return &expiry, nil
}
