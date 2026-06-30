package entities

import "time"

type LoginAttempt struct {
	ID            string
	UserID        string
	Email         *string
	UserAgent     *string
	FailureReason *string
	AttemptAt     time.Time
	DeviceID      *string
	Location      *string
	IPAddress     string
	Success       bool
}
