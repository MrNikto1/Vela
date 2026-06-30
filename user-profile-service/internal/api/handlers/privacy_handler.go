package handlers

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/vela-platform/user-profile-service/internal/api/requests"
	"github.com/vela-platform/user-profile-service/internal/api/responses"
	"github.com/vela-platform/user-profile-service/internal/domain/entities"
	"github.com/vela-platform/user-profile-service/internal/domain/interfaces"
)

type PrivacyHandler struct {
	privacyRepo interfaces.PrivacySettingsRepository
}

func NewPrivacyHandler(privacyRepo interfaces.PrivacySettingsRepository) *PrivacyHandler {
	return &PrivacyHandler{privacyRepo: privacyRepo}
}

func (h *PrivacyHandler) GetSettings(w http.ResponseWriter, r *http.Request) {
	userID := UserIDFromContext(r.Context())
	settings, err := h.privacyRepo.GetByUserID(r.Context(), userID)
	if err != nil {
		settings = entities.NewPrivacySettings(userID)
	}
	writeJSON(w, http.StatusOK, responses.SuccessResponse{Data: responses.ToPrivacySettingsDTO(settings)})
}

func (h *PrivacyHandler) UpdateSettings(w http.ResponseWriter, r *http.Request) {
	userID := UserIDFromContext(r.Context())
	var req requests.UpdatePrivacySettingsRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		WriteError(w, http.StatusBadRequest, "Invalid request body", "PROFILE_400")
		return
	}
	settings, err := h.privacyRepo.GetByUserID(r.Context(), userID)
	if err != nil {
		settings = entities.NewPrivacySettings(userID)
	}
	if req.ShowOnlineStatus != nil {
		settings.ShowOnlineStatus = *req.ShowOnlineStatus
	}
	if req.ShowLastSeen != nil {
		settings.ShowLastSeen = *req.ShowLastSeen
	}
	if req.AllowFriendRequests != nil {
		settings.AllowFriendRequests = *req.AllowFriendRequests
	}
	if req.ShowInSearch != nil {
		settings.ShowInSearch = *req.ShowInSearch
	}
	settings.UpdatedAt = time.Now().UTC()
	if err := h.privacyRepo.Upsert(r.Context(), settings); err != nil {
		WriteError(w, http.StatusInternalServerError, "Failed to update privacy settings", "PROFILE_500")
		return
	}
	writeJSON(w, http.StatusOK, responses.SuccessResponse{
		Message: "privacy settings updated",
		Data:    responses.ToPrivacySettingsDTO(settings),
	})
}
