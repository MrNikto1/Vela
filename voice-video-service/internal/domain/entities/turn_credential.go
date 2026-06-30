package entities

import "time"

type TURNCredential struct {
	ID         string
	UserID     string
	Username   string
	Credential string
	Realm      string
	URLs       []string
	TTLSec     int32
	ExpiresAt  time.Time
	CreatedAt  time.Time
}

func NewTURNCredential(userID, username, credential, realm string, urls []string, ttlSec int32) *TURNCredential {
	return &TURNCredential{
		UserID:     userID,
		Username:   username,
		Credential: credential,
		Realm:      realm,
		URLs:       urls,
		TTLSec:     ttlSec,
		ExpiresAt:  time.Now().UTC().Add(time.Duration(ttlSec) * time.Second),
		CreatedAt:  time.Now().UTC(),
	}
}

func (c *TURNCredential) IsExpired() bool {
	return time.Now().UTC().After(c.ExpiresAt)
}
