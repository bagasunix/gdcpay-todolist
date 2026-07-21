package helpers

import "testing"

func TestHashPassword_Success(t *testing.T) {
	hash, err := HashPassword("secret123")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if hash == "" {
		t.Error("hash should not be empty")
	}
	if hash == "secret123" {
		t.Error("hash should not equal plaintext")
	}
}

func TestHashPassword_DifferentInputs(t *testing.T) {
	h1, _ := HashPassword("pass1")
	h2, _ := HashPassword("pass2")
	if h1 == h2 {
		t.Error("different passwords should produce different hashes")
	}
}

func TestComparePassword_Match(t *testing.T) {
	hash, _ := HashPassword("mypassword")
	if err := ComparePassword(hash, "mypassword"); err != nil {
		t.Errorf("should match, got: %v", err)
	}
}

func TestComparePassword_Mismatch(t *testing.T) {
	hash, _ := HashPassword("correct")
	if err := ComparePassword(hash, "wrong"); err == nil {
		t.Error("should fail for wrong password")
	}
}

func TestHashPassword_EmptyString(t *testing.T) {
	hash, err := HashPassword("")
	if err != nil {
		t.Fatalf("bcrypt should accept empty string: %v", err)
	}
	if err := ComparePassword(hash, ""); err != nil {
		t.Error("empty password should still verify")
	}
}
