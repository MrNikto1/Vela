package entities

type UserType string

const (
	UserTypeAdmin     UserType = "Admin"
	UserTypeUser      UserType = "User"
	UserTypeModerator UserType = "Moderator"
)
