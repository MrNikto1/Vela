package auth

import (
	"context"
	"fmt"

	"github.com/vela-platform/pkg/client"
)

type AuthServiceClient struct {
	*client.ServiceClient
}

type RegisterRequest struct {
	Email       string `json:"email"`
	Password    string `json:"password"`
	Username    string `json:"username"`
	DisplayName string `json:"displayName"`
	UserType    string `json:"userType"`
}

type LoginRequest struct {
	Email      string `json:"email"`
	Password   string `json:"password"`
	DeviceInfo string `json:"deviceInfo"`
}

type RefreshTokenRequest struct {
	Token string `json:"token"`
}

type Verify2FARequest struct {
	Code string `json:"code"`
}

type AuthResponse struct {
	AccessToken  string         `json:"accessToken"`
	RefreshToken string         `json:"refreshToken"`
	ExpiresAt    string         `json:"expiresAt"`
	User         UserProfileDTO `json:"user"`
}

type LoginResponse struct {
	Success        bool          `json:"success"`
	Requires2FA    bool          `json:"requires2FA"`
	AuthSessionID  *string       `json:"authSessionId,omitempty"`
	Authentication *AuthResponse `json:"authenticationResult,omitempty"`
}

type UserProfileDTO struct {
	ID          string `json:"id"`
	Email       string `json:"email"`
	Username    string `json:"username"`
	DisplayName string `json:"displayName"`
	UserType    string `json:"userType"`
	MFAEnabled  bool   `json:"mfaEnabled"`
	CreatedAt   string `json:"createdAt"`
}

type VerifyTokenResponse struct {
	Valid  bool   `json:"valid"`
	UserID string `json:"userId"`
	Email  string `json:"email"`
}

type UserProfileResponse struct {
	ID          string `json:"id"`
	Email       string `json:"email"`
	Username    string `json:"username"`
	DisplayName string `json:"displayName"`
}

type Enable2FAResponse struct {
	Secret      string   `json:"secret"`
	QrCodeURL   string   `json:"qrCodeUrl"`
	BackupCodes []string `json:"backupCodes"`
}

type SuccessResponse struct {
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

func NewClient(baseURL string, opts ...client.ClientOption) *AuthServiceClient {
	return &AuthServiceClient{
		ServiceClient: client.NewServiceClient(baseURL, opts...),
	}
}

func (c *AuthServiceClient) Register(ctx context.Context, req RegisterRequest) (*AuthResponse, error) {
	var result SuccessResponse
	if err := c.Post(ctx, "/api/v1/auth/register", req, &result); err != nil {
		return nil, fmt.Errorf("register: %w", err)
	}
	data, _ := result.Data.(map[string]interface{})

	authResp := &AuthResponse{}
	if data != nil {
		if accessToken, ok := data["accessToken"].(string); ok {
			authResp.AccessToken = accessToken
		}
		if refreshToken, ok := data["refreshToken"].(string); ok {
			authResp.RefreshToken = refreshToken
		}
		if expiresAt, ok := data["expiresAt"].(string); ok {
			authResp.ExpiresAt = expiresAt
		}
		if user, ok := data["user"].(map[string]interface{}); ok {
			authResp.User = mapToUserProfile(user)
		}
	}
	return authResp, nil
}

func (c *AuthServiceClient) Login(ctx context.Context, req LoginRequest) (*LoginResponse, error) {
	var result struct {
		Message string      `json:"message"`
		Data    interface{} `json:"data"`
	}
	if err := c.Post(ctx, "/api/v1/auth/login", req, &result); err != nil {
		return nil, fmt.Errorf("login: %w", err)
	}

	data, ok := result.Data.(map[string]interface{})
	if !ok {
		return &LoginResponse{Success: false}, nil
	}

	resp := &LoginResponse{
		Success:     true,
		Requires2FA: getBool(data, "requires2FA"),
	}

	if authData, ok := data["authenticationResult"].(map[string]interface{}); ok {
		resp.Authentication = &AuthResponse{
			AccessToken:  getString(authData, "accessToken"),
			RefreshToken: getString(authData, "refreshToken"),
			ExpiresAt:    getString(authData, "expiresAt"),
		}
		if userData, ok := authData["user"].(map[string]interface{}); ok {
			resp.Authentication.User = mapToUserProfile(userData)
		}
	}

	if sessionID, ok := data["authSessionId"].(string); ok {
		resp.AuthSessionID = &sessionID
	}

	return resp, nil
}

func (c *AuthServiceClient) RefreshToken(ctx context.Context, req RefreshTokenRequest) (*AuthResponse, error) {
	var result SuccessResponse
	if err := c.Post(ctx, "/api/v1/auth/refresh", req, &result); err != nil {
		return nil, fmt.Errorf("refresh token: %w", err)
	}

	data, _ := result.Data.(map[string]interface{})
	authResp := &AuthResponse{}
	if data != nil {
		authResp.AccessToken = getString(data, "accessToken")
		authResp.RefreshToken = getString(data, "refreshToken")
		authResp.ExpiresAt = getString(data, "expiresAt")
	}
	return authResp, nil
}

func (c *AuthServiceClient) VerifyToken(ctx context.Context, token string) (*VerifyTokenResponse, error) {
	var result SuccessResponse
	if err := c.Post(ctx, "/api/v1/auth/verify", map[string]string{"token": token}, &result); err != nil {
		return nil, fmt.Errorf("verify token: %w", err)
	}

	data, _ := result.Data.(map[string]interface{})
	return &VerifyTokenResponse{
		Valid:  data == nil || getBool(data, "valid"),
		UserID: getString(data, "userId"),
		Email:  getString(data, "email"),
	}, nil
}

func (c *AuthServiceClient) GetUserByID(ctx context.Context, userID string) (*UserProfileResponse, error) {
	var result SuccessResponse
	if err := c.Get(ctx, fmt.Sprintf("/api/v1/users/%s", userID), &result); err != nil {
		return nil, fmt.Errorf("get user by id: %w", err)
	}

	data, _ := result.Data.(map[string]interface{})
	if data == nil {
		return nil, fmt.Errorf("user not found: %s", userID)
	}

	return &UserProfileResponse{
		ID:          getString(data, "id"),
		Email:       getString(data, "email"),
		Username:    getString(data, "username"),
		DisplayName: getString(data, "displayName"),
	}, nil
}

func mapToUserProfile(data map[string]interface{}) UserProfileDTO {
	return UserProfileDTO{
		ID:          getString(data, "id"),
		Email:       getString(data, "email"),
		Username:    getString(data, "username"),
		DisplayName: getString(data, "displayName"),
		UserType:    getString(data, "userType"),
		MFAEnabled:  getBool(data, "mfaEnabled"),
		CreatedAt:   getString(data, "createdAt"),
	}
}

func getString(data map[string]interface{}, key string) string {
	if v, ok := data[key].(string); ok {
		return v
	}
	return ""
}

func getBool(data map[string]interface{}, key string) bool {
	if v, ok := data[key].(bool); ok {
		return v
	}
	return false
}
