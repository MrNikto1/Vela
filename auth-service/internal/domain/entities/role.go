package entities

import "time"

type Role struct {
	ID          string
	Name        string
	Description *string
	IsActive    bool
	CreatedAt   time.Time
	UpdatedAt   *time.Time
	Permissions []Permission
}

func NewRole(name string) *Role {
	now := time.Now().UTC()
	return &Role{
		Name:      name,
		IsActive:  false,
		CreatedAt: now,
	}
}

func (r *Role) Activate()   { r.IsActive = true }
func (r *Role) Deactivate() { r.IsActive = false }
