package webrtc

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"github.com/vela-platform/voice-video-service/internal/domain/services"
)

type signalingService struct {
	cache services.CacheService
}

func NewSignalingService(cache services.CacheService) services.SignalingService {
	return &signalingService{cache: cache}
}

func (s *signalingService) SendOffer(ctx context.Context, callID string, fromUserID string, sdp string) error {
	key := "signal:" + callID + ":" + fromUserID
	payload := map[string]interface{}{
		"type":   "offer",
		"from":   fromUserID,
		"sdp":    sdp,
		"sentAt": time.Now().UTC(),
	}
	data, _ := json.Marshal(payload)
	log.Printf("[Signaling] Offer from %s in call %s", fromUserID, callID)
	return s.cache.Set(ctx, key, string(data), 30)
}

func (s *signalingService) SendAnswer(ctx context.Context, callID string, fromUserID string, sdp string) error {
	key := "signal:" + callID + ":" + fromUserID
	payload := map[string]interface{}{
		"type":   "answer",
		"from":   fromUserID,
		"sdp":    sdp,
		"sentAt": time.Now().UTC(),
	}
	data, _ := json.Marshal(payload)
	log.Printf("[Signaling] Answer from %s in call %s", fromUserID, callID)
	return s.cache.Set(ctx, key, string(data), 30)
}

func (s *signalingService) SendICECandidate(ctx context.Context, callID string, fromUserID string, candidate string) error {
	key := "signal:" + callID + ":" + fromUserID
	payload := map[string]interface{}{
		"type":      "ice_candidate",
		"from":      fromUserID,
		"candidate": candidate,
		"sentAt":    time.Now().UTC(),
	}
	data, _ := json.Marshal(payload)
	return s.cache.Set(ctx, key, string(data), 30)
}

func (s *signalingService) BroadcastToCall(ctx context.Context, callID string, eventType string, payload interface{}) error {
	data, _ := json.Marshal(payload)
	key := "broadcast:" + callID + ":" + eventType
	log.Printf("[Signaling] Broadcasting %s to call %s: %s", eventType, callID, string(data))
	return s.cache.Set(ctx, key, string(data), 10)
}


