package auth

import (
	"context"
	"fmt"

	"github.com/golang-jwt/jwt/v5"
)

type Result struct {
	UserID string
	Email  string
}

type Verifier interface {
	VerifyToken(ctx context.Context, token string) (*Result, error)
}

type LocalVerifier struct {
	jwtSecret string
}

func NewLocalVerifier(jwtSecret string) *LocalVerifier {
	return &LocalVerifier{jwtSecret: jwtSecret}
}

func (v *LocalVerifier) VerifyToken(ctx context.Context, token string) (*Result, error) {
	parsed, err := jwt.Parse(token, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, jwt.ErrSignatureInvalid
		}
		return []byte(v.jwtSecret), nil
	})
	if err != nil {
		return nil, fmt.Errorf("local verify: %w", err)
	}

	claims, ok := parsed.Claims.(jwt.MapClaims)
	if !ok || !parsed.Valid {
		return nil, jwt.ErrSignatureInvalid
	}

	sub, _ := claims.GetSubject()
	email, _ := claims["email"].(string)

	return &Result{UserID: sub, Email: email}, nil
}
