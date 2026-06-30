package tests

import (
	"testing"
	"time"

	"github.com/vela-platform/analytics-service/internal/domain/entities"
)

func TestNewAnalyticsEvent(t *testing.T) {
	now := time.Now()
	chID := "channel-1"
	grID := "group-1"
	meta := map[string]interface{}{"source": "web"}

	event := entities.NewAnalyticsEvent("evt-1", entities.EventUserRegistered, "user-1", &chID, &grID, meta, now)

	if event.ID != "evt-1" {
		t.Errorf("expected ID evt-1, got %s", event.ID)
	}
	if event.Type != entities.EventUserRegistered {
		t.Errorf("expected type %s, got %s", entities.EventUserRegistered, event.Type)
	}
	if event.UserID != "user-1" {
		t.Errorf("expected UserID user-1, got %s", event.UserID)
	}
	if event.ChannelID == nil || *event.ChannelID != "channel-1" {
		t.Errorf("expected ChannelID channel-1, got %v", event.ChannelID)
	}
	if event.GroupID == nil || *event.GroupID != "group-1" {
		t.Errorf("expected GroupID group-1, got %v", event.GroupID)
	}
	if event.Meta["source"] != "web" {
		t.Errorf("expected meta source web, got %v", event.Meta["source"])
	}
	if !event.Timestamp.Equal(now) {
		t.Errorf("expected timestamp %v, got %v", now, event.Timestamp)
	}
	if event.CreatedAt.IsZero() {
		t.Error("expected CreatedAt to be set")
	}
}

func TestNewAnalyticsEventWithNilPointers(t *testing.T) {
	now := time.Now()
	event := entities.NewAnalyticsEvent("evt-2", entities.EventUserLoggedIn, "user-2", nil, nil, nil, now)

	if event.ChannelID != nil {
		t.Error("expected ChannelID to be nil")
	}
	if event.GroupID != nil {
		t.Error("expected GroupID to be nil")
	}
	if event.Meta != nil {
		t.Error("expected Meta to be nil")
	}
}

func TestNewAnalyticsEventAllTypes(t *testing.T) {
	types := []entities.EventType{
		entities.EventUserRegistered,
		entities.EventUserLoggedIn,
		entities.EventUserLoggedOut,
		entities.EventMessageSent,
		entities.EventCallStarted,
		entities.EventCallEnded,
		entities.EventFileUploaded,
		entities.EventChannelCreated,
		entities.EventChannelJoined,
		entities.EventChannelLeft,
		entities.EventReactionAdded,
		entities.EventVoiceMessageSent,
	}
	for _, et := range types {
		event := entities.NewAnalyticsEvent("id", et, "u", nil, nil, nil, time.Now())
		if event.Type != et {
			t.Errorf("expected type %s, got %s", et, event.Type)
		}
	}
}

func TestNewUserActivity(t *testing.T) {
	now := time.Now()
	meta := map[string]interface{}{"ip": "127.0.0.1"}

	ua := entities.NewUserActivity("act-1", "user-1", entities.EventMessageSent, "sent a message", "10.0.0.1", "curl/7.0", "sess-1", meta, now)

	if ua.ID != "act-1" {
		t.Errorf("expected ID act-1, got %s", ua.ID)
	}
	if ua.UserID != "user-1" {
		t.Errorf("expected UserID user-1, got %s", ua.UserID)
	}
	if ua.EventType != entities.EventMessageSent {
		t.Errorf("expected EventType message.sent, got %s", ua.EventType)
	}
	if ua.Description != "sent a message" {
		t.Errorf("expected description 'sent a message', got %s", ua.Description)
	}
	if ua.IP != "10.0.0.1" {
		t.Errorf("expected IP 10.0.0.1, got %s", ua.IP)
	}
	if ua.UserAgent != "curl/7.0" {
		t.Errorf("expected UserAgent curl/7.0, got %s", ua.UserAgent)
	}
	if ua.SessionID != "sess-1" {
		t.Errorf("expected SessionID sess-1, got %s", ua.SessionID)
	}
	if ua.Meta["ip"] != "127.0.0.1" {
		t.Errorf("expected meta ip 127.0.0.1, got %v", ua.Meta["ip"])
	}
	if !ua.Timestamp.Equal(now) {
		t.Errorf("expected timestamp %v, got %v", now, ua.Timestamp)
	}
	if ua.CreatedAt.IsZero() {
		t.Error("expected CreatedAt to be set")
	}
}

func TestNewChannelDailyActivity(t *testing.T) {
	date := time.Date(2024, 1, 15, 10, 0, 0, 0, time.UTC)
	cda := entities.NewChannelDailyActivity("cda-1", "channel-1", date)

	if cda.ID != "cda-1" {
		t.Errorf("expected ID cda-1, got %s", cda.ID)
	}
	if cda.ChannelID != "channel-1" {
		t.Errorf("expected ChannelID channel-1, got %s", cda.ChannelID)
	}
	expectedDate := date.Truncate(24 * time.Hour)
	if !cda.Date.Equal(expectedDate) {
		t.Errorf("expected date %v, got %v", expectedDate, cda.Date)
	}
	if cda.CreatedAt.IsZero() {
		t.Error("expected CreatedAt to be set")
	}
}

func TestNewUserDailyMetric(t *testing.T) {
	date := time.Date(2024, 1, 15, 10, 0, 0, 0, time.UTC)
	udm := entities.NewUserDailyMetric("udm-1", "user-1", date)

	if udm.ID != "udm-1" {
		t.Errorf("expected ID udm-1, got %s", udm.ID)
	}
	if udm.UserID != "user-1" {
		t.Errorf("expected UserID user-1, got %s", udm.UserID)
	}
	expectedDate := date.Truncate(24 * time.Hour)
	if !udm.Date.Equal(expectedDate) {
		t.Errorf("expected date %v, got %v", expectedDate, udm.Date)
	}
	if udm.CreatedAt.IsZero() {
		t.Error("expected CreatedAt to be set")
	}
}

func TestUserDailyMetricAddMessage(t *testing.T) {
	udm := entities.NewUserDailyMetric("udm-1", "user-1", time.Now())
	udm.AddMessage()
	if udm.MessagesSent != 1 {
		t.Errorf("expected MessagesSent 1, got %d", udm.MessagesSent)
	}
	udm.AddMessage()
	if udm.MessagesSent != 2 {
		t.Errorf("expected MessagesSent 2, got %d", udm.MessagesSent)
	}
}

func TestUserDailyMetricAddCall(t *testing.T) {
	udm := entities.NewUserDailyMetric("udm-1", "user-1", time.Now())
	udm.AddCall(120)
	if udm.CallsMade != 1 {
		t.Errorf("expected CallsMade 1, got %d", udm.CallsMade)
	}
	if udm.CallsDuration != 120 {
		t.Errorf("expected CallsDuration 120, got %d", udm.CallsDuration)
	}
	udm.AddCall(60)
	if udm.CallsMade != 2 {
		t.Errorf("expected CallsMade 2, got %d", udm.CallsMade)
	}
	if udm.CallsDuration != 180 {
		t.Errorf("expected CallsDuration 180, got %d", udm.CallsDuration)
	}
}

func TestUserDailyMetricAddFileUpload(t *testing.T) {
	udm := entities.NewUserDailyMetric("udm-1", "user-1", time.Now())
	udm.AddFileUpload()
	if udm.FilesUploaded != 1 {
		t.Errorf("expected FilesUploaded 1, got %d", udm.FilesUploaded)
	}
}

func TestUserDailyMetricAddReaction(t *testing.T) {
	udm := entities.NewUserDailyMetric("udm-1", "user-1", time.Now())
	udm.AddReaction()
	if udm.ReactionsAdded != 1 {
		t.Errorf("expected ReactionsAdded 1, got %d", udm.ReactionsAdded)
	}
}

func TestUserDailyMetricAddVoiceMessage(t *testing.T) {
	udm := entities.NewUserDailyMetric("udm-1", "user-1", time.Now())
	udm.AddVoiceMessage()
	if udm.VoiceMessagesSent != 1 {
		t.Errorf("expected VoiceMessagesSent 1, got %d", udm.VoiceMessagesSent)
	}
}

func TestUserDailyMetricJoinChannel(t *testing.T) {
	udm := entities.NewUserDailyMetric("udm-1", "user-1", time.Now())
	udm.JoinChannel()
	if udm.ChannelsJoined != 1 {
		t.Errorf("expected ChannelsJoined 1, got %d", udm.ChannelsJoined)
	}
}

func TestUserDailyMetricLeaveChannel(t *testing.T) {
	udm := entities.NewUserDailyMetric("udm-1", "user-1", time.Now())
	udm.LeaveChannel()
	if udm.ChannelsLeft != 1 {
		t.Errorf("expected ChannelsLeft 1, got %d", udm.ChannelsLeft)
	}
}

func TestNewPlatformDailyMetric(t *testing.T) {
	date := time.Date(2024, 1, 15, 10, 0, 0, 0, time.UTC)
	pdm := entities.NewPlatformDailyMetric("pdm-1", date)

	if pdm.ID != "pdm-1" {
		t.Errorf("expected ID pdm-1, got %s", pdm.ID)
	}
	expectedDate := date.Truncate(24 * time.Hour)
	if !pdm.Date.Equal(expectedDate) {
		t.Errorf("expected date %v, got %v", expectedDate, pdm.Date)
	}
	if pdm.CreatedAt.IsZero() {
		t.Error("expected CreatedAt to be set")
	}
}

func TestNewPlatformWeeklyMetric(t *testing.T) {
	weekStart := time.Date(2024, 1, 15, 10, 0, 0, 0, time.UTC)
	pwm := entities.NewPlatformWeeklyMetric("pwm-1", weekStart)

	if pwm.ID != "pwm-1" {
		t.Errorf("expected ID pwm-1, got %s", pwm.ID)
	}
	expectedStart := weekStart.Truncate(24 * time.Hour)
	if !pwm.WeekStart.Equal(expectedStart) {
		t.Errorf("expected weekStart %v, got %v", expectedStart, pwm.WeekStart)
	}
	expectedEnd := weekStart.AddDate(0, 0, 7).Truncate(24 * time.Hour)
	if !pwm.WeekEnd.Equal(expectedEnd) {
		t.Errorf("expected weekEnd %v, got %v", expectedEnd, pwm.WeekEnd)
	}
	if pwm.CreatedAt.IsZero() {
		t.Error("expected CreatedAt to be set")
	}
}

func TestNewPlatformMonthlyMetric(t *testing.T) {
	monthStart := time.Date(2024, 1, 15, 10, 0, 0, 0, time.UTC)
	pmm := entities.NewPlatformMonthlyMetric("pmm-1", monthStart)

	if pmm.ID != "pmm-1" {
		t.Errorf("expected ID pmm-1, got %s", pmm.ID)
	}
	expectedStart := monthStart.Truncate(24 * time.Hour)
	if !pmm.MonthStart.Equal(expectedStart) {
		t.Errorf("expected monthStart %v, got %v", expectedStart, pmm.MonthStart)
	}
	expectedEnd := monthStart.AddDate(0, 1, 0).Truncate(24 * time.Hour)
	if !pmm.MonthEnd.Equal(expectedEnd) {
		t.Errorf("expected monthEnd %v, got %v", expectedEnd, pmm.MonthEnd)
	}
	if pmm.CreatedAt.IsZero() {
		t.Error("expected CreatedAt to be set")
	}
}

