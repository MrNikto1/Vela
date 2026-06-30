package entities

import "time"

type PrivacySettings struct {
	UserID              string
	ShowOnlineStatus    bool
	ShowLastSeen        bool
	AllowFriendRequests bool
	ShowInSearch        bool
	UpdatedAt           time.Time
}

func NewPrivacySettings(userID string) *PrivacySettings {
	return &PrivacySettings{
		UserID:              userID,
		ShowOnlineStatus:    true,
		ShowLastSeen:        true,
		AllowFriendRequests: true,
		ShowInSearch:        true,
		UpdatedAt:           time.Now().UTC(),
	}
}

func (s *PrivacySettings) Update(showOnline, showLastSeen, allowFriendRequests, showInSearch bool) {
	s.ShowOnlineStatus = showOnline
	s.ShowLastSeen = showLastSeen
	s.AllowFriendRequests = allowFriendRequests
	s.ShowInSearch = showInSearch
	s.UpdatedAt = time.Now().UTC()
}
