package vault

import (
	"errors"
	"testing"
	"time"
)

func TestCreateUnlockSession_ValidTTL(t *testing.T) {
	store, cleanup := setupTestStore(t)
	defer cleanup()

	if err := store.CreateUnlockSession(time.Hour); err != nil {
		t.Fatalf("CreateUnlockSession: %v", err)
	}

	unlocked, err := store.IsUnlocked()
	if err != nil {
		t.Fatalf("IsUnlocked: %v", err)
	}
	if !unlocked {
		t.Fatal("expected unlocked after creating session")
	}
}

func TestCreateUnlockSession_InvalidTTL(t *testing.T) {
	store, cleanup := setupTestStore(t)
	defer cleanup()

	tests := []struct {
		name string
		ttl  time.Duration
	}{
		{"negative", -time.Hour},
		{"zero", 0},
		{"too short", 30 * time.Second},
		{"too long", 48 * time.Hour},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := store.CreateUnlockSession(tt.ttl); err == nil {
				t.Fatal("expected error for invalid TTL")
			}
		})
	}
}

func TestIsUnlocked_InitiallyLocked(t *testing.T) {
	store, cleanup := setupTestStore(t)
	defer cleanup()

	unlocked, err := store.IsUnlocked()
	if err != nil {
		t.Fatalf("IsUnlocked: %v", err)
	}
	if unlocked {
		t.Fatal("expected locked initially")
	}
}

func TestIsUnlocked_CleansExpiredSessions(t *testing.T) {
	store, cleanup := setupTestStore(t)
	defer cleanup()

	// Insert an already-expired session directly
	expired := time.Now().UTC().Add(-time.Hour)
	if _, err := store.db.Exec(`INSERT INTO unlock_sessions (expires_at) VALUES (?)`, expired); err != nil {
		t.Fatalf("insert expired session: %v", err)
	}

	unlocked, err := store.IsUnlocked()
	if err != nil {
		t.Fatalf("IsUnlocked: %v", err)
	}
	if unlocked {
		t.Fatal("expected locked with only expired sessions")
	}

	// Verify cleanup happened
	var count int
	store.db.QueryRow(`SELECT COUNT(*) FROM unlock_sessions`).Scan(&count)
	if count != 0 {
		t.Fatalf("expected expired sessions cleaned up, got %d", count)
	}
}

func TestRequireUnlocked_ReturnsError(t *testing.T) {
	store, cleanup := setupTestStore(t)
	defer cleanup()

	err := store.RequireUnlocked()
	if err == nil {
		t.Fatal("expected error when locked")
	}
	if !errors.Is(err, ErrUnlockRequired) {
		t.Fatalf("expected ErrUnlockRequired, got %v", err)
	}
}

func TestRequireUnlocked_SucceedsWhenUnlocked(t *testing.T) {
	store, cleanup := setupTestStore(t)
	defer cleanup()

	store.CreateUnlockSession(time.Hour)
	if err := store.RequireUnlocked(); err != nil {
		t.Fatalf("RequireUnlocked: %v", err)
	}
}

func TestRevokeUnlock(t *testing.T) {
	store, cleanup := setupTestStore(t)
	defer cleanup()

	// Create multiple sessions
	store.CreateUnlockSession(time.Hour)
	store.CreateUnlockSession(2 * time.Hour)

	unlocked, _ := store.IsUnlocked()
	if !unlocked {
		t.Fatal("expected unlocked after creating sessions")
	}

	if err := store.RevokeUnlock(); err != nil {
		t.Fatalf("RevokeUnlock: %v", err)
	}

	unlocked, _ = store.IsUnlocked()
	if unlocked {
		t.Fatal("expected locked after revoke")
	}

	// Verify all sessions removed
	var count int
	store.db.QueryRow(`SELECT COUNT(*) FROM unlock_sessions`).Scan(&count)
	if count != 0 {
		t.Fatalf("expected 0 sessions after revoke, got %d", count)
	}
}

func TestGetUnlockExpiry_NoSession(t *testing.T) {
	store, cleanup := setupTestStore(t)
	defer cleanup()

	expiry, err := store.GetUnlockExpiry()
	if err != nil {
		t.Fatalf("GetUnlockExpiry: %v", err)
	}
	if expiry != nil {
		t.Fatal("expected nil expiry when no sessions exist")
	}
}

func TestGetUnlockExpiry_WithSession(t *testing.T) {
	store, cleanup := setupTestStore(t)
	defer cleanup()

	before := time.Now().UTC()
	store.CreateUnlockSession(time.Hour)

	expiry, err := store.GetUnlockExpiry()
	if err != nil {
		t.Fatalf("GetUnlockExpiry: %v", err)
	}
	if expiry == nil {
		t.Fatal("expected non-nil expiry")
	}
	if expiry.Before(before) {
		t.Fatal("expiry should be in the future")
	}
}

func TestGetUnlockExpiry_ReturnsLatest(t *testing.T) {
	store, cleanup := setupTestStore(t)
	defer cleanup()

	store.CreateUnlockSession(time.Hour)
	store.CreateUnlockSession(2 * time.Hour)

	expiry, err := store.GetUnlockExpiry()
	if err != nil {
		t.Fatalf("GetUnlockExpiry: %v", err)
	}
	if expiry == nil {
		t.Fatal("expected non-nil expiry")
	}

	// Should return the latest (2h) not the earliest (1h)
	oneHourFromNow := time.Now().UTC().Add(time.Hour + 30*time.Minute)
	if expiry.Before(oneHourFromNow) {
		t.Fatal("expected expiry to be from the 2h session")
	}
}
