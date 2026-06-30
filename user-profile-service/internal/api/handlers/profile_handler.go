package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"github.com/vela-platform/user-profile-service/internal/api/requests"
	"github.com/vela-platform/user-profile-service/internal/api/responses"
	"github.com/vela-platform/user-profile-service/internal/domain/entities"
	"github.com/vela-platform/user-profile-service/internal/domain/interfaces"
)

type ProfileHandler struct {
	profileRepo interfaces.UserProfileRepository
}

func NewProfileHandler(profileRepo interfaces.UserProfileRepository) *ProfileHandler {
	return &ProfileHandler{profileRepo: profileRepo}
}

func (h *ProfileHandler) GetMe(w http.ResponseWriter, r *http.Request) {
	userID := UserIDFromContext(r.Context())
	profile, err := h.profileRepo.GetByID(r.Context(), userID)
	if err != nil {
		WriteError(w, http.StatusNotFound, "Profile not found", "PROFILE_001")
		return
	}
	writeJSON(w, http.StatusOK, responses.SuccessResponse{Data: responses.ToProfileDTO(profile)})
}

func (h *ProfileHandler) UpdateMe(w http.ResponseWriter, r *http.Request) {
	userID := UserIDFromContext(r.Context())
	var req requests.UpdateProfileRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		WriteError(w, http.StatusBadRequest, "Invalid request body", "PROFILE_400")
		return
	}
	profile, err := h.profileRepo.GetByID(r.Context(), userID)
	if err != nil {
		WriteError(w, http.StatusNotFound, "Profile not found", "PROFILE_001")
		return
	}
	if req.DisplayName != "" {
		profile.DisplayName = req.DisplayName
	}
	if req.Bio != "" {
		profile.Bio = req.Bio
	}
	if req.Language != "" {
		profile.Language = req.Language
	}
	if req.Timezone != "" {
		profile.Timezone = req.Timezone
	}
	if req.Theme != "" {
		profile.Theme = req.Theme
	}
	profile.UpdatedAt = profile.CreatedAt // recalculated
	if err := h.profileRepo.Update(r.Context(), profile); err != nil {
		WriteError(w, http.StatusInternalServerError, "Failed to update profile", "PROFILE_500")
		return
	}
	writeJSON(w, http.StatusOK, responses.SuccessResponse{
		Message: "profile updated",
		Data:    responses.ToProfileDTO(profile),
	})
}

func (h *ProfileHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	profile, err := h.profileRepo.GetByID(r.Context(), id)
	if err != nil {
		WriteError(w, http.StatusNotFound, "Profile not found", "PROFILE_001")
		return
	}
	writeJSON(w, http.StatusOK, responses.SuccessResponse{Data: responses.ToProfileDTO(profile)})
}

func (h *ProfileHandler) Search(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query().Get("q")
	if query == "" {
		WriteError(w, http.StatusBadRequest, "Query parameter q is required", "PROFILE_400")
		return
	}
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit < 1 || limit > 100 {
		limit = 20
	}
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	if offset < 0 {
		offset = 0
	}
	profiles, err := h.profileRepo.Search(r.Context(), query, limit, offset)
	if err != nil {
		WriteError(w, http.StatusInternalServerError, "Search failed", "PROFILE_500")
		return
	}
	items := make([]responses.ProfileDTO, len(profiles))
	for i, p := range profiles {
		items[i] = responses.ToProfileDTO(p)
	}
	writeJSON(w, http.StatusOK, responses.SuccessResponse{
		Data: map[string]interface{}{
			"items":  items,
			"limit":  limit,
			"offset": offset,
		},
	})
}

func (h *ProfileHandler) UpdateStatus(w http.ResponseWriter, r *http.Request) {
	userID := UserIDFromContext(r.Context())
	var req requests.UpdateStatusRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		WriteError(w, http.StatusBadRequest, "Invalid request body", "PROFILE_400")
		return
	}
	profile, err := h.profileRepo.GetByID(r.Context(), userID)
	if err != nil {
		WriteError(w, http.StatusNotFound, "Profile not found", "PROFILE_001")
		return
	}
	profile.SetOnlineStatus(entities.UserStatus(req.Status))
	if err := h.profileRepo.Update(r.Context(), profile); err != nil {
		WriteError(w, http.StatusInternalServerError, "Failed to update status", "PROFILE_500")
		return
	}
	writeJSON(w, http.StatusOK, responses.SuccessResponse{Message: "status updated"})
}
