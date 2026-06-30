package requests

import "github.com/vela-platform/notification-service/internal/domain/entities"

type UpdatePreferencesRequest struct {
	InAppNotifications *bool             `json:"inAppNotifications"`
	EventTypes         map[string]bool   `json:"eventTypes"`
	QuietHoursStart    *string           `json:"quietHoursStart"`
	QuietHoursEnd      *string           `json:"quietHoursEnd"`
}

func ToPreferenceEntity(userID string, req *UpdatePreferencesRequest) *entities.NotificationPreference {
	p := entities.NewNotificationPreference(userID)
	p.Update(req.InAppNotifications, req.EventTypes)
	if req.QuietHoursStart != nil {
		p.QuietHoursStart = req.QuietHoursStart
	}
	if req.QuietHoursEnd != nil {
		p.QuietHoursEnd = req.QuietHoursEnd
	}
	return p
}
