package valueobjects

import "fmt"

type Email struct {
	value string
}

func NewEmail(value string) (Email, error) {
	if value == "" {
		return Email{}, fmt.Errorf("email cannot be empty")
	}
	if !isValidEmail(value) {
		return Email{}, fmt.Errorf("invalid email format")
	}
	return Email{value: normalizeEmail(value)}, nil
}

func MustEmail(value string) Email {
	e, err := NewEmail(value)
	if err != nil {
		panic(err)
	}
	return e
}

func (e Email) Value() string {
	return e.value
}

func (e Email) String() string {
	return e.value
}

func isValidEmail(email string) bool {
	for i := 0; i < len(email); i++ {
		if email[i] == '@' {
			return i > 0 && i < len(email)-1
		}
	}
	return false
}

func normalizeEmail(email string) string {
	result := make([]byte, len(email))
	for i := 0; i < len(email); i++ {
		c := email[i]
		if c >= 'A' && c <= 'Z' {
			c += 'a' - 'A'
		}
		result[i] = c
	}
	return string(result)
}
