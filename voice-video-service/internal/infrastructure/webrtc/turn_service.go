package webrtc

import (
	"context"
	"crypto/hmac"
	"crypto/sha1"
	"encoding/base64"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/vela-platform/voice-video-service/internal/domain/entities"
	"github.com/vela-platform/voice-video-service/internal/domain/services"
	"github.com/vela-platform/voice-video-service/internal/infrastructure/config"
)

type turnService struct {
	cfg config.TURNConfig
}

func NewTURNService(cfg config.TURNConfig) services.TURNService {
	return &turnService{cfg: cfg}
}

func (s *turnService) GenerateCredentials(ctx context.Context, userID string) (*entities.TURNCredential, error) {
	timestamp := time.Now().Unix()
	username := fmt.Sprintf("%d:%s", timestamp, userID)

	mac := hmac.New(sha1.New, []byte(s.cfg.Secret))
	mac.Write([]byte(username))
	credential := base64.StdEncoding.EncodeToString(mac.Sum(nil))

	cred := entities.NewTURNCredential(
		userID,
		username,
		credential,
		s.cfg.Realm,
		s.cfg.ServerURLs,
		s.cfg.TTLSec,
	)
	cred.ID = uuid.New().String()

	return cred, nil
}

func (s *turnService) ValidateCredentials(ctx context.Context, username, credential string) (bool, error) {
	mac := hmac.New(sha1.New, []byte(s.cfg.Secret))
	mac.Write([]byte(username))
	expected := base64.StdEncoding.EncodeToString(mac.Sum(nil))
	return hmac.Equal([]byte(credential), []byte(expected)), nil
}
