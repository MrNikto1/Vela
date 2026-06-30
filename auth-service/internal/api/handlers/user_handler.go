package handlers

import (
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/vela-platform/auth-service/internal/api/responses"
	"github.com/vela-platform/auth-service/internal/domain/interfaces"
	"github.com/vela-platform/auth-service/internal/domain/services"
)

const avatarMaxSize = 5 << 20 // 5 MB

type UserHandler struct {
	userRepo       interfaces.UserRepository
	passwordHasher services.PasswordHasher
}

func NewUserHandler(userRepo interfaces.UserRepository, passwordHasher services.PasswordHasher) *UserHandler {
	return &UserHandler{userRepo: userRepo, passwordHasher: passwordHasher}
}

func (h *UserHandler) GetProfile(w http.ResponseWriter, r *http.Request) {
	userID := UserIDFromContext(r.Context())
	if userID == "" {
		WriteError(w, http.StatusUnauthorized, "Unauthorized", "")
		return
	}

	ctx := r.Context()
	user, err := h.userRepo.GetByID(ctx, userID)
	if err != nil || user == nil {
		WriteError(w, http.StatusNotFound, "User not found", "")
		return
	}

	writeJSON(w, http.StatusOK, responses.UserProfileDTO{
		ID:          user.ID,
		Email:       user.Email,
		Username:    user.Username,
		DisplayName: user.DisplayName,
		AvatarURL:   user.AvatarURL,
		UserType:    string(user.UserType),
		MFAEnabled:  user.MfaEnabled,
		CreatedAt:   user.CreatedAt.Format(time.RFC3339),
	})
}

func (h *UserHandler) UpdateProfile(w http.ResponseWriter, r *http.Request) {
	userID := UserIDFromContext(r.Context())
	if userID == "" {
		WriteError(w, http.StatusUnauthorized, "Unauthorized", "")
		return
	}

	var req struct {
		DisplayName *string `json:"displayName"`
		Username    *string `json:"username"`
		AvatarURL   *string `json:"avatarUrl"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		WriteError(w, http.StatusBadRequest, "Invalid request body", "")
		return
	}

	if req.DisplayName == nil && req.Username == nil && req.AvatarURL == nil {
		WriteError(w, http.StatusBadRequest, "At least one field must be provided", "")
		return
	}

	ctx := r.Context()
	user, err := h.userRepo.GetByID(ctx, userID)
	if err != nil || user == nil {
		WriteError(w, http.StatusNotFound, "User not found", "")
		return
	}

	if req.Username != nil && *req.Username != user.Username {
		exists, err := h.userRepo.ExistsByUsername(ctx, *req.Username)
		if err != nil {
			WriteError(w, http.StatusInternalServerError, "Failed to check username", "")
			return
		}
		if exists {
			WriteError(w, http.StatusConflict, "Username already taken", "")
			return
		}
	}

	if req.AvatarURL != nil {
		user.SetAvatarURL(*req.AvatarURL)
	}
	user.UpdateProfile(req.DisplayName, req.Username)
	if err := h.userRepo.Update(ctx, user); err != nil {
		WriteError(w, http.StatusInternalServerError, "Failed to update user", "")
		return
	}

	writeJSON(w, http.StatusOK, responses.UserProfileDTO{
		ID:          user.ID,
		Email:       user.Email,
		Username:    user.Username,
		DisplayName: user.DisplayName,
		AvatarURL:   user.AvatarURL,
		UserType:    string(user.UserType),
		MFAEnabled:  user.MfaEnabled,
		CreatedAt:   user.CreatedAt.Format(time.RFC3339),
	})
}

func (h *UserHandler) ChangePassword(w http.ResponseWriter, r *http.Request) {
	userID := UserIDFromContext(r.Context())
	if userID == "" {
		WriteError(w, http.StatusUnauthorized, "Unauthorized", "")
		return
	}

	var req struct {
		CurrentPassword string `json:"currentPassword"`
		NewPassword     string `json:"newPassword"`
		ConfirmPassword string `json:"confirmPassword"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		WriteError(w, http.StatusBadRequest, "Invalid request body", "")
		return
	}

	if req.CurrentPassword == "" || req.NewPassword == "" {
		WriteError(w, http.StatusBadRequest, "Current and new password are required", "")
		return
	}

	if req.ConfirmPassword != req.NewPassword {
		WriteError(w, http.StatusBadRequest, "Password confirmation does not match", "")
		return
	}

	ctx := r.Context()
	user, err := h.userRepo.GetByID(ctx, userID)
	if err != nil || user == nil {
		WriteError(w, http.StatusNotFound, "User not found", "")
		return
	}

	if !h.passwordHasher.VerifyPassword(user.PasswordHash, req.CurrentPassword) {
		WriteError(w, http.StatusBadRequest, "Current password is incorrect", "")
		return
	}

	newHash, err := h.passwordHasher.HashPassword(req.NewPassword)
	if err != nil {
		WriteError(w, http.StatusInternalServerError, "Failed to process password", "")
		return
	}

	user.UpdatePassword(newHash)
	if err := h.userRepo.Update(ctx, user); err != nil {
		WriteError(w, http.StatusInternalServerError, "Failed to update password", "")
		return
	}

	writeJSON(w, http.StatusOK, responses.SuccessResponse{Message: "Password updated successfully"})
}

func (h *UserHandler) SearchUsers(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query().Get("q")
	if query == "" {
		WriteError(w, http.StatusBadRequest, "Query parameter 'q' is required", "")
		return
	}

	limitStr := r.URL.Query().Get("limit")
	limit := 20
	if limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 && l <= 50 {
			limit = l
		}
	}

	ctx := r.Context()
	users, err := h.userRepo.SearchByQuery(ctx, query, limit)
	if err != nil {
		WriteError(w, http.StatusInternalServerError, "Failed to search users", "")
		return
	}

	result := make([]responses.UserSearchResultDTO, 0, len(users))
	for _, u := range users {
		result = append(result, responses.UserSearchResultDTO{
			ID:          u.ID,
			Email:       u.Email,
			Username:    u.Username,
			DisplayName: u.DisplayName,
			AvatarURL:   u.AvatarURL,
		})
	}
	writeJSON(w, http.StatusOK, result)
}

func (h *UserHandler) ChangeEmail(w http.ResponseWriter, r *http.Request) {
	userID := UserIDFromContext(r.Context())
	if userID == "" {
		WriteError(w, http.StatusUnauthorized, "Unauthorized", "")
		return
	}

	var req struct {
		NewEmail        string `json:"newEmail"`
		CurrentPassword string `json:"currentPassword"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		WriteError(w, http.StatusBadRequest, "Invalid request body", "")
		return
	}

	if req.NewEmail == "" || req.CurrentPassword == "" {
		WriteError(w, http.StatusBadRequest, "New email and current password are required", "")
		return
	}

	ctx := r.Context()
	user, err := h.userRepo.GetByID(ctx, userID)
	if err != nil || user == nil {
		WriteError(w, http.StatusNotFound, "User not found", "")
		return
	}

	if !h.passwordHasher.VerifyPassword(user.PasswordHash, req.CurrentPassword) {
		WriteError(w, http.StatusBadRequest, "Current password is incorrect", "")
		return
	}

	if req.NewEmail != user.Email {
		exists, err := h.userRepo.ExistsByEmail(ctx, req.NewEmail)
		if err != nil {
			WriteError(w, http.StatusInternalServerError, "Failed to check email", "")
			return
		}
		if exists {
			WriteError(w, http.StatusConflict, "Email already taken", "")
			return
		}
	}

	user.UpdateEmail(req.NewEmail)
	if err := h.userRepo.Update(ctx, user); err != nil {
		WriteError(w, http.StatusInternalServerError, "Failed to update email", "")
		return
	}

	writeJSON(w, http.StatusOK, responses.SuccessResponse{Message: "Email updated successfully"})
}

func (h *UserHandler) UploadAvatar(w http.ResponseWriter, r *http.Request) {
	userID := UserIDFromContext(r.Context())
	if userID == "" {
		WriteError(w, http.StatusUnauthorized, "Unauthorized", "")
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, avatarMaxSize)
	if err := r.ParseMultipartForm(avatarMaxSize); err != nil {
		WriteError(w, http.StatusBadRequest, "File too large or invalid", "")
		return
	}

	file, header, err := r.FormFile("avatar")
	if err != nil {
		WriteError(w, http.StatusBadRequest, "Missing 'avatar' file", "")
		return
	}
	defer file.Close()

	ext := filepath.Ext(header.Filename)
	if ext != ".jpg" && ext != ".jpeg" && ext != ".png" && ext != ".gif" && ext != ".webp" {
		WriteError(w, http.StatusBadRequest, "Invalid file type (jpg, png, gif, webp only)", "")
		return
	}

	uploadDir := "uploads/avatars"
	if err := os.MkdirAll(uploadDir, 0755); err != nil {
		WriteError(w, http.StatusInternalServerError, "Failed to create upload directory", "")
		return
	}

	filename := userID + "_" + uuid.New().String() + ext
	dst, err := os.Create(filepath.Join(uploadDir, filename))
	if err != nil {
		WriteError(w, http.StatusInternalServerError, "Failed to save file", "")
		return
	}
	defer dst.Close()

	if _, err := io.Copy(dst, file); err != nil {
		WriteError(w, http.StatusInternalServerError, "Failed to save file", "")
		return
	}

	avatarURL := "/uploads/avatars/" + filename

	ctx := r.Context()
	user, err := h.userRepo.GetByID(ctx, userID)
	if err != nil || user == nil {
		WriteError(w, http.StatusNotFound, "User not found", "")
		return
	}

	user.SetAvatarURL(avatarURL)
	if err := h.userRepo.Update(ctx, user); err != nil {
		WriteError(w, http.StatusInternalServerError, "Failed to update avatar", "")
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"avatarUrl": avatarURL})
}
