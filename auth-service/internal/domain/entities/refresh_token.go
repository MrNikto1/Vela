package entities

import "time"

type RefreshToken struct {
	ID            string
	UserID        string
	Token         string
	ExpiresAt     time.Time
	CreatedAt     time.Time
	RevokedAt     *time.Time
	RevokedReason *string
	IsRevoked     bool
	DeviceType    *string
	IPAddress     *string
}

func NewRefreshToken(userID, token string, expiresAt time.Time, deviceType, platform *string, createdAt time.Time) *RefreshToken {
	return &RefreshToken{
		UserID:    userID,
		Token:     token,
		ExpiresAt: expiresAt,
		CreatedAt: createdAt,
		IsRevoked: false,
		DeviceType: deviceType,
		IPAddress: platform,
	}
}

func (rt *RefreshToken) Revoke(reason *string) {
	rt.IsRevoked = true
	rt.RevokedReason = reason
	now := time.Now().UTC()
	rt.RevokedAt = &now
}

func (rt *RefreshToken) IsActive() bool {
	return !rt.IsRevoked && time.Now().UTC().Before(rt.ExpiresAt)
}

func (rt *RefreshToken) IsExpired() bool {
	return time.Now().UTC().After(rt.ExpiresAt)
}
