package errors

import "fmt"

type DomainError struct {
	ErrorCode string
	Message   string
}

func (e DomainError) Error() string {
	return fmt.Sprintf("[%s] %s", e.ErrorCode, e.Message)
}

func NewDomainError(code, message string) *DomainError {
	return &DomainError{ErrorCode: code, Message: message}
}

type UserAlreadyExistsError struct {
	Identifier string
}

func (e UserAlreadyExistsError) Error() string {
	return fmt.Sprintf("[AUTH_002] user with identifier '%s' already exists", e.Identifier)
}

type UserNotFoundError struct {
	UserID string
}

func (e UserNotFoundError) Error() string {
	return fmt.Sprintf("[AUTH_006] user '%s' not found or inactive", e.UserID)
}

type InvalidCredentialsError struct{}

func (e InvalidCredentialsError) Error() string {
	return "[AUTH_001] invalid credentials"
}

type AccountLockedError struct{}

func (e AccountLockedError) Error() string {
	return "[AUTH_007] account is inactive"
}

type TokenExpiredError struct{}

func (e TokenExpiredError) Error() string {
	return "[AUTH_004] token has expired"
}

type InvalidTokenError struct{}

func (e InvalidTokenError) Error() string {
	return "[AUTH_003] invalid refresh token"
}

type TokenRevokedError struct{}

func (e TokenRevokedError) Error() string {
	return "[AUTH_005] token was revoked"
}

type TwoFactorRequiredError struct{}

func (e TwoFactorRequiredError) Error() string {
	return "[AUTH_008] 2FA is not enabled for user"
}

type Invalid2FACodeError struct{}

func (e Invalid2FACodeError) Error() string {
	return "[AUTH_009] invalid 2FA code"
}

type RoleNotFoundError struct {
	RoleName string
}

func (e RoleNotFoundError) Error() string {
	return fmt.Sprintf("[AUTH_010] role '%s' not found", e.RoleName)
}

type ValidationError struct {
	Field   string
	Message string
}

func (e ValidationError) Error() string {
	return fmt.Sprintf("validation error on field '%s': %s", e.Field, e.Message)
}

type ProviderNotFoundError struct {
	Provider string
}

func (e ProviderNotFoundError) Error() string {
	return fmt.Sprintf("[AUTH_011] provider '%s' not supported", e.Provider)
}

type FederatedIdentityAlreadyLinkedError struct {
	Provider string
}

func (e FederatedIdentityAlreadyLinkedError) Error() string {
	return fmt.Sprintf("[AUTH_012] account already linked to provider '%s'", e.Provider)
}

type FederatedIdentityNotFoundError struct {
	Provider string
}

func (e FederatedIdentityNotFoundError) Error() string {
	return fmt.Sprintf("[AUTH_013] no linked identity for provider '%s'", e.Provider)
}

type OAuthStateMismatchError struct{}

func (e OAuthStateMismatchError) Error() string {
	return "[AUTH_014] OAuth state mismatch — possible CSRF attack"
}

type FederationTokenExchangeError struct {
	Provider string
	Err      error
}

func (e FederationTokenExchangeError) Error() string {
	return fmt.Sprintf("[AUTH_015] token exchange with '%s' failed: %v", e.Provider, e.Err)
}

func (e FederationTokenExchangeError) Unwrap() error {
	return e.Err
}
