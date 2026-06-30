package authclient

import (
	"context"
	"fmt"

	"github.com/vela-platform/pkg/api/auth"
	"github.com/vela-platform/pkg/client"
)

type AuthClient struct {
	client *auth.AuthServiceClient
}

func NewAuthClient(baseURL string, opts ...client.ClientOption) *AuthClient {
	return &AuthClient{
		client: auth.NewClient(baseURL, opts...),
	}
}

func (c *AuthClient) VerifyToken(ctx context.Context, token string) (string, error) {
	resp, err := c.client.VerifyToken(ctx, token)
	if err != nil {
		return "", fmt.Errorf("verify token: %w", err)
	}
	if !resp.Valid {
		return "", fmt.Errorf("token is not valid")
	}
	return resp.UserID, nil
}
