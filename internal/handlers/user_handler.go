package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/professional-auth-system/internal/dto"
	"github.com/professional-auth-system/internal/middleware"
	"github.com/professional-auth-system/internal/security"
	"github.com/professional-auth-system/internal/services"
	"github.com/professional-auth-system/internal/utils"
)

type UserHandler struct {
	userService *services.UserService
}

func NewUserHandler(userService *services.UserService) *UserHandler {
	return &UserHandler{userService: userService}
}

// GetProfile returns the current user's profile
func (h *UserHandler) GetProfile(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())
	if userID == "" {
		utils.JSONError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	user, err := h.userService.GetUserProfile(r.Context(), userID)
	if err != nil {
		utils.JSONError(w, http.StatusNotFound, "User not found")
		return
	}

	utils.JSONResponse(w, http.StatusOK, user.SafeUser())
}

// UpdateProfile updates the current user's profile
func (h *UserHandler) UpdateProfile(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())
	if userID == "" {
		utils.JSONError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	var req dto.UpdateProfileRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.JSONError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if err := h.userService.UpdateUserProfile(r.Context(), userID, req.FullName); err != nil {
		utils.JSONError(w, http.StatusInternalServerError, "Failed to update profile")
		return
	}

	utils.JSONResponse(w, http.StatusOK, dto.MessageResponse{
		Message: "Profile updated successfully",
	})
}

// ChangePassword changes the user's password
func (h *UserHandler) ChangePassword(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())
	if userID == "" {
		utils.JSONError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	var req dto.ChangePasswordRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.JSONError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if err := h.userService.ChangePassword(r.Context(), userID, req.OldPassword, req.NewPassword); err != nil {
		utils.JSONError(w, http.StatusBadRequest, err.Error())
		return
	}

	utils.JSONResponse(w, http.StatusOK, dto.MessageResponse{
		Message: "Password changed successfully. Please login again.",
	})
}

// RequestPasswordReset requests a password reset
func (h *UserHandler) RequestPasswordReset(w http.ResponseWriter, r *http.Request) {
	var req dto.RequestPasswordResetRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.JSONError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	ip := security.GetClientIP(r)
	token, err := h.userService.RequestPasswordReset(r.Context(), req.Email, ip)
	if err != nil {
		// Don't reveal if email exists
		utils.JSONResponse(w, http.StatusOK, dto.MessageResponse{
			Message: "If the email exists, a password reset link has been sent",
		})
		return
	}

	// TODO: Send reset email with token
	// For now, return token in response (in production, send via email)
	utils.JSONResponse(w, http.StatusOK, map[string]interface{}{
		"message":     "If the email exists, a password reset link has been sent",
		"reset_token": token, // Remove this in production
	})
}

// ConfirmPasswordReset confirms password reset with token
func (h *UserHandler) ConfirmPasswordReset(w http.ResponseWriter, r *http.Request) {
	var req dto.ConfirmPasswordResetRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.JSONError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if err := h.userService.ConfirmPasswordReset(r.Context(), req.Token, req.NewPassword); err != nil {
		utils.JSONError(w, http.StatusBadRequest, err.Error())
		return
	}

	utils.JSONResponse(w, http.StatusOK, dto.MessageResponse{
		Message: "Password reset successfully. Please login with your new password.",
	})
}
