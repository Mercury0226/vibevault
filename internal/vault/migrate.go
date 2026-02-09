package vault

import (
	"fmt"
)

// migrateKDF re-encrypts any secrets still using v1 (SHA-256) key derivation
// with the v2 (HKDF-SHA256) key. This runs automatically on store open.
func (s *Store) migrateKDF() error {
	// Count v1 secrets
	var count int
	err := s.db.QueryRow(`SELECT COUNT(*) FROM secrets WHERE kdf_version = ? OR kdf_version IS NULL`, KDFVersionV1).Scan(&count)
	if err != nil {
		return fmt.Errorf("count v1 secrets: %w", err)
	}
	if count == 0 {
		return nil
	}

	// Fetch all v1 secrets
	rows, err := s.db.Query(`SELECT name, value FROM secrets WHERE kdf_version = ? OR kdf_version IS NULL`, KDFVersionV1)
	if err != nil {
		return fmt.Errorf("query v1 secrets: %w", err)
	}
	defer rows.Close()

	type entry struct {
		name      string
		encrypted string
	}
	var entries []entry
	for rows.Next() {
		var e entry
		if err := rows.Scan(&e.name, &e.encrypted); err != nil {
			return fmt.Errorf("scan secret: %w", err)
		}
		entries = append(entries, e)
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("iterate secrets: %w", err)
	}

	// Re-encrypt each secret with v2 key
	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}
	defer tx.Rollback()

	migrated := 0
	for _, e := range entries {
		// Decrypt with v1 key
		plaintext, err := Decrypt(e.encrypted, s.keyV1)
		if err != nil {
			// If decryption fails, the secret may already be v2 or corrupt; skip
			continue
		}

		// Re-encrypt with v2 key
		newEncrypted, err := Encrypt(plaintext, s.key)
		if err != nil {
			return fmt.Errorf("re-encrypt %s: %w", e.name, err)
		}

		// Update in DB
		_, err = tx.Exec(`UPDATE secrets SET value = ?, kdf_version = ? WHERE name = ?`,
			newEncrypted, KDFVersionV2, e.name)
		if err != nil {
			return fmt.Errorf("update %s: %w", e.name, err)
		}
		migrated++
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit migration: %w", err)
	}

	if migrated > 0 {
		_ = s.LogAudit("kdf_migrate", "system", "", nil)
	}

	return nil
}
