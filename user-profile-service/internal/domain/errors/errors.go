package errors

type DomainError interface {
	error
	Code() string
}

type domainError struct {
	msg  string
	code string
}

func (e *domainError) Error() string { return e.msg }
func (e *domainError) Code() string  { return e.code }

func NewDomainError(msg, code string) DomainError {
	return &domainError{msg: msg, code: code}
}

var (
	ErrProfileNotFound         = NewDomainError("Profile not found", "PROFILE_001")
	ErrUsernameTaken           = NewDomainError("Username already taken", "PROFILE_002")
	ErrInvalidUsername         = NewDomainError("Invalid username format", "PROFILE_003")
	ErrPrivacySettingsNotFound = NewDomainError("Privacy settings not found", "PROFILE_004")
	ErrFriendNotFound          = NewDomainError("Friend not found", "PROFILE_005")
	ErrFriendRequestExists     = NewDomainError("Friend request already exists", "PROFILE_006")
	ErrCannotFriendSelf        = NewDomainError("Cannot add yourself as friend", "PROFILE_007")
	ErrFriendBlocked           = NewDomainError("Friend is blocked", "PROFILE_008")
	ErrForbidden               = NewDomainError("Access denied", "PROFILE_403")
)
