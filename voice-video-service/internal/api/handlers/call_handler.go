package handlers

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/vela-platform/voice-video-service/internal/api/requests"
	"github.com/vela-platform/voice-video-service/internal/api/responses"
	"github.com/vela-platform/voice-video-service/internal/domain/entities"
	"github.com/vela-platform/voice-video-service/internal/domain/interfaces"
	"github.com/vela-platform/voice-video-service/internal/domain/services"
)

type CallHandler struct {
	callRepo        interfaces.CallRepository
	participantRepo interfaces.ParticipantRepository
	turnRepo        interfaces.TURNRepository
	turnSvc         services.TURNService
	signalSvc       services.SignalingService
	uow             interfaces.UnitOfWork
	cache           services.CacheService
}

func NewCallHandler(
	callRepo interfaces.CallRepository,
	participantRepo interfaces.ParticipantRepository,
	turnRepo interfaces.TURNRepository,
	turnSvc services.TURNService,
	signalSvc services.SignalingService,
	uow interfaces.UnitOfWork,
	cache services.CacheService,
) *CallHandler {
	return &CallHandler{
		callRepo:        callRepo,
		participantRepo: participantRepo,
		turnRepo:        turnRepo,
		turnSvc:         turnSvc,
		signalSvc:       signalSvc,
		uow:             uow,
		cache:           cache,
	}
}

func (h *CallHandler) GetActiveCall(w http.ResponseWriter, r *http.Request) {
	channelID := chi.URLParam(r, "channelId")

	call, err := h.callRepo.GetActiveByChannelID(r.Context(), channelID)
	if err != nil {
		writeJSON(w, http.StatusOK, responses.SuccessResponse{
			Data: map[string]interface{}{"active": false},
		})
		return
	}

	participants, err := h.participantRepo.ListByCallID(r.Context(), call.ID)
	if err != nil {
		participants = []*entities.CallParticipant{}
	}

	writeJSON(w, http.StatusOK, responses.SuccessResponse{
		Data: map[string]interface{}{
			"active":       true,
			"call":         responses.ToCallDTO(call),
			"participants": responses.ToParticipantDTOs(participants),
		},
	})
}

func (h *CallHandler) Create(w http.ResponseWriter, r *http.Request) {
	userID := UserIDFromContext(r.Context())

	var req requests.CreateCallRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		WriteError(w, http.StatusBadRequest, "Invalid request body", "VOICE_400")
		return
	}

	roomID := "room_" + uuid.New().String()[:8]

	call := entities.NewCall(roomID, entities.CallType(req.CallType), userID)
	if req.ChatID != nil {
		call.ChatID = req.ChatID
	}
	if req.QualityMode != "" {
		call.QualityMode = entities.QualityMode(req.QualityMode)
	}
	if req.MaxParticipants > 0 {
		call.MaxParticipants = req.MaxParticipants
	}

	if err := h.uow.Begin(r.Context()); err != nil {
		WriteError(w, http.StatusInternalServerError, "Transaction error", "VOICE_500")
		return
	}

	if err := h.callRepo.Create(r.Context(), call); err != nil {
		h.uow.Rollback(r.Context())
		WriteError(w, http.StatusInternalServerError, "Failed to create call", "VOICE_500")
		return
	}

	participant := entities.NewCallParticipant(call.ID, userID, entities.RoleHost)
	if err := h.participantRepo.Create(r.Context(), participant); err != nil {
		h.uow.Rollback(r.Context())
		WriteError(w, http.StatusInternalServerError, "Failed to add participant", "VOICE_500")
		return
	}

	call.Start()
	if err := h.callRepo.Update(r.Context(), call); err != nil {
		h.uow.Rollback(r.Context())
		WriteError(w, http.StatusInternalServerError, "Failed to start call", "VOICE_500")
		return
	}

	if err := h.uow.Commit(r.Context()); err != nil {
		WriteError(w, http.StatusInternalServerError, "Transaction error", "VOICE_500")
		return
	}

	writeJSON(w, http.StatusCreated, responses.SuccessResponse{
		Message: "call created",
		Data:    responses.ToCallDTO(call),
	})
}

func (h *CallHandler) Join(w http.ResponseWriter, r *http.Request) {
	userID := UserIDFromContext(r.Context())
	callID := chi.URLParam(r, "callId")

	call, err := h.callRepo.GetByID(r.Context(), callID)
	if err != nil {
		WriteError(w, http.StatusNotFound, "Call not found", "VOICE_001")
		return
	}

	if !call.IsActive() {
		WriteError(w, http.StatusConflict, "Call is not active", "VOICE_002")
		return
	}

	existing, _ := h.participantRepo.GetByCallAndUser(r.Context(), callID, userID)
	if existing != nil {
		WriteError(w, http.StatusConflict, "Already in call", "VOICE_004")
		return
	}

	count, err := h.participantRepo.CountByCallID(r.Context(), callID)
	if err == nil && count >= int(call.MaxParticipants) {
		WriteError(w, http.StatusConflict, "Call is full", "VOICE_005")
		return
	}

	participant := entities.NewCallParticipant(callID, userID, entities.RoleParticipant)
	if err := h.participantRepo.Create(r.Context(), participant); err != nil {
		WriteError(w, http.StatusInternalServerError, "Failed to join call", "VOICE_500")
		return
	}

	h.signalSvc.BroadcastToCall(r.Context(), callID, "participant_joined", map[string]string{
		"userId": userID,
	})

	turnCred, _ := h.turnRepo.GetByUserID(r.Context(), userID)

	writeJSON(w, http.StatusOK, responses.SuccessResponse{
		Message: "joined call",
		Data: map[string]interface{}{
			"participant": responses.ToParticipantDTO(participant),
			"turn":        responses.ToTURNDTO(turnCred),
		},
	})
}

func (h *CallHandler) Leave(w http.ResponseWriter, r *http.Request) {
	userID := UserIDFromContext(r.Context())
	callID := chi.URLParam(r, "callId")

	participant, err := h.participantRepo.GetByCallAndUser(r.Context(), callID, userID)
	if err != nil {
		WriteError(w, http.StatusNotFound, "Not in call", "VOICE_003")
		return
	}

	participant.Leave()
	if err := h.participantRepo.Update(r.Context(), participant); err != nil {
		WriteError(w, http.StatusInternalServerError, "Failed to leave call", "VOICE_500")
		return
	}

	h.signalSvc.BroadcastToCall(r.Context(), callID, "participant_left", map[string]string{
		"userId": userID,
	})

	writeJSON(w, http.StatusOK, responses.SuccessResponse{Message: "left call"})
}

func (h *CallHandler) End(w http.ResponseWriter, r *http.Request) {
	userID := UserIDFromContext(r.Context())
	callID := chi.URLParam(r, "callId")

	call, err := h.callRepo.GetByID(r.Context(), callID)
	if err != nil {
		WriteError(w, http.StatusNotFound, "Call not found", "VOICE_001")
		return
	}

	if call.InitiatorID != userID {
		WriteError(w, http.StatusForbidden, "Only the initiator can end the call", "VOICE_403")
		return
	}

	call.End()
	if err := h.callRepo.Update(r.Context(), call); err != nil {
		WriteError(w, http.StatusInternalServerError, "Failed to end call", "VOICE_500")
		return
	}

	h.signalSvc.BroadcastToCall(r.Context(), callID, "call_ended", map[string]interface{}{
		"durationSec": call.DurationSec,
	})

	writeJSON(w, http.StatusOK, responses.SuccessResponse{
		Message: "call ended",
		Data:    map[string]int32{"durationSec": call.DurationSec},
	})
}

func (h *CallHandler) ToggleAudio(w http.ResponseWriter, r *http.Request) {
	userID := UserIDFromContext(r.Context())
	callID := chi.URLParam(r, "callId")

	participant, err := h.participantRepo.GetByCallAndUser(r.Context(), callID, userID)
	if err != nil {
		WriteError(w, http.StatusNotFound, "Not in call", "VOICE_003")
		return
	}

	participant.ToggleAudio()
	if err := h.participantRepo.UpdateAudio(r.Context(), callID, userID, participant.AudioEnabled); err != nil {
		WriteError(w, http.StatusInternalServerError, "Failed to toggle audio", "VOICE_500")
		return
	}

	writeJSON(w, http.StatusOK, responses.SuccessResponse{
		Data: map[string]bool{"audioEnabled": participant.AudioEnabled},
	})
}

func (h *CallHandler) ToggleVideo(w http.ResponseWriter, r *http.Request) {
	userID := UserIDFromContext(r.Context())
	callID := chi.URLParam(r, "callId")

	participant, err := h.participantRepo.GetByCallAndUser(r.Context(), callID, userID)
	if err != nil {
		WriteError(w, http.StatusNotFound, "Not in call", "VOICE_003")
		return
	}

	participant.ToggleVideo()
	if err := h.participantRepo.UpdateVideo(r.Context(), callID, userID, participant.VideoEnabled); err != nil {
		WriteError(w, http.StatusInternalServerError, "Failed to toggle video", "VOICE_500")
		return
	}

	writeJSON(w, http.StatusOK, responses.SuccessResponse{
		Data: map[string]bool{"videoEnabled": participant.VideoEnabled},
	})
}

func (h *CallHandler) ToggleScreenShare(w http.ResponseWriter, r *http.Request) {
	userID := UserIDFromContext(r.Context())
	callID := chi.URLParam(r, "callId")

	participant, err := h.participantRepo.GetByCallAndUser(r.Context(), callID, userID)
	if err != nil {
		WriteError(w, http.StatusNotFound, "Not in call", "VOICE_003")
		return
	}

	participant.ToggleScreenShare()
	if err := h.participantRepo.UpdateScreenShare(r.Context(), callID, userID, participant.ScreenShared); err != nil {
		WriteError(w, http.StatusInternalServerError, "Failed to toggle screen share", "VOICE_500")
		return
	}

	h.signalSvc.BroadcastToCall(r.Context(), callID, "screen_share_toggle", map[string]interface{}{
		"userId":  userID,
		"enabled": participant.ScreenShared,
	})

	writeJSON(w, http.StatusOK, responses.SuccessResponse{
		Data: map[string]bool{"screenShared": participant.ScreenShared},
	})
}



func (h *CallHandler) GetTURNCredentials(w http.ResponseWriter, r *http.Request) {
	userID := UserIDFromContext(r.Context())

	cred, err := h.turnRepo.GetByUserID(r.Context(), userID)
	if err == nil && !cred.IsExpired() {
		writeJSON(w, http.StatusOK, responses.SuccessResponse{
			Data: responses.ToTURNDTO(cred),
		})
		return
	}

	cred, err = h.turnSvc.GenerateCredentials(r.Context(), userID)
	if err != nil {
		log.Printf("Failed to generate TURN credentials: %v", err)
		WriteError(w, http.StatusInternalServerError, "Failed to generate TURN credentials", "VOICE_500")
		return
	}

	if err := h.turnRepo.Create(r.Context(), cred); err != nil {
		log.Printf("Failed to store TURN credentials: %v", err)
	}

	writeJSON(w, http.StatusOK, responses.SuccessResponse{
		Data: responses.ToTURNDTO(cred),
	})
}



func (h *CallHandler) Signal(w http.ResponseWriter, r *http.Request) {
	userID := UserIDFromContext(r.Context())
	callID := chi.URLParam(r, "callId")

	var req requests.SignalRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		WriteError(w, http.StatusBadRequest, "Invalid signal data", "VOICE_400")
		return
	}

	switch req.Type {
	case "offer":
		h.signalSvc.SendOffer(r.Context(), callID, userID, req.SDP)
	case "answer":
		h.signalSvc.SendAnswer(r.Context(), callID, userID, req.SDP)
	case "ice_candidate":
		h.signalSvc.SendICECandidate(r.Context(), callID, userID, req.Candidate)
	default:
		WriteError(w, http.StatusBadRequest, "Unknown signal type", "VOICE_400")
		return
	}

	writeJSON(w, http.StatusOK, responses.SuccessResponse{Message: "signal sent"})
}
