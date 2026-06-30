package entities

import "time"

type NotificationPreference struct {
	UserID             string
	InAppNotifications bool
	EventTypes         map[string]bool
	QuietHoursStart    *string
	QuietHoursEnd      *string
	UpdatedAt          time.Time
}

func NewNotificationPreference(userID string) *NotificationPreference {
	return &NotificationPreference{
		UserID:             userID,
		InAppNotifications: true,
		EventTypes: map[string]bool{
			"timer_phase_change":   true,
			"poll_created":         true,
			"media_room_invite":    true,
			"game_invite":          true,
			"focus_mode_activated": false,
		},
		UpdatedAt: time.Now().UTC(),
	}
}

func (p *NotificationPreference) IsEventEnabled(eventType string) bool {
	enabled, ok := p.EventTypes[eventType]
	if !ok {
		return true
	}
	return enabled
}

func (p *NotificationPreference) Update(inApp *bool, eventTypes map[string]bool) {
	if inApp != nil {
		p.InAppNotifications = *inApp
	}
	for k, v := range eventTypes {
		p.EventTypes[k] = v
	}
	p.UpdatedAt = time.Now().UTC()
}
