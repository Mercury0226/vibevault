package vault

import "testing"

func BenchmarkEncrypt(b *testing.B) {
	key := DeriveKey("bench-master-key")
	plaintext := "sk-test-1234567890abcdef"
	for i := 0; i < b.N; i++ {
		if _, err := Encrypt(plaintext, key); err != nil {
			b.Fatalf("Encrypt: %v", err)
		}
	}
}

func BenchmarkDecrypt(b *testing.B) {
	key := DeriveKey("bench-master-key")
	plaintext := "sk-test-1234567890abcdef"
	encrypted, err := Encrypt(plaintext, key)
	if err != nil {
		b.Fatalf("Encrypt: %v", err)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := Decrypt(encrypted, key); err != nil {
			b.Fatalf("Decrypt: %v", err)
		}
	}
}
