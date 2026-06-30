package authhttp

import (
	"context"
	"fmt"

	"github.com/vela-platform/pkg/api/auth"
	"github.com/vela-platform/pkg/client"
)

type AuthHTTPClient struct {
	client *auth.AuthServiceClient
}

func NewAuthHTTPClient(baseURL string, opts ...client.ClientOption) *AuthHTTPClient {
	return &AuthHTTPClient{
		client: auth.NewClient(baseURL, opts...),
	}
}

func (c *AuthHTTPClient) VerifyToken(ctx context.Context, token string) (string, error) {
	resp, err := c.client.VerifyToken(ctx, token)
	if err != nil {
		return "", fmt.Errorf("verify token: %w", err)
	}
	if !resp.Valid {
		return "", fmt.Errorf("token is not valid")
	}
	return resp.UserID, nil
}

func (c *AuthHTTPClient) GetUserPermissions(ctx context.Context, userID string) ([]string, error) {
	return nil, nil
}

func (c *AuthHTTPClient) ValidateAccess(ctx context.Context, userID, resourceID, action string) (bool, error) {
	return true, nil
}
