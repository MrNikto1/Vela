package requests

type UpdatePrivacySettingsRequest struct {
	ShowOnlineStatus    *bool `json:"show_online_status,omitempty"`
	ShowLastSeen        *bool `json:"show_last_seen,omitempty"`
	AllowFriendRequests *bool `json:"allow_friend_requests,omitempty"`
	ShowInSearch        *bool `json:"show_in_search,omitempty"`
}

type UpdateSettingsRequest struct {
	Language *string `json:"language,omitempty"`
	Timezone *string `json:"timezone,omitempty"`
	Theme    *string `json:"theme,omitempty"`
}
