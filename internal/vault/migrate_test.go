package vault

import (
	"os"
	"path/filepath"
	"testing"
)

func TestMigrateKDF_V1ToV2(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "vault.db")
	masterKey := "test-master-key-for-migration"

	// Step 1: Create a store with v1 keys (simulate old behavior)
	// We manually open and insert a v1-encrypted secret.
	v1Key := DeriveKey(masterKey)

	encrypted, err := Encrypt("super-secret-value", v1Key)
	if err != nil {
		t.Fatalf("encrypt with v1 key: %v", err)
	}

	// Create DB manually with v1 secret
	store, err := OpenStoreAt(dbPath, masterKey)
	if err != nil {
		t.Fatalf("open store: %v", err)
	}

	// Insert a v1 secret directly (bypass SetSecret which uses v2)
	_, err = store.db.Exec(`INSERT INTO secrets (name, value, tags, kdf_version) VALUES (?, ?, '', ?)`,
		"test.secret", encrypted, KDFVersionV1)
	if err != nil {
		t.Fatalf("insert v1 secret: %v", err)
	}
	store.Close()

	// Step 2: Re-open the store - migration should happen automatically
	store2, err := OpenStoreAt(dbPath, masterKey)
	if err != nil {
		t.Fatalf("re-open store: %v", err)
	}
	defer store2.Close()

	// Step 3: Verify the secret was migrated to v2
	var kdfVersion int
	err = store2.db.QueryRow(`SELECT kdf_version FROM secrets WHERE name = ?`, "test.secret").Scan(&kdfVersion)
	if err != nil {
		t.Fatalf("query kdf_version: %v", err)
	}
	if kdfVersion != KDFVersionV2 {
		t.Errorf("expected kdf_version=%d, got %d", KDFVersionV2, kdfVersion)
	}

	// Step 4: Verify the secret can still be decrypted with the new key
	store2.CreateUnlockSession(60 * 1e9) // unlock for test
	sec, err := store2.GetSecretDecrypted("test.secret")
	if err != nil {
		t.Fatalf("decrypt migrated secret: %v", err)
	}
	if sec.Value != "super-secret-value" {
		t.Errorf("expected value 'super-secret-value', got %q", sec.Value)
	}
}

func TestMigrateKDF_NoV1Secrets(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "vault.db")
	masterKey := "test-master-key"

	store, err := OpenStoreAt(dbPath, masterKey)
	if err != nil {
		t.Fatalf("open store: %v", err)
	}

	// Add a v2 secret normally
	if err := store.SetSecret("test.key", "value", ""); err != nil {
		t.Fatalf("set secret: %v", err)
	}
	store.Close()

	// Re-open - migration should be a no-op
	store2, err := OpenStoreAt(dbPath, masterKey)
	if err != nil {
		t.Fatalf("re-open store: %v", err)
	}
	defer store2.Close()

	var kdfVersion int
	err = store2.db.QueryRow(`SELECT kdf_version FROM secrets WHERE name = ?`, "test.key").Scan(&kdfVersion)
	if err != nil {
		t.Fatalf("query kdf_version: %v", err)
	}
	if kdfVersion != KDFVersionV2 {
		t.Errorf("expected kdf_version=%d, got %d", KDFVersionV2, kdfVersion)
	}
}

func TestDeriveKeyV2_DifferentFromV1(t *testing.T) {
	masterKey := "test-master-key"
	v1 := DeriveKey(masterKey)
	v2 := DeriveKeyV2(masterKey)

	if string(v1) == string(v2) {
		t.Error("DeriveKeyV2 should produce different key than DeriveKey")
	}
}

func TestDeriveKeyV2_Deterministic(t *testing.T) {
	masterKey := "test-master-key"
	k1 := DeriveKeyV2(masterKey)
	k2 := DeriveKeyV2(masterKey)

	if string(k1) != string(k2) {
		t.Error("DeriveKeyV2 should be deterministic")
	}
}

func TestDeriveKeyV2_Length(t *testing.T) {
	key := DeriveKeyV2("test")
	if len(key) != keySize {
		t.Errorf("expected key length %d, got %d", keySize, len(key))
	}
}

// Ensure unused import error doesn't happen
var _ = os.TempDir
