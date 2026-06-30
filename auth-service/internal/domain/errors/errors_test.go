package errors

import "testing"

func TestDomainError(t *testing.T) {
	err := NewDomainError("AUTH_001", "test error")

	if err.ErrorCode != "AUTH_001" {
		t.Errorf("expected error code 'AUTH_001', got '%s'", err.ErrorCode)
	}
	if err.Message != "test error" {
		t.Errorf("expected message 'test error', got '%s'", err.Message)
	}

	expected := "[AUTH_001] test error"
	if err.Error() != expected {
		t.Errorf("expected error string '%s', got '%s'", expected, err.Error())
	}
}

func TestUserAlreadyExistsError(t *testing.T) {
	err := UserAlreadyExistsError{Identifier: "test@example.com"}

	expected := "[AUTH_002] user with identifier 'test@example.com' already exists"
	if err.Error() != expected {
		t.Errorf("expected '%s', got '%s'", expected, err.Error())
	}
}

func TestUserNotFoundError(t *testing.T) {
	err := UserNotFoundError{UserID: "user-123"}

	expected := "[AUTH_006] user 'user-123' not found or inactive"
	if err.Error() != expected {
		t.Errorf("expected '%s', got '%s'", expected, err.Error())
	}
}

func TestInvalidCredentialsError(t *testing.T) {
	err := InvalidCredentialsError{}

	expected := "[AUTH_001] invalid credentials"
	if err.Error() != expected {
		t.Errorf("expected '%s', got '%s'", expected, err.Error())
	}
}

func TestAccountLockedError(t *testing.T) {
	err := AccountLockedError{}

	expected := "[AUTH_007] account is inactive"
	if err.Error() != expected {
		t.Errorf("expected '%s', got '%s'", expected, err.Error())
	}
}

func TestTokenExpiredError(t *testing.T) {
	err := TokenExpiredError{}

	expected := "[AUTH_004] token has expired"
	if err.Error() != expected {
		t.Errorf("expected '%s', got '%s'", expected, err.Error())
	}
}

func TestInvalidTokenError(t *testing.T) {
	err := InvalidTokenError{}

	expected := "[AUTH_003] invalid refresh token"
	if err.Error() != expected {
		t.Errorf("expected '%s', got '%s'", expected, err.Error())
	}
}

func TestTokenRevokedError(t *testing.T) {
	err := TokenRevokedError{}

	expected := "[AUTH_005] token was revoked"
	if err.Error() != expected {
		t.Errorf("expected '%s', got '%s'", expected, err.Error())
	}
}

func TestTwoFactorRequiredError(t *testing.T) {
	err := TwoFactorRequiredError{}

	expected := "[AUTH_008] 2FA is not enabled for user"
	if err.Error() != expected {
		t.Errorf("expected '%s', got '%s'", expected, err.Error())
	}
}

func TestInvalid2FACodeError(t *testing.T) {
	err := Invalid2FACodeError{}

	expected := "[AUTH_009] invalid 2FA code"
	if err.Error() != expected {
		t.Errorf("expected '%s', got '%s'", expected, err.Error())
	}
}

func TestRoleNotFoundError(t *testing.T) {
	err := RoleNotFoundError{RoleName: "admin"}

	expected := "[AUTH_010] role 'admin' not found"
	if err.Error() != expected {
		t.Errorf("expected '%s', got '%s'", expected, err.Error())
	}
}

func TestValidationError(t *testing.T) {
	err := ValidationError{Field: "email", Message: "required"}

	expected := "validation error on field 'email': required"
	if err.Error() != expected {
		t.Errorf("expected '%s', got '%s'", expected, err.Error())
	}
}
