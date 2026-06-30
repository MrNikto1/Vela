package errors

import "fmt"

// domainError представляет ошибку доменного уровня.
type domainError struct {
	code    string
	message string
	cause   error
}

// Error реализует интерфейс error.
func (e *domainError) Error() string {
	if e.cause != nil {
		return fmt.Sprintf("[%s] %s: %v", e.code, e.message, e.cause)
	}
	return fmt.Sprintf("[%s] %s", e.code, e.message)
}

// Unwrap возвращает причину ошибки.
func (e *domainError) Unwrap() error {
	return e.cause
}

// Code возвращает код ошибки.
func (e *domainError) Code() string {
	return e.code
}

// New создаёт новую domain error.
func New(code, message string) error {
	return &domainError{
		code:    code,
		message: message,
	}
}

// Wrap оборачивает ошибку с доменным контекстом.
func Wrap(cause error, code, message string) error {
	return &domainError{
		code:    code,
		message: message,
		cause:   cause,
	}
}

// IsNotFound проверяет, является ли ошибка ошибкой "не найдено".
func IsNotFound(err error) bool {
	de, ok := err.(*domainError)
	return ok && de.code == "NOT_FOUND"
}

// IsAlreadyExists проверяет, является ли ошибка ошибкой "уже существует".
func IsAlreadyExists(err error) bool {
	de, ok := err.(*domainError)
	return ok && de.code == "ALREADY_EXISTS"
}

// IsUnauthorized проверяет, является ли ошибка ошибкой "не авторизован".
func IsUnauthorized(err error) bool {
	de, ok := err.(*domainError)
	return ok && de.code == "UNAUTHORIZED"
}

// IsForbidden проверяет, является ли ошибка ошибкой "доступ запрещён".
func IsForbidden(err error) bool {
	de, ok := err.(*domainError)
	return ok && de.code == "FORBIDDEN"
}

// Предопределённые ошибки
var (
	ErrNotFound       = New("NOT_FOUND", "resource not found")
	ErrAlreadyExists  = New("ALREADY_EXISTS", "resource already exists")
	ErrUnauthorized   = New("UNAUTHORIZED", "unauthorized access")
	ErrForbidden      = New("FORBIDDEN", "access forbidden")
	ErrValidation     = New("VALIDATION_ERROR", "validation error")
	ErrInternal       = New("INTERNAL_ERROR", "internal error")
	ErrBadRequest     = New("BAD_REQUEST", "bad request")
)