package responses

type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message"`
	Code    string `json:"code,omitempty"`
}

type SuccessResponse struct {
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

type AuthResponse struct {
	AccessToken  string         `json:"accessToken"`
	RefreshToken string         `json:"refreshToken"`
	ExpiresAt    string         `json:"expiresAt"`
	User         UserProfileDTO `json:"user"`
}

type LoginResponse struct {
	Success        bool         `json:"success"`
	Requires2FA    bool         `json:"requires2FA"`
	AuthSessionID  *string      `json:"authSessionId,omitempty"`
	Authentication *AuthResponse `json:"authenticationResult,omitempty"`
}

type UserProfileDTO struct {
	ID          string `json:"id"`
	Email       string `json:"email"`
	Username    string `json:"username"`
	DisplayName string `json:"displayName"`
	AvatarURL   string `json:"avatarUrl"`
	UserType    string `json:"userType"`
	MFAEnabled  bool   `json:"mfaEnabled"`
	CreatedAt   string `json:"createdAt"`
}

type UserSearchResultDTO struct {
	ID          string `json:"id"`
	Email       string `json:"email"`
	Username    string `json:"username"`
	DisplayName string `json:"displayName"`
	AvatarURL   string `json:"avatarUrl"`
}

type Enable2FAResponse struct {
	Secret      string   `json:"secret"`
	QrCodeURL   string   `json:"qrCodeUrl"`
	BackupCodes []string `json:"backupCodes"`
}
