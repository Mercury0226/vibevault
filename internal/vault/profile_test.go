package vault

import (
	"testing"
	"time"
)

func TestCreateProfileDuplicate(t *testing.T) {
	store, cleanup := setupTestStore(t)
	defer cleanup()

	if err := store.CreateProfile("myprofile"); err != nil {
		t.Fatalf("first CreateProfile: %v", err)
	}
	if err := store.CreateProfile("myprofile"); err == nil {
		t.Fatal("expected error creating duplicate profile")
	}
}

func TestAddProfileEntry_NonExistentProfile(t *testing.T) {
	store, cleanup := setupTestStore(t)
	defer cleanup()

	store.SetSecret("openai.api_key", "sk-test", "")
	if err := store.AddProfileEntry("nonexistent", "openai.api_key", "OPENAI_API_KEY"); err == nil {
		t.Fatal("expected error adding entry to non-existent profile")
	}
}

func TestAddProfileEntry_NonExistentSecret(t *testing.T) {
	store, cleanup := setupTestStore(t)
	defer cleanup()

	store.CreateProfile("myprofile")
	if err := store.AddProfileEntry("myprofile", "nonexistent.key", "KEY"); err == nil {
		t.Fatal("expected error adding non-existent secret to profile")
	}
}

func TestAddProfileEntry_UpsertEnvVar(t *testing.T) {
	store, cleanup := setupTestStore(t)
	defer cleanup()

	store.SetSecret("openai.api_key", "sk-test", "")
	store.CreateProfile("myprofile")

	if err := store.AddProfileEntry("myprofile", "openai.api_key", "OLD_VAR"); err != nil {
		t.Fatalf("AddProfileEntry: %v", err)
	}
	// Upsert with new env var name
	if err := store.AddProfileEntry("myprofile", "openai.api_key", "NEW_VAR"); err != nil {
		t.Fatalf("AddProfileEntry (upsert): %v", err)
	}

	p, err := store.GetProfile("myprofile")
	if err != nil {
		t.Fatalf("GetProfile: %v", err)
	}
	if len(p.Entries) != 1 {
		t.Fatalf("expected 1 entry after upsert, got %d", len(p.Entries))
	}
	if p.Entries[0].EnvVar != "NEW_VAR" {
		t.Fatalf("expected env var NEW_VAR, got %q", p.Entries[0].EnvVar)
	}
}

func TestRemoveProfileEntry_NonExistent(t *testing.T) {
	store, cleanup := setupTestStore(t)
	defer cleanup()

	store.CreateProfile("myprofile")
	if err := store.RemoveProfileEntry("myprofile", "nonexistent.key"); err == nil {
		t.Fatal("expected error removing non-existent entry")
	}
}

func TestGetProfile_NotFound(t *testing.T) {
	store, cleanup := setupTestStore(t)
	defer cleanup()

	_, err := store.GetProfile("nonexistent")
	if err == nil {
		t.Fatal("expected error for non-existent profile")
	}
}

func TestGetProfile_EmptyProfile(t *testing.T) {
	store, cleanup := setupTestStore(t)
	defer cleanup()

	store.CreateProfile("empty")
	p, err := store.GetProfile("empty")
	if err != nil {
		t.Fatalf("GetProfile: %v", err)
	}
	if len(p.Entries) != 0 {
		t.Fatalf("expected 0 entries, got %d", len(p.Entries))
	}
	if p.Name != "empty" {
		t.Fatalf("expected name %q, got %q", "empty", p.Name)
	}
}

func TestListProfiles_Empty(t *testing.T) {
	store, cleanup := setupTestStore(t)
	defer cleanup()

	profiles, err := store.ListProfiles()
	if err != nil {
		t.Fatalf("ListProfiles: %v", err)
	}
	if len(profiles) != 0 {
		t.Fatalf("expected 0 profiles, got %d", len(profiles))
	}
}

func TestListProfiles_Ordered(t *testing.T) {
	store, cleanup := setupTestStore(t)
	defer cleanup()

	store.CreateProfile("zeta")
	store.CreateProfile("alpha")
	store.CreateProfile("beta")

	profiles, err := store.ListProfiles()
	if err != nil {
		t.Fatalf("ListProfiles: %v", err)
	}
	if len(profiles) != 3 {
		t.Fatalf("expected 3 profiles, got %d", len(profiles))
	}
	if profiles[0].Name != "alpha" || profiles[1].Name != "beta" || profiles[2].Name != "zeta" {
		t.Fatalf("profiles not ordered: %v, %v, %v", profiles[0].Name, profiles[1].Name, profiles[2].Name)
	}
}

func TestDeleteProfile_NotFound(t *testing.T) {
	store, cleanup := setupTestStore(t)
	defer cleanup()

	if err := store.DeleteProfile("nonexistent"); err == nil {
		t.Fatal("expected error deleting non-existent profile")
	}
}

func TestDeleteProfile_CleansUpEntries(t *testing.T) {
	store, cleanup := setupTestStore(t)
	defer cleanup()

	store.SetSecret("openai.api_key", "sk-test", "")
	store.CreateProfile("myprofile")
	store.AddProfileEntry("myprofile", "openai.api_key", "KEY")

	if err := store.DeleteProfile("myprofile"); err != nil {
		t.Fatalf("DeleteProfile: %v", err)
	}

	// Verify entries are gone
	var count int
	store.db.QueryRow(`SELECT COUNT(*) FROM profile_entries WHERE profile_name = ?`, "myprofile").Scan(&count)
	if count != 0 {
		t.Fatalf("expected 0 entries after delete, got %d", count)
	}
}

func TestResolveProfiles_InvalidProfileName(t *testing.T) {
	store, cleanup := setupTestStore(t)
	defer cleanup()

	_, err := store.ResolveProfiles([]string{"invalid name!!"})
	if err == nil {
		t.Fatal("expected error for invalid profile name")
	}
}

func TestResolveProfiles_NonExistentProfile(t *testing.T) {
	store, cleanup := setupTestStore(t)
	defer cleanup()

	_, err := store.ResolveProfiles([]string{"nonexistent"})
	if err == nil {
		t.Fatal("expected error for non-existent profile")
	}
}

func TestResolveEnvValues_RequiresUnlock(t *testing.T) {
	store, cleanup := setupTestStore(t)
	defer cleanup()

	store.SetSecret("openai.api_key", "sk-test", "")
	store.CreateProfile("myprofile")
	store.AddProfileEntry("myprofile", "openai.api_key", "OPENAI_API_KEY")

	_, err := store.ResolveEnvValues([]string{"myprofile"})
	if err == nil {
		t.Fatal("expected error when vault is locked")
	}

	store.CreateUnlockSession(time.Hour)
	values, err := store.ResolveEnvValues([]string{"myprofile"})
	if err != nil {
		t.Fatalf("ResolveEnvValues: %v", err)
	}
	if values["OPENAI_API_KEY"] != "sk-test" {
		t.Fatalf("expected sk-test, got %q", values["OPENAI_API_KEY"])
	}
}
