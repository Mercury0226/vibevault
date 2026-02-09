package vault

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func setupTestStore(t *testing.T) (*Store, func()) {
	t.Helper()
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "test-vault.db")

	store, err := OpenStoreAt(dbPath, "test-master-key")
	if err != nil {
		t.Fatalf("OpenStoreAt: %v", err)
	}

	cleanup := func() {
		store.Close()
		os.RemoveAll(dir)
	}

	return store, cleanup
}

func TestSecretCRUD(t *testing.T) {
	store, cleanup := setupTestStore(t)
	defer cleanup()

	if err := store.CreateUnlockSession(time.Hour); err != nil {
		t.Fatalf("CreateUnlockSession: %v", err)
	}

	// Set
	if err := store.SetSecret("openai.api_key", "sk-test123", "service:openai"); err != nil {
		t.Fatalf("SetSecret: %v", err)
	}

	// Get
	sec, err := store.GetSecret("openai.api_key")
	if err != nil {
		t.Fatalf("GetSecret: %v", err)
	}
	if sec.Value != "sk-test123" {
		t.Fatalf("got %q, want %q", sec.Value, "sk-test123")
	}
	if sec.Tags != "service:openai" {
		t.Fatalf("got tags %q, want %q", sec.Tags, "service:openai")
	}

	// Update
	if err := store.SetSecret("openai.api_key", "sk-updated", "service:openai"); err != nil {
		t.Fatalf("SetSecret (update): %v", err)
	}
	sec, err = store.GetSecret("openai.api_key")
	if err != nil {
		t.Fatalf("GetSecret after update: %v", err)
	}
	if sec.Value != "sk-updated" {
		t.Fatalf("got %q, want %q", sec.Value, "sk-updated")
	}

	// List
	secrets, err := store.ListSecrets()
	if err != nil {
		t.Fatalf("ListSecrets: %v", err)
	}
	if len(secrets) != 1 {
		t.Fatalf("expected 1 secret, got %d", len(secrets))
	}
	if secrets[0].Value != "" {
		t.Fatal("ListSecrets should not include values")
	}

	// Exists
	exists, err := store.SecretExists("openai.api_key")
	if err != nil {
		t.Fatalf("SecretExists: %v", err)
	}
	if !exists {
		t.Fatal("expected secret to exist")
	}

	// Remove
	if err := store.RemoveSecret("openai.api_key"); err != nil {
		t.Fatalf("RemoveSecret: %v", err)
	}
	exists, _ = store.SecretExists("openai.api_key")
	if exists {
		t.Fatal("expected secret to be removed")
	}

	// Get non-existent
	_, err = store.GetSecret("nope")
	if err == nil {
		t.Fatal("expected error for non-existent secret")
	}
}

func TestProfileCRUD(t *testing.T) {
	store, cleanup := setupTestStore(t)
	defer cleanup()

	// Setup secrets
	store.SetSecret("openai.api_key", "sk-test", "")
	store.SetSecret("supabase.url", "https://test.supabase.co", "")

	// Create profile
	if err := store.CreateProfile("fullstack"); err != nil {
		t.Fatalf("CreateProfile: %v", err)
	}

	// Add entries
	if err := store.AddProfileEntry("fullstack", "openai.api_key", "OPENAI_API_KEY"); err != nil {
		t.Fatalf("AddProfileEntry: %v", err)
	}
	if err := store.AddProfileEntry("fullstack", "supabase.url", "SUPABASE_URL"); err != nil {
		t.Fatalf("AddProfileEntry: %v", err)
	}

	// Get profile
	p, err := store.GetProfile("fullstack")
	if err != nil {
		t.Fatalf("GetProfile: %v", err)
	}
	if len(p.Entries) != 2 {
		t.Fatalf("expected 2 entries, got %d", len(p.Entries))
	}

	// List profiles
	profiles, err := store.ListProfiles()
	if err != nil {
		t.Fatalf("ListProfiles: %v", err)
	}
	if len(profiles) != 1 {
		t.Fatalf("expected 1 profile, got %d", len(profiles))
	}

	// Resolve env values
	if err := store.CreateUnlockSession(time.Hour); err != nil {
		t.Fatalf("CreateUnlockSession: %v", err)
	}
	envValues, err := store.ResolveEnvValues([]string{"fullstack"})
	if err != nil {
		t.Fatalf("ResolveEnvValues: %v", err)
	}
	if envValues["OPENAI_API_KEY"] != "sk-test" {
		t.Fatalf("got %q, want %q", envValues["OPENAI_API_KEY"], "sk-test")
	}
	if envValues["SUPABASE_URL"] != "https://test.supabase.co" {
		t.Fatalf("got %q, want %q", envValues["SUPABASE_URL"], "https://test.supabase.co")
	}

	// Remove entry
	if err := store.RemoveProfileEntry("fullstack", "openai.api_key"); err != nil {
		t.Fatalf("RemoveProfileEntry: %v", err)
	}
	p, _ = store.GetProfile("fullstack")
	if len(p.Entries) != 1 {
		t.Fatalf("expected 1 entry after removal, got %d", len(p.Entries))
	}

	// Delete profile
	if err := store.DeleteProfile("fullstack"); err != nil {
		t.Fatalf("DeleteProfile: %v", err)
	}
	_, err = store.GetProfile("fullstack")
	if err == nil {
		t.Fatal("expected error for deleted profile")
	}
}

func TestResolveProfilesEdgeCases(t *testing.T) {
	store, cleanup := setupTestStore(t)
	defer cleanup()

	if _, err := store.ResolveProfiles(nil); err == nil {
		t.Fatal("expected error for empty profile list")
	}

	if err := store.SetSecret("openai.api_key", "sk-test", ""); err != nil {
		t.Fatalf("SetSecret: %v", err)
	}
	if err := store.SetSecret("openai.api_key_alt", "sk-alt", ""); err != nil {
		t.Fatalf("SetSecret: %v", err)
	}

	if err := store.CreateProfile("p1"); err != nil {
		t.Fatalf("CreateProfile: %v", err)
	}
	if err := store.CreateProfile("p2"); err != nil {
		t.Fatalf("CreateProfile: %v", err)
	}
	if err := store.AddProfileEntry("p1", "openai.api_key", "OPENAI_API_KEY"); err != nil {
		t.Fatalf("AddProfileEntry: %v", err)
	}
	if err := store.AddProfileEntry("p2", "openai.api_key_alt", "OPENAI_API_KEY"); err != nil {
		t.Fatalf("AddProfileEntry: %v", err)
	}

	if _, err := store.ResolveProfiles([]string{"p1", "p1"}); err == nil {
		t.Fatal("expected error for duplicate profile names")
	}

	envMap, err := store.ResolveProfiles([]string{"p1", "p2"})
	if err != nil {
		t.Fatalf("ResolveProfiles: %v", err)
	}
	if envMap["OPENAI_API_KEY"] != "openai.api_key_alt" {
		t.Fatalf("expected last profile to win, got %q", envMap["OPENAI_API_KEY"])
	}
}

func TestAuditLog(t *testing.T) {
	store, cleanup := setupTestStore(t)
	defer cleanup()

	// Log entries
	store.LogAudit("materialize", "cli", "/home/user/project", []string{"OPENAI_API_KEY", "SUPABASE_URL"})
	store.LogAudit("inject", "mcp", "/home/user/other", []string{"STRIPE_KEY"})

	// Get log
	entries, err := store.GetAuditLog(10)
	if err != nil {
		t.Fatalf("GetAuditLog: %v", err)
	}
	if len(entries) != 2 {
		t.Fatalf("expected 2 entries, got %d", len(entries))
	}
	// Most recent first
	if entries[0].Action != "inject" {
		t.Fatalf("expected 'inject', got %q", entries[0].Action)
	}
}

func TestUnlockExpiryAndCleanup(t *testing.T) {
	store, cleanup := setupTestStore(t)
	defer cleanup()

	expiry, err := store.GetUnlockExpiry()
	if err != nil {
		t.Fatalf("GetUnlockExpiry: %v", err)
	}
	if expiry != nil {
		t.Fatal("expected nil expiry with no sessions")
	}

	if _, err := store.db.Exec(`INSERT INTO unlock_sessions (expires_at) VALUES (?)`, time.Now().UTC().Add(-time.Hour)); err != nil {
		t.Fatalf("insert expired session: %v", err)
	}
	unlocked, err := store.IsUnlocked()
	if err != nil {
		t.Fatalf("IsUnlocked: %v", err)
	}
	if unlocked {
		t.Fatal("expected locked with expired session")
	}
	var count int
	if err := store.db.QueryRow(`SELECT COUNT(*) FROM unlock_sessions`).Scan(&count); err != nil {
		t.Fatalf("count unlock sessions: %v", err)
	}
	if count != 0 {
		t.Fatalf("expected expired sessions cleaned up, found %d", count)
	}

	if err := store.CreateUnlockSession(time.Hour); err != nil {
		t.Fatalf("CreateUnlockSession: %v", err)
	}
	expiry, err = store.GetUnlockExpiry()
	if err != nil {
		t.Fatalf("GetUnlockExpiry: %v", err)
	}
	if expiry == nil {
		t.Fatal("expected non-nil expiry")
	}
}
func TestUnlockSession(t *testing.T) {
	store, cleanup := setupTestStore(t)
	defer cleanup()

	// Initially locked
	unlocked, err := store.IsUnlocked()
	if err != nil {
		t.Fatalf("IsUnlocked: %v", err)
	}
	if unlocked {
		t.Fatal("expected locked initially")
	}

	// Unlock for 1 hour
	if err := store.CreateUnlockSession(3600_000_000_000); err != nil { // 1 hour in nanoseconds
		t.Fatalf("CreateUnlockSession: %v", err)
	}

	unlocked, err = store.IsUnlocked()
	if err != nil {
		t.Fatalf("IsUnlocked: %v", err)
	}
	if !unlocked {
		t.Fatal("expected unlocked")
	}

	// Revoke
	if err := store.RevokeUnlock(); err != nil {
		t.Fatalf("RevokeUnlock: %v", err)
	}
	unlocked, _ = store.IsUnlocked()
	if unlocked {
		t.Fatal("expected locked after revoke")
	}
}
