package responses

import (
	"github.com/vela-platform/notification-service/internal/domain/entities"
)

type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message"`
	Code    string `json:"code,omitempty"`
}

type SuccessResponse struct {
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

type NotificationDTO struct {
	ID          string                 `json:"id"`
	UserID      string                 `json:"userId"`
	Title       string                 `json:"title"`
	Body        string                 `json:"body"`
	Channel     string                 `json:"channel"`
	Status      string                 `json:"status"`
	EventType   string                 `json:"eventType"`
	ReferenceID string                 `json:"referenceId,omitempty"`
	Metadata    map[string]interface{} `json:"metadata,omitempty"`
	CreatedAt   string                 `json:"createdAt"`
	ReadAt      *string                `json:"readAt,omitempty"`
}

type PreferenceDTO struct {
	InAppNotifications bool              `json:"inAppNotifications"`
	EventTypes         map[string]bool   `json:"eventTypes"`
	QuietHoursStart    *string           `json:"quietHoursStart,omitempty"`
	QuietHoursEnd      *string           `json:"quietHoursEnd,omitempty"`
	UpdatedAt          string            `json:"updatedAt"`
}

func ToNotificationDTO(n *entities.Notification) NotificationDTO {
	dto := NotificationDTO{
		ID:          n.ID,
		UserID:      n.UserID,
		Title:       n.Title,
		Body:        n.Body,
		Channel:     string(n.Channel),
		Status:      string(n.Status),
		EventType:   n.EventType,
		ReferenceID: n.ReferenceID,
		Metadata:    n.Metadata,
		CreatedAt:   n.CreatedAt.UTC().Format("2006-01-02T15:04:05Z"),
	}
	if n.ReadAt != nil {
		readAt := n.ReadAt.UTC().Format("2006-01-02T15:04:05Z")
		dto.ReadAt = &readAt
	}
	return dto
}

func ToPreferenceDTO(p *entities.NotificationPreference) PreferenceDTO {
	return PreferenceDTO{
		InAppNotifications: p.InAppNotifications,
		EventTypes:         p.EventTypes,
		QuietHoursStart:    p.QuietHoursStart,
		QuietHoursEnd:      p.QuietHoursEnd,
		UpdatedAt:          p.UpdatedAt.UTC().Format("2006-01-02T15:04:05Z"),
	}
}
