package crypto

import "testing"

func TestEncryptDecrypt_RoundTrip(t *testing.T) {
	secret := "any-secret-key"
	plain := "p@ssw0rd!with中文"
	ct, err := Encrypt(plain, secret)
	if err != nil {
		t.Fatalf("Encrypt: %v", err)
	}
	if ct == plain {
		t.Fatal("ciphertext equals plaintext")
	}
	got, err := Decrypt(ct, secret)
	if err != nil {
		t.Fatalf("Decrypt: %v", err)
	}
	if got != plain {
		t.Errorf("Decrypt = %q, want %q", got, plain)
	}
}

func TestDecrypt_WrongSecretFails(t *testing.T) {
	ct, _ := Encrypt("x", "secret-a")
	if _, err := Decrypt(ct, "secret-b"); err == nil {
		t.Fatal("expected error with wrong secret")
	}
}

func TestEncrypt_NonceUniqueness(t *testing.T) {
	a, _ := Encrypt("x", "s")
	b, _ := Encrypt("x", "s")
	if a == b {
		t.Fatal("two encryptions produced identical ciphertext (nonce not unique?)")
	}
}