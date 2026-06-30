package entities

import "time"

type UserRole struct {
	ID         string
	UserID     string
	RoleID     string
	AssignedAt time.Time
	AssignedBy *string
}
