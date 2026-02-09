package vault

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"io"
	"os"

	"golang.org/x/crypto/hkdf"
	"golang.org/x/term"
)

const (
	keySize   = 32 // AES-256
	nonceSize = 12 // GCM standard nonce

	// KDFVersionV1 is the legacy SHA-256 key derivation.
	KDFVersionV1 = 1
	// KDFVersionV2 is HKDF-SHA256 with domain separation.
	KDFVersionV2 = 2
	// CurrentKDFVersion is the version used for new secrets.
	CurrentKDFVersion = KDFVersionV2
)

// DeriveKey derives a 32-byte AES key using legacy SHA-256 (v1).
// Kept for backward compatibility with existing vaults.
func DeriveKey(masterKey string) []byte {
	h := sha256.Sum256([]byte(masterKey))
	return h[:]
}

// DeriveKeyV2 derives a 32-byte AES key using HKDF-SHA256 with domain separation.
// This provides proper cryptographic key derivation with salt and info parameters.
func DeriveKeyV2(masterKey string) []byte {
	salt := []byte("vibekey-vault-v2")
	info := []byte("aes-256-gcm")
	reader := hkdf.New(sha256.New, []byte(masterKey), salt, info)
	key := make([]byte, keySize)
	if _, err := io.ReadFull(reader, key); err != nil {
		// This should never fail with valid inputs
		panic(fmt.Sprintf("hkdf read failed: %v", err))
	}
	return key
}

// Encrypt encrypts plaintext with AES-256-GCM, returning base64-encoded ciphertext.
func Encrypt(plaintext string, key []byte) (string, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", fmt.Errorf("create cipher: %w", err)
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", fmt.Errorf("create GCM: %w", err)
	}

	nonce := make([]byte, nonceSize)
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", fmt.Errorf("generate nonce: %w", err)
	}

	ciphertext := gcm.Seal(nonce, nonce, []byte(plaintext), nil)
	return base64.StdEncoding.EncodeToString(ciphertext), nil
}

// Decrypt decrypts base64-encoded ciphertext using AES-256-GCM.
func Decrypt(encoded string, key []byte) (string, error) {
	data, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return "", fmt.Errorf("decode base64: %w", err)
	}

	if len(data) < nonceSize {
		return "", fmt.Errorf("ciphertext too short")
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return "", fmt.Errorf("create cipher: %w", err)
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", fmt.Errorf("create GCM: %w", err)
	}

	nonce := data[:nonceSize]
	ciphertext := data[nonceSize:]

	plaintext, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return "", fmt.Errorf("decrypt: %w", err)
	}

	return string(plaintext), nil
}

// GenerateMasterKey generates a cryptographically random master key.
func GenerateMasterKey() (string, error) {
	b := make([]byte, keySize)
	if _, err := io.ReadFull(rand.Reader, b); err != nil {
		return "", fmt.Errorf("generate random bytes: %w", err)
	}
	return base64.StdEncoding.EncodeToString(b), nil
}

// ReadSecretFromTerminal reads a secret from terminal without echoing.
func ReadSecretFromTerminal(prompt string) (string, error) {
	fmt.Print(prompt)
	b, err := term.ReadPassword(int(os.Stdin.Fd()))
	fmt.Println() // newline after hidden input
	if err != nil {
		return "", fmt.Errorf("read secret: %w", err)
	}
	return string(b), nil
}
