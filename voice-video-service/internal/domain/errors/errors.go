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

type CallNotFoundError struct {
	*DomainError
}

func NewCallNotFoundError(id string) *CallNotFoundError {
	return &CallNotFoundError{
		DomainError: NewDomainError("VOICE_001", "Call not found: "+id),
	}
}

type CallNotActiveError struct {
	*DomainError
}

func NewCallNotActiveError(id string) *CallNotActiveError {
	return &CallNotActiveError{
		DomainError: NewDomainError("VOICE_002", "Call is not active: "+id),
	}
}

type ParticipantNotFoundError struct {
	*DomainError
}

func NewParticipantNotFoundError(userID string) *ParticipantNotFoundError {
	return &ParticipantNotFoundError{
		DomainError: NewDomainError("VOICE_003", "Participant not found: "+userID),
	}
}

type ParticipantAlreadyJoinedError struct {
	*DomainError
}

func NewParticipantAlreadyJoinedError(userID string) *ParticipantAlreadyJoinedError {
	return &ParticipantAlreadyJoinedError{
		DomainError: NewDomainError("VOICE_004", "Participant already in call: "+userID),
	}
}

type CallFullError struct {
	*DomainError
}

func NewCallFullError() *CallFullError {
	return &CallFullError{
		DomainError: NewDomainError("VOICE_005", "Call has reached maximum participants"),
	}
}

type TURNCredentialsExpiredError struct {
	*DomainError
}

func NewTURNCredentialsExpiredError() *TURNCredentialsExpiredError {
	return &TURNCredentialsExpiredError{
		DomainError: NewDomainError("VOICE_006", "TURN credentials expired"),
	}
}

type RecordingNotFoundError struct {
	*DomainError
}

func NewRecordingNotFoundError(id string) *RecordingNotFoundError {
	return &RecordingNotFoundError{
		DomainError: NewDomainError("VOICE_007", "Recording not found: "+id),
	}
}
