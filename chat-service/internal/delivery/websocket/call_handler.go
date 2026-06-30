package websocket

import (
	"encoding/json"
	"time"
)

// Call event constants (client-sent).
const (
	WSEventCallStart        = "call.start"
	WSEventCallOffer        = "call.offer"
	WSEventCallAnswer       = "call.answer"
	WSEventCallICECandidate = "call.ice-candidate"
	WSEventCallHangup       = "call.hangup"
)

// Call event constants (server-sent).
const (
	WSEventCallIncoming = "call.incoming"
	WSEventCallEnded    = "call.ended"
)

// Call status constants.
const (
	CallStatusInitiated = "initiated"
	CallStatusActive    = "active"
	CallStatusEnded     = "ended"
)

// WSCallStartPayload represents the payload for call.start.
type WSCallStartPayload struct {
	ChatID       string `json:"chat_id"`
	TargetUserID string `json:"target_user_id"`
}

// WSCallOfferPayload represents the payload for call.offer.
type WSCallOfferPayload struct {
	ChatID       string `json:"chat_id"`
	TargetUserID string `json:"target_user_id"`
	SDP          string `json:"sdp"`
}

// WSCallAnswerPayload represents the payload for call.answer.
type WSCallAnswerPayload struct {
	ChatID       string `json:"chat_id"`
	TargetUserID string `json:"target_user_id"`
	SDP          string `json:"sdp"`
}

// WSCallICECandidatePayload represents the payload for call.ice-candidate.
type WSCallICECandidatePayload struct {
	ChatID        string `json:"chat_id"`
	TargetUserID  string `json:"target_user_id"`
	Candidate     string `json:"candidate"`
	SDPMLineIndex *int   `json:"sdp_m_line_index,omitempty"`
}

// WSCallHangupPayload represents the payload for call.hangup.
type WSCallHangupPayload struct {
	ChatID string `json:"chat_id"`
}

// CallState represents the persisted state of a call.
type CallState struct {
	ChatID    string `json:"chat_id"`
	CallerID  string `json:"caller_id"`
	CalleeID  string `json:"callee_id"`
	Status    string `json:"status"`
	CreatedAt int64  `json:"created_at"`
}

// CallRepository defines the interface for call state persistence.
type CallRepository interface {
	SetCallState(chatID string, state []byte, ttl time.Duration) error
	GetCallState(chatID string) ([]byte, error)
	DeleteCallState(chatID string) error
}

func (h *WSEventHandler) handleCallStart(client *Client, payload json.RawMessage) {
	if client.GetUserID() == "" {
		h.sendError(client, "UNAUTHORIZED", "authentication required")
		return
	}

	var req WSCallStartPayload
	if err := json.Unmarshal(payload, &req); err != nil {
		h.sendError(client, "INVALID_PAYLOAD", "failed to parse call.start payload")
		return
	}

	if req.ChatID == "" || req.TargetUserID == "" {
		h.sendError(client, "VALIDATION_ERROR", "chat_id and target_user_id are required")
		return
	}

	if h.callRepo == nil {
		h.sendError(client, "CALL_REPO_NOT_CONFIGURED", "call repository is not configured")
		return
	}

	state := CallState{
		ChatID:    req.ChatID,
		CallerID:  client.GetUserID(),
		CalleeID:  req.TargetUserID,
		Status:    CallStatusInitiated,
		CreatedAt: time.Now().Unix(),
	}

	stateData, err := json.Marshal(state)
	if err != nil {
		h.logger.Error("Failed to marshal call state", "error", err)
		h.sendError(client, "INTERNAL_ERROR", "failed to create call")
		return
	}

	if err := h.callRepo.SetCallState(req.ChatID, stateData, 60*time.Second); err != nil {
		h.logger.Error("Failed to store call state", "error", err)
		h.sendError(client, "REDIS_ERROR", "failed to store call state")
		return
	}

	h.sendAck(client, WSEventCallStart, map[string]interface{}{
		"chat_id": req.ChatID,
		"status":  CallStatusInitiated,
	})

	clients := h.hub.GetChatClients(req.ChatID)
	response := WSResponse{
		Event: WSEventCallIncoming,
		Payload: map[string]interface{}{
			"chat_id":   req.ChatID,
			"caller_id": client.GetUserID(),
		},
	}
	h.broadcastToClients(clients, response, req.TargetUserID)
}

func (h *WSEventHandler) handleCallOffer(client *Client, payload json.RawMessage) {
	if client.GetUserID() == "" {
		h.sendError(client, "UNAUTHORIZED", "authentication required")
		return
	}

	var req WSCallOfferPayload
	if err := json.Unmarshal(payload, &req); err != nil {
		h.sendError(client, "INVALID_PAYLOAD", "failed to parse call.offer payload")
		return
	}

	if req.ChatID == "" || req.TargetUserID == "" || req.SDP == "" {
		h.sendError(client, "VALIDATION_ERROR", "chat_id, target_user_id, and sdp are required")
		return
	}

	if h.callRepo != nil {
		if data, err := h.callRepo.GetCallState(req.ChatID); err == nil && data != nil {
			var state CallState
			if err := json.Unmarshal(data, &state); err == nil {
				state.Status = CallStatusActive
				if updated, err := json.Marshal(state); err == nil {
					_ = h.callRepo.SetCallState(req.ChatID, updated, 5*time.Minute)
				}
			}
		}
	}

	clients := h.hub.GetChatClients(req.ChatID)
	response := WSResponse{
		Event: WSEventCallOffer,
		Payload: map[string]interface{}{
			"chat_id":   req.ChatID,
			"sender_id": client.GetUserID(),
			"sdp":       req.SDP,
		},
	}
	h.broadcastToClients(clients, response, req.TargetUserID)

	h.sendAck(client, WSEventCallOffer, map[string]string{"chat_id": req.ChatID})
}

func (h *WSEventHandler) handleCallAnswer(client *Client, payload json.RawMessage) {
	if client.GetUserID() == "" {
		h.sendError(client, "UNAUTHORIZED", "authentication required")
		return
	}

	var req WSCallAnswerPayload
	if err := json.Unmarshal(payload, &req); err != nil {
		h.sendError(client, "INVALID_PAYLOAD", "failed to parse call.answer payload")
		return
	}

	if req.ChatID == "" || req.TargetUserID == "" || req.SDP == "" {
		h.sendError(client, "VALIDATION_ERROR", "chat_id, target_user_id, and sdp are required")
		return
	}

	clients := h.hub.GetChatClients(req.ChatID)
	response := WSResponse{
		Event: WSEventCallAnswer,
		Payload: map[string]interface{}{
			"chat_id":   req.ChatID,
			"sender_id": client.GetUserID(),
			"sdp":       req.SDP,
		},
	}
	h.broadcastToClients(clients, response, req.TargetUserID)

	h.sendAck(client, WSEventCallAnswer, map[string]string{"chat_id": req.ChatID})
}

func (h *WSEventHandler) handleCallICECandidate(client *Client, payload json.RawMessage) {
	if client.GetUserID() == "" {
		h.sendError(client, "UNAUTHORIZED", "authentication required")
		return
	}

	var req WSCallICECandidatePayload
	if err := json.Unmarshal(payload, &req); err != nil {
		h.sendError(client, "INVALID_PAYLOAD", "failed to parse call.ice-candidate payload")
		return
	}

	if req.ChatID == "" || req.TargetUserID == "" || req.Candidate == "" {
		h.sendError(client, "VALIDATION_ERROR", "chat_id, target_user_id, and candidate are required")
		return
	}

	clients := h.hub.GetChatClients(req.ChatID)
	response := WSResponse{
		Event: WSEventCallICECandidate,
		Payload: map[string]interface{}{
			"chat_id":          req.ChatID,
			"sender_id":        client.GetUserID(),
			"candidate":        req.Candidate,
			"sdp_m_line_index": req.SDPMLineIndex,
		},
	}
	h.broadcastToClients(clients, response, req.TargetUserID)

	h.sendAck(client, WSEventCallICECandidate, map[string]string{"chat_id": req.ChatID})
}

func (h *WSEventHandler) handleCallHangup(client *Client, payload json.RawMessage) {
	if client.GetUserID() == "" {
		h.sendError(client, "UNAUTHORIZED", "authentication required")
		return
	}

	var req WSCallHangupPayload
	if err := json.Unmarshal(payload, &req); err != nil {
		h.sendError(client, "INVALID_PAYLOAD", "failed to parse call.hangup payload")
		return
	}

	if req.ChatID == "" {
		h.sendError(client, "VALIDATION_ERROR", "chat_id is required")
		return
	}

	if h.callRepo != nil {
		_ = h.callRepo.DeleteCallState(req.ChatID)
	}

	clients := h.hub.GetChatClients(req.ChatID)
	response := WSResponse{
		Event: WSEventCallEnded,
		Payload: map[string]interface{}{
			"chat_id":  req.ChatID,
			"ended_by": client.GetUserID(),
		},
	}

	data, err := json.Marshal(response)
	if err != nil {
		h.logger.Error("Failed to marshal call.ended", "error", err)
		return
	}

	for _, c := range clients {
		_ = c.Send(data)
	}

	h.sendAck(client, WSEventCallHangup, map[string]string{"chat_id": req.ChatID})
}
