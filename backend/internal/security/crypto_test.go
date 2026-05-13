package security

import "testing"

func TestEncryptDecrypt(t *testing.T) {
	secret := "my-secret-key"
	plain := "sk-1234567890abcdef"

	encrypted, err := Encrypt(secret, plain)
	if err != nil {
		t.Fatalf("Encryption failed: %v", err)
	}

	if encrypted == plain {
		t.Errorf("Encryption failed to change the text")
	}

	decrypted, err := Decrypt(secret, encrypted)
	if err != nil {
		t.Fatalf("Decryption failed: %v", err)
	}

	if decrypted != plain {
		t.Errorf("Decrypted text does not match original. Got %s, want %s", decrypted, plain)
	}
}

func TestDecryptEmpty(t *testing.T) {
	res, err := Decrypt("secret", "")
	if err != nil || res != "" {
		t.Errorf("Expected empty string and no error for empty input")
	}
}

func TestDecryptInvalid(t *testing.T) {
	_, err := Decrypt("secret", "not-base64")
	if err == nil {
		t.Errorf("Expected error for invalid base64 input")
	}
}
