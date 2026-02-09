package vault

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"time"

	_ "modernc.org/sqlite"
)

// Secret represents a stored secret with metadata.
type Secret struct {
	Name      string    `json:"name"`
	Value     string    `json:"-"` // never serialized
	Tags      string    `json:"tags,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	UsedAt    time.Time `json:"used_at,omitempty"`
}

// Store manages the encrypted SQLite vault.
type Store struct {
	db    *sql.DB
	key   []byte // derived AES key (current version: v2)
	keyV1 []byte // legacy v1 key for migration
}

// DefaultVaultDir returns the default vault directory (~/.vibevault/).
// For backward compatibility, if ~/.vibevault/ does not exist but ~/.vibekey/ does,
// the old directory is automatically renamed. If renaming fails, the old path is used.
func DefaultVaultDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("get home dir: %w", err)
	}

	newDir := filepath.Join(home, ".vibevault")
	oldDir := filepath.Join(home, ".vibekey")

	// If the new directory already exists, use it directly.
	if _, err := os.Stat(newDir); err == nil {
		return newDir, nil
	}

	// If the old directory exists, try to migrate.
	if info, err := os.Stat(oldDir); err == nil && info.IsDir() {
		if renameErr := os.Rename(oldDir, newDir); renameErr == nil {
			fmt.Fprintf(os.Stderr, "[vibevault] Migrated vault directory: %s -> %s\n", oldDir, newDir)
			return newDir, nil
		}
		// Rename failed (e.g. cross-device); fall back to old directory with a warning.
		fmt.Fprintf(os.Stderr, "[vibevault] Warning: could not migrate %s to %s; using old path\n", oldDir, newDir)
		return oldDir, nil
	}

	// Neither exists; return the new path (will be created on first use).
	return newDir, nil
}

// DefaultVaultPath returns the default vault database path.
func DefaultVaultPath() (string, error) {
	dir, err := DefaultVaultDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "vault.db"), nil
}

// VaultExists checks if the vault database exists.
func VaultExists() (bool, error) {
	path, err := DefaultVaultPath()
	if err != nil {
		return false, err
	}
	_, err = os.Stat(path)
	if os.IsNotExist(err) {
		return false, nil
	}
	return err == nil, err
}

// OpenStore opens (or creates) the vault at the default path.
func OpenStore() (*Store, error) {
	masterKey, err := GetMasterKey()
	if err != nil {
		return nil, err
	}

	vaultPath, err := DefaultVaultPath()
	if err != nil {
		return nil, err
	}

	return OpenStoreAt(vaultPath, masterKey)
}

// OpenStoreAt opens (or creates) the vault at the given path with the given master key.
func OpenStoreAt(dbPath string, masterKey string) (*Store, error) {
	dir := filepath.Dir(dbPath)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, fmt.Errorf("create vault dir: %w", err)
	}

	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}

	s := &Store{
		db:    db,
		key:   DeriveKeyV2(masterKey),
		keyV1: DeriveKey(masterKey),
	}

	if err := s.migrate(); err != nil {
		db.Close()
		return nil, err
	}

	// Auto-migrate v1 secrets to v2 KDF
	if err := s.migrateKDF(); err != nil {
		db.Close()
		return nil, fmt.Errorf("kdf migration: %w", err)
	}

	return s, nil
}

// Close releases the database connection.
func (s *Store) Close() error {
	return s.db.Close()
}

func (s *Store) migrate() error {
	migrations := []string{
		`CREATE TABLE IF NOT EXISTS secrets (
			name       TEXT PRIMARY KEY,
			value      TEXT NOT NULL,
			tags       TEXT DEFAULT '',
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			used_at    DATETIME
		)`,
		`CREATE TABLE IF NOT EXISTS profiles (
			name TEXT PRIMARY KEY,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS profile_entries (
			profile_name TEXT NOT NULL,
			secret_name  TEXT NOT NULL,
			env_var      TEXT NOT NULL,
			PRIMARY KEY (profile_name, secret_name),
			FOREIGN KEY (profile_name) REFERENCES profiles(name) ON DELETE CASCADE,
			FOREIGN KEY (secret_name) REFERENCES secrets(name) ON DELETE CASCADE
		)`,
		`CREATE TABLE IF NOT EXISTS audit_log (
			id         INTEGER PRIMARY KEY AUTOINCREMENT,
			action     TEXT NOT NULL,
			client     TEXT DEFAULT '',
			project    TEXT DEFAULT '',
			variables  TEXT DEFAULT '',
			timestamp  DATETIME DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS unlock_sessions (
			id         INTEGER PRIMARY KEY AUTOINCREMENT,
			expires_at DATETIME NOT NULL,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS mcp_clients (
			client_id    TEXT PRIMARY KEY,
			token_hash   TEXT NOT NULL,
			created_at   DATETIME DEFAULT CURRENT_TIMESTAMP,
			last_used_at DATETIME,
			revoked_at   DATETIME
		)`,
		`CREATE TABLE IF NOT EXISTS policy_rules (
			id           INTEGER PRIMARY KEY AUTOINCREMENT,
			client_id    TEXT NOT NULL,
			project_root TEXT NOT NULL,
			operation    TEXT NOT NULL,
			allowed      INTEGER NOT NULL DEFAULT 1,
			created_at   DATETIME DEFAULT CURRENT_TIMESTAMP,
			UNIQUE (client_id, project_root, operation)
		)`,
	}

	for _, m := range migrations {
		if _, err := s.db.Exec(m); err != nil {
			return fmt.Errorf("migration: %w", err)
		}
	}
	if err := s.ensureAuditHashColumns(); err != nil {
		return err
	}
	if err := s.ensureKDFVersionColumn(); err != nil {
		return err
	}
	return nil
}

// ensureKDFVersionColumn adds the kdf_version column to secrets if missing.
func (s *Store) ensureKDFVersionColumn() error {
	var count int
	err := s.db.QueryRow(`SELECT COUNT(*) FROM pragma_table_info('secrets') WHERE name='kdf_version'`).Scan(&count)
	if err != nil {
		return fmt.Errorf("check kdf_version column: %w", err)
	}
	if count == 0 {
		_, err := s.db.Exec(`ALTER TABLE secrets ADD COLUMN kdf_version INTEGER DEFAULT 1`)
		if err != nil {
			return fmt.Errorf("add kdf_version column: %w", err)
		}
	}
	return nil
}

// SetSecret stores or updates an encrypted secret.
func (s *Store) SetSecret(name, plaintext, tags string) error {
	encrypted, err := Encrypt(plaintext, s.key)
	if err != nil {
		return fmt.Errorf("encrypt secret: %w", err)
	}

	_, err = s.db.Exec(`
		INSERT INTO secrets (name, value, tags, kdf_version, updated_at)
		VALUES (?, ?, ?, ?, CURRENT_TIMESTAMP)
		ON CONFLICT(name) DO UPDATE SET
			value = excluded.value,
			tags = excluded.tags,
			kdf_version = excluded.kdf_version,
			updated_at = CURRENT_TIMESTAMP
	`, name, encrypted, tags, CurrentKDFVersion)
	if err != nil {
		return fmt.Errorf("store secret: %w", err)
	}
	return nil
}

// GetSecret retrieves and decrypts a secret by name.
func (s *Store) GetSecret(name string) (*Secret, error) {
	return s.GetSecretDecrypted(name)
}

// GetSecretMetadata retrieves secret metadata without decrypting the value.
func (s *Store) GetSecretMetadata(name string) (*Secret, error) {
	var sec Secret
	var usedAt sql.NullTime

	err := s.db.QueryRow(`SELECT name, tags, created_at, updated_at, used_at FROM secrets WHERE name = ?`, name).
		Scan(&sec.Name, &sec.Tags, &sec.CreatedAt, &sec.UpdatedAt, &usedAt)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("secret %q not found", name)
	}
	if err != nil {
		return nil, fmt.Errorf("query secret: %w", err)
	}
	if usedAt.Valid {
		sec.UsedAt = usedAt.Time
	}
	return &sec, nil
}

// GetSecretDecrypted retrieves and decrypts a secret by name.
func (s *Store) GetSecretDecrypted(name string) (*Secret, error) {
	if err := s.RequireUnlocked(); err != nil {
		return nil, err
	}
	var sec Secret
	var encrypted string
	var usedAt sql.NullTime

	err := s.db.QueryRow(`SELECT name, value, tags, created_at, updated_at, used_at FROM secrets WHERE name = ?`, name).
		Scan(&sec.Name, &encrypted, &sec.Tags, &sec.CreatedAt, &sec.UpdatedAt, &usedAt)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("secret %q not found", name)
	}
	if err != nil {
		return nil, fmt.Errorf("query secret: %w", err)
	}

	plaintext, err := Decrypt(encrypted, s.key)
	if err != nil {
		return nil, fmt.Errorf("decrypt secret %q: %w", name, err)
	}

	sec.Value = plaintext
	if usedAt.Valid {
		sec.UsedAt = usedAt.Time
	}

	s.db.Exec(`UPDATE secrets SET used_at = CURRENT_TIMESTAMP WHERE name = ?`, name)

	return &sec, nil
}

// GetSecretValue returns only the decrypted secret value.
func (s *Store) GetSecretValue(name string) (string, error) {
	sec, err := s.GetSecretDecrypted(name)
	if err != nil {
		return "", err
	}
	return sec.Value, nil
}

// ListSecrets returns metadata for all stored secrets.
func (s *Store) ListSecrets() ([]Secret, error) {
	rows, err := s.db.Query(`SELECT name, tags, created_at, updated_at, used_at FROM secrets ORDER BY name`)
	if err != nil {
		return nil, fmt.Errorf("list secrets: %w", err)
	}
	defer rows.Close()

	var secrets []Secret
	for rows.Next() {
		var sec Secret
		var usedAt sql.NullTime
		if err := rows.Scan(&sec.Name, &sec.Tags, &sec.CreatedAt, &sec.UpdatedAt, &usedAt); err != nil {
			return nil, fmt.Errorf("scan secret: %w", err)
		}
		if usedAt.Valid {
			sec.UsedAt = usedAt.Time
		}
		secrets = append(secrets, sec)
	}
	return secrets, rows.Err()
}

// RemoveSecret deletes a secret by name.
func (s *Store) RemoveSecret(name string) error {
	res, err := s.db.Exec(`DELETE FROM secrets WHERE name = ?`, name)
	if err != nil {
		return fmt.Errorf("delete secret: %w", err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return fmt.Errorf("secret %q not found", name)
	}
	return nil
}

// SecretExists reports whether a secret with the given name exists.
func (s *Store) SecretExists(name string) (bool, error) {
	var count int
	err := s.db.QueryRow(`SELECT COUNT(*) FROM secrets WHERE name = ?`, name).Scan(&count)
	return count > 0, err
}
