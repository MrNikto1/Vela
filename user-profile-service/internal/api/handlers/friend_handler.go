package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/vela-platform/user-profile-service/internal/api/requests"
	"github.com/vela-platform/user-profile-service/internal/api/responses"
	"github.com/vela-platform/user-profile-service/internal/domain/entities"
	domainErrors "github.com/vela-platform/user-profile-service/internal/domain/errors"
	"github.com/vela-platform/user-profile-service/internal/domain/interfaces"
)

type FriendHandler struct {
	friendRepo interfaces.FriendRepository
}

func NewFriendHandler(friendRepo interfaces.FriendRepository) *FriendHandler {
	return &FriendHandler{friendRepo: friendRepo}
}

func (h *FriendHandler) List(w http.ResponseWriter, r *http.Request) {
	userID := UserIDFromContext(r.Context())
	friends, err := h.friendRepo.ListByUserID(r.Context(), userID, entities.FriendStatusAccepted)
	if err != nil {
		WriteError(w, http.StatusInternalServerError, "Failed to list friends", "PROFILE_500")
		return
	}
	writeJSON(w, http.StatusOK, responses.SuccessResponse{
		Data: map[string]interface{}{
			"items": responses.ToFriendDTOs(friends),
			"count": len(friends),
		},
	})
}

func (h *FriendHandler) Add(w http.ResponseWriter, r *http.Request) {
	userID := UserIDFromContext(r.Context())
	var req requests.FriendRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		WriteError(w, http.StatusBadRequest, "Invalid request body", "PROFILE_400")
		return
	}
	if req.FriendID == "" {
		WriteError(w, http.StatusBadRequest, "friend_id is required", "PROFILE_400")
		return
	}
	if req.FriendID == userID {
		WriteError(w, http.StatusBadRequest, domainErrors.ErrCannotFriendSelf.Error(), "PROFILE_007")
		return
	}
	existing, _ := h.friendRepo.GetByUserAndFriend(r.Context(), userID, req.FriendID)
	if existing != nil {
		WriteError(w, http.StatusConflict, "Friend request already exists", "PROFILE_006")
		return
	}
	friend := entities.NewFriendRequest(userID, req.FriendID)
	if err := h.friendRepo.Create(r.Context(), friend); err != nil {
		WriteError(w, http.StatusInternalServerError, "Failed to send friend request", "PROFILE_500")
		return
	}
	writeJSON(w, http.StatusCreated, responses.SuccessResponse{
		Message: "friend request sent",
		Data:    responses.ToFriendDTO(friend),
	})
}

func (h *FriendHandler) HandleRequest(w http.ResponseWriter, r *http.Request) {
	userID := UserIDFromContext(r.Context())
	friendID := chi.URLParam(r, "friendId")
	var req requests.HandleFriendRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		WriteError(w, http.StatusBadRequest, "Invalid request body", "PROFILE_400")
		return
	}
	friend, err := h.friendRepo.GetByUserAndFriend(r.Context(), friendID, userID)
	if err != nil {
		WriteError(w, http.StatusNotFound, "Friend request not found", "PROFILE_005")
		return
	}
	if friend.Status != entities.FriendStatusPending {
		WriteError(w, http.StatusConflict, "Friend request is not pending", "PROFILE_006")
		return
	}
	switch req.Action {
	case "accept":
		friend.Accept()
	case "decline":
		if err := h.friendRepo.Delete(r.Context(), friendID, userID); err != nil {
			WriteError(w, http.StatusInternalServerError, "Failed to decline request", "PROFILE_500")
			return
		}
		writeJSON(w, http.StatusOK, responses.SuccessResponse{Message: "friend request declined"})
		return
	default:
		WriteError(w, http.StatusBadRequest, "Invalid action, use accept or decline", "PROFILE_400")
		return
	}
	if err := h.friendRepo.Update(r.Context(), friend); err != nil {
		WriteError(w, http.StatusInternalServerError, "Failed to handle friend request", "PROFILE_500")
		return
	}
	writeJSON(w, http.StatusOK, responses.SuccessResponse{Message: "friend request accepted"})
}

func (h *FriendHandler) Remove(w http.ResponseWriter, r *http.Request) {
	userID := UserIDFromContext(r.Context())
	friendID := chi.URLParam(r, "friendId")
	if err := h.friendRepo.Delete(r.Context(), userID, friendID); err != nil {
		WriteError(w, http.StatusNotFound, "Friend not found", "PROFILE_005")
		return
	}
	writeJSON(w, http.StatusOK, responses.SuccessResponse{Message: "friend removed"})
}

func (h *FriendHandler) ListRequests(w http.ResponseWriter, r *http.Request) {
	userID := UserIDFromContext(r.Context())
	requests, err := h.friendRepo.ListByUserID(r.Context(), userID, entities.FriendStatusPending)
	if err != nil {
		WriteError(w, http.StatusInternalServerError, "Failed to list requests", "PROFILE_500")
		return
	}
	writeJSON(w, http.StatusOK, responses.SuccessResponse{
		Data: map[string]interface{}{
			"items": responses.ToFriendDTOs(requests),
			"count": len(requests),
		},
	})
}
