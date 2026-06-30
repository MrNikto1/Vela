package valueobjects

import "testing"

func TestNewEmail(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantErr bool
	}{
		{"valid email", "test@example.com", false},
		{"valid uppercase email", "Test@Example.COM", false},
		{"empty email", "", true},
		{"no @ symbol", "testexample.com", true},
		{"@ at start", "@example.com", true},
		{"@ at end", "test@", true},
		{"only @", "@", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			email, err := NewEmail(tt.input)
			if (err != nil) != tt.wantErr {
				t.Errorf("NewEmail() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr {
				if email.Value() == "" {
					t.Error("expected non-empty email value")
				}
			}
		})
	}
}

func TestEmailNormalization(t *testing.T) {
	email, err := NewEmail("Test@Example.COM")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if email.Value() != "test@example.com" {
		t.Errorf("expected normalized email 'test@example.com', got '%s'", email.Value())
	}
}

func TestEmailString(t *testing.T) {
	email, err := NewEmail("test@example.com")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if email.String() != "test@example.com" {
		t.Errorf("expected String() 'test@example.com', got '%s'", email.String())
	}
}

func TestMustEmail(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Error("expected panic for invalid email")
		}
	}()

	MustEmail("")
}

func TestMustEmailValid(t *testing.T) {
	email := MustEmail("test@example.com")
	if email.Value() != "test@example.com" {
		t.Errorf("expected 'test@example.com', got '%s'", email.Value())
	}
}

func TestHashedPassword(t *testing.T) {
	hash := "bcrypt_hash_12345"
	hp := NewHashedPassword(hash)

	if hp.Hash() != hash {
		t.Errorf("expected hash '%s', got '%s'", hash, hp.Hash())
	}
	if hp.CreatedAt().IsZero() {
		t.Error("expected CreatedAt to be set")
	}
}
