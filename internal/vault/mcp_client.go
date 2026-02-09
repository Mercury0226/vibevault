package vault

import (
	"crypto/sha256"
	"crypto/subtle"
	"database/sql"
	"encoding/hex"
	"fmt"
)

// HashToken returns the hex-encoded SHA-256 hash of a token.
func HashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

// UpsertMcpClient stores or updates an MCP client token hash.
func (s *Store) UpsertMcpClient(clientID, tokenHash string) error {
	_, err := s.db.Exec(`
		INSERT INTO mcp_clients (client_id, token_hash, created_at, last_used_at, revoked_at)
		VALUES (?, ?, CURRENT_TIMESTAMP, NULL, NULL)
		ON CONFLICT(client_id) DO UPDATE SET
			token_hash = excluded.token_hash,
			revoked_at = NULL
	`, clientID, tokenHash)
	if err != nil {
		return fmt.Errorf("upsert mcp client: %w", err)
	}
	return nil
}

// ValidateMcpClientToken verifies a client token against the stored hash.
func (s *Store) ValidateMcpClientToken(clientID, token string) (bool, error) {
	var storedHash string
	var revokedAt *string

	err := s.db.QueryRow(
		`SELECT token_hash, revoked_at FROM mcp_clients WHERE client_id = ?`,
		clientID,
	).Scan(&storedHash, &revokedAt)
	if err == sql.ErrNoRows {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("query mcp client: %w", err)
	}
	if revokedAt != nil && *revokedAt != "" {
		return false, nil
	}

	tokenHash := HashToken(token)
	if subtle.ConstantTimeCompare([]byte(storedHash), []byte(tokenHash)) != 1 {
		return false, nil
	}

	if _, err := s.db.Exec(`UPDATE mcp_clients SET last_used_at = CURRENT_TIMESTAMP WHERE client_id = ?`, clientID); err != nil {
		return false, fmt.Errorf("update mcp client last_used_at: %w", err)
	}
	return true, nil
}
