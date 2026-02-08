package vault

import (
	"testing"
)

func TestEncryptDecrypt(t *testing.T) {
	key := DeriveKey("test-master-key")

	tests := []struct {
		name      string
		plaintext string
	}{
		{"simple key", "sk-1234567890abcdef"},
		{"url", "https://myproject.supabase.co"},
		{"jwt", "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiIxMjM0NTY3ODkwIn0.dozjgNryP4J3jVmNHl0w5N_XgL0n3I9PlFUP0THsR8U"},
		{"empty-ish", "a"},
		{"with special chars", "sk_live_abc+def/ghi=123!@#$%"},
		{"unicode", "密钥值-テスト-🔑"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			encrypted, err := Encrypt(tt.plaintext, key)
			if err != nil {
				t.Fatalf("Encrypt: %v", err)
			}

			if encrypted == tt.plaintext {
				t.Fatal("encrypted should differ from plaintext")
			}

			decrypted, err := Decrypt(encrypted, key)
			if err != nil {
				t.Fatalf("Decrypt: %v", err)
			}

			if decrypted != tt.plaintext {
				t.Fatalf("got %q, want %q", decrypted, tt.plaintext)
			}
		})
	}
}

func TestDecryptWrongKey(t *testing.T) {
	key1 := DeriveKey("key-one")
	key2 := DeriveKey("key-two")

	encrypted, err := Encrypt("secret-value", key1)
	if err != nil {
		t.Fatalf("Encrypt: %v", err)
	}

	_, err = Decrypt(encrypted, key2)
	if err == nil {
		t.Fatal("expected decryption error with wrong key")
	}
}

func TestGenerateMasterKey(t *testing.T) {
	k1, err := GenerateMasterKey()
	if err != nil {
		t.Fatalf("GenerateMasterKey: %v", err)
	}

	k2, err := GenerateMasterKey()
	if err != nil {
		t.Fatalf("GenerateMasterKey: %v", err)
	}

	if k1 == k2 {
		t.Fatal("two generated keys should differ")
	}

	if len(k1) < 20 {
		t.Fatalf("key too short: %d", len(k1))
	}
}

func TestDeriveKey(t *testing.T) {
	key := DeriveKey("test")
	if len(key) != 32 {
		t.Fatalf("expected 32 bytes, got %d", len(key))
	}

	// Same input should produce same output
	key2 := DeriveKey("test")
	for i := range key {
		if key[i] != key2[i] {
			t.Fatal("same input should produce same key")
		}
	}

	// Different input should produce different output
	key3 := DeriveKey("other")
	same := true
	for i := range key {
		if key[i] != key3[i] {
			same = false
			break
		}
	}
	if same {
		t.Fatal("different inputs should produce different keys")
	}
}
