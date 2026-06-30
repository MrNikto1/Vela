package crypto

import "testing"

func TestBcryptHasherHashPassword(t *testing.T) {
	hasher := NewBcryptHasher(11)

	password := "my-secret-password"
	hash, err := hasher.HashPassword(password)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if hash == "" {
		t.Error("expected non-empty hash")
	}
	if hash == password {
		t.Error("expected hash to be different from password")
	}
}

func TestBcryptHasherVerifyPassword(t *testing.T) {
	hasher := NewBcryptHasher(11)

	password := "my-secret-password"
	hash, err := hasher.HashPassword(password)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !hasher.VerifyPassword(hash, password) {
		t.Error("expected password to verify correctly")
	}

	if hasher.VerifyPassword(hash, "wrong-password") {
		t.Error("expected wrong password to fail verification")
	}
}

func TestBcryptHasherEmptyPassword(t *testing.T) {
	hasher := NewBcryptHasher(11)

	_, err := hasher.HashPassword("")
	if err == nil {
		t.Error("expected error for empty password")
	}
}

func TestBcryptHasherVerifyEmptyValues(t *testing.T) {
	hasher := NewBcryptHasher(11)

	if hasher.VerifyPassword("", "password") {
		t.Error("expected false for empty hash")
	}
	if hasher.VerifyPassword("hash", "") {
		t.Error("expected false for empty password")
	}
	if hasher.VerifyPassword("", "") {
		t.Error("expected false for both empty")
	}
}

func TestBcryptHasherDifferentHashes(t *testing.T) {
	hasher := NewBcryptHasher(11)

	password := "same-password"
	hash1, err := hasher.HashPassword(password)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	hash2, err := hasher.HashPassword(password)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Bcrypt generates different hashes for the same password due to random salt
	if hash1 == hash2 {
		t.Error("expected different hashes for same password (random salt)")
	}

	// But both should verify correctly
	if !hasher.VerifyPassword(hash1, password) {
		t.Error("expected hash1 to verify")
	}
	if !hasher.VerifyPassword(hash2, password) {
		t.Error("expected hash2 to verify")
	}
}

func TestBcryptHasherDefaultCost(t *testing.T) {
	hasher := NewBcryptHasher(0) // Invalid cost, should use default
	hash, err := hasher.HashPassword("password")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if hash == "" {
		t.Error("expected non-empty hash")
	}
}

func TestBcryptHasherVerifyDifferentPasswords(t *testing.T) {
	hasher := NewBcryptHasher(11)

	hash1, _ := hasher.HashPassword("password1")
	hash2, _ := hasher.HashPassword("password2")

	if hasher.VerifyPassword(hash1, "password2") {
		t.Error("expected hash1 to not verify with password2")
	}
	if hasher.VerifyPassword(hash2, "password1") {
		t.Error("expected hash2 to not verify with password1")
	}
}
