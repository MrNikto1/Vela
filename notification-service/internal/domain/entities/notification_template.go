package entities

import "time"

type NotificationTemplate struct {
	ID        string
	Name      string
	Channel   NotificationChannel
	Title     string
	Body      string
	Variables []string
	Locale    string
	CreatedAt time.Time
	UpdatedAt time.Time
}

func NewNotificationTemplate(name string, channel NotificationChannel, title, body string) *NotificationTemplate {
	return &NotificationTemplate{
		Name:      name,
		Channel:   channel,
		Title:     title,
		Body:      body,
		Variables: []string{},
		Locale:    "en",
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	}
}
