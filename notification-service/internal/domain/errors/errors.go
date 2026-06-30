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

type NotificationNotFoundError struct {
	*DomainError
}

func NewNotificationNotFoundError(id string) *NotificationNotFoundError {
	return &NotificationNotFoundError{
		DomainError: NewDomainError("NOTIF_001", "Notification not found: "+id),
	}
}

type PreferencesNotFoundError struct {
	*DomainError
}

func NewPreferencesNotFoundError(userID string) *PreferencesNotFoundError {
	return &PreferencesNotFoundError{
		DomainError: NewDomainError("NOTIF_002", "Notification preferences not found for user: "+userID),
	}
}

type InvalidChannelError struct {
	*DomainError
}

func NewInvalidChannelError(channel string) *InvalidChannelError {
	return &InvalidChannelError{
		DomainError: NewDomainError("NOTIF_003", "Invalid notification channel: "+channel),
	}
}

type TemplateNotFoundError struct {
	*DomainError
}

func NewTemplateNotFoundError(name string) *TemplateNotFoundError {
	return &TemplateNotFoundError{
		DomainError: NewDomainError("NOTIF_004", "Notification template not found: "+name),
	}
}

type DeliveryFailedError struct {
	*DomainError
}

func NewDeliveryFailedError(channel string, reason string) *DeliveryFailedError {
	return &DeliveryFailedError{
		DomainError: NewDomainError("NOTIF_005", "Delivery failed via "+channel+": "+reason),
	}
}
