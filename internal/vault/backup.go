package vault

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"golang.org/x/crypto/pbkdf2"
)

const (
	backupEnvelopeVersion = 1

	backupPBKDF2Iterations = 100000
	backupSaltLen          = 16
	backupNonceLen         = 12
)

type backupEnvelope struct {
	Version    int    `json:"v"`
	Salt       []byte `json:"s"`
	Nonce      []byte `json:"n"`
	Ciphertext []byte `json:"c"`
}

// BackupPayload is the decrypted content inside a .vkb backup.
// It contains the master key and vault database bytes.
type BackupPayload struct {
	Version   int    `json:"version"`
	CreatedAt string `json:"created_at"`
	MasterKey string `json:"master_key"`
	VaultDB   []byte `json:"vault_db"`
}

// EncryptBackup encrypts a backup payload with a password, returning the .vkb bytes.
func EncryptBackup(payload BackupPayload, password string) ([]byte, error) {
	if len(password) < 8 {
		return nil, fmt.Errorf("password must be at least 8 characters")
	}
	salt := make([]byte, backupSaltLen)
	if _, err := io.ReadFull(rand.Reader, salt); err != nil {
		return nil, fmt.Errorf("generate salt: %w", err)
	}
	key := pbkdf2.Key([]byte(password), salt, backupPBKDF2Iterations, 32, sha256.New)

	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("create cipher: %w", err)
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("create gcm: %w", err)
	}
	nonce := make([]byte, backupNonceLen)
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, fmt.Errorf("generate nonce: %w", err)
	}

	payload.Version = backupEnvelopeVersion
	plaintext, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("marshal backup payload: %w", err)
	}

	ct := gcm.Seal(nil, nonce, plaintext, nil)
	return json.Marshal(backupEnvelope{
		Version:    backupEnvelopeVersion,
		Salt:       salt,
		Nonce:      nonce,
		Ciphertext: ct,
	})
}

// DecryptBackup decrypts a .vkb backup file using the provided password.
func DecryptBackup(data []byte, password string) (*BackupPayload, error) {
	var env backupEnvelope
	if err := json.Unmarshal(data, &env); err != nil {
		return nil, fmt.Errorf("parse backup envelope: %w", err)
	}
	if env.Version != backupEnvelopeVersion {
		return nil, fmt.Errorf("unsupported backup envelope version %d", env.Version)
	}
	if len(env.Salt) == 0 || len(env.Nonce) == 0 || len(env.Ciphertext) == 0 {
		return nil, fmt.Errorf("invalid backup envelope")
	}

	key := pbkdf2.Key([]byte(password), env.Salt, backupPBKDF2Iterations, 32, sha256.New)
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("create cipher: %w", err)
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("create gcm: %w", err)
	}

	pt, err := gcm.Open(nil, env.Nonce, env.Ciphertext, nil)
	if err != nil {
		return nil, fmt.Errorf("decrypt backup: %w", err)
	}

	var payload BackupPayload
	if err := json.Unmarshal(pt, &payload); err != nil {
		return nil, fmt.Errorf("parse backup payload: %w", err)
	}
	if strings.TrimSpace(payload.MasterKey) == "" {
		return nil, fmt.Errorf("backup does not contain a master key")
	}
	return &payload, nil
}
