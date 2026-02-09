package cli

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/Mercury0226/vibevault/internal/project"
	"github.com/Mercury0226/vibevault/internal/vault"
)

func TestCIOpenTempStoreFromBackup_ResolveProjectEnv(t *testing.T) {
	projectDir := t.TempDir()
	dbPath := filepath.Join(projectDir, "vault.db")
	masterKey := "test-master-key"

	// Create a vault DB with one secret + profile mapping.
	store, err := vault.OpenStoreAt(dbPath, masterKey)
	if err != nil {
		t.Fatalf("OpenStoreAt: %v", err)
	}
	if err := store.SetSecret("openai.api_key", "SUPER_SECRET_VALUE_123", ""); err != nil {
		store.Close()
		t.Fatalf("SetSecret: %v", err)
	}
	if err := store.CreateProfile("fullstack"); err != nil {
		store.Close()
		t.Fatalf("CreateProfile: %v", err)
	}
	if err := store.AddProfileEntry("fullstack", "openai.api_key", "OPENAI_API_KEY"); err != nil {
		store.Close()
		t.Fatalf("AddProfileEntry: %v", err)
	}
	if err := store.Close(); err != nil {
		t.Fatalf("Close store: %v", err)
	}

	// Write vibevault.toml in projectDir.
	cfg := &project.Config{VibeKey: project.VibeKeySection{Profiles: []string{"fullstack"}}}
	if _, err := project.WriteConfig(projectDir, cfg); err != nil {
		t.Fatalf("WriteConfig: %v", err)
	}

	// Create encrypted backup file (.vkb).
	dbBytes, err := os.ReadFile(dbPath)
	if err != nil {
		t.Fatalf("ReadFile vault db: %v", err)
	}
	backupPayload := vault.BackupPayload{
		CreatedAt: time.Now().UTC().Format(time.RFC3339),
		MasterKey: masterKey,
		VaultDB:   dbBytes,
	}
	backupBytes, err := vault.EncryptBackup(backupPayload, "password123")
	if err != nil {
		t.Fatalf("EncryptBackup: %v", err)
	}
	backupPath := filepath.Join(projectDir, "backup.vkb")
	if err := os.WriteFile(backupPath, backupBytes, 0600); err != nil {
		t.Fatalf("WriteFile backup: %v", err)
	}

	// Open store from backup and resolve env.
	tempStore, cleanup, err := openTempStoreFromBackup(backupPath, "password123")
	if err != nil {
		t.Fatalf("openTempStoreFromBackup: %v", err)
	}
	defer cleanup()

	loadedCfg, err := loadCiProjectConfig(projectDir, nil)
	if err != nil {
		t.Fatalf("loadCiProjectConfig: %v", err)
	}
	env, _, err := resolveCiEnv(tempStore, loadedCfg)
	if err != nil {
		t.Fatalf("resolveCiEnv: %v", err)
	}
	if got := env["OPENAI_API_KEY"]; got != "SUPER_SECRET_VALUE_123" {
		t.Fatalf("unexpected OPENAI_API_KEY value: %q", got)
	}
}
