package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/professional-auth-system/internal/dto"
	"github.com/professional-auth-system/internal/services"
	"github.com/professional-auth-system/internal/utils"
)

type AuthHandler struct {
	authService *services.AuthService
	userService *services.UserService
}

func NewAuthHandler(authService *services.AuthService, userService *services.UserService) *AuthHandler {
	return &AuthHandler{
		authService: authService,
		userService: userService,
	}
}

// Register handles user registration
func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req dto.RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.JSONError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	// Register user
	user, err := h.authService.Register(r.Context(), req.Email, req.Password, req.FullName)
	if err != nil {
		utils.JSONError(w, http.StatusBadRequest, err.Error())
		return
	}

	// Create email verification token
	token, err := h.userService.CreateEmailVerificationToken(r.Context(), user.ID)
	if err != nil {
		utils.JSONError(w, http.StatusInternalServerError, "Failed to create verification token")
		return
	}

	// TODO: Send verification email with token
	// For now, return token in response (in production, send via email)
	utils.JSONResponse(w, http.StatusCreated, map[string]interface{}{
		"message":            "Registration successful. Please verify your email.",
		"user":               user.SafeUser(),
		"verification_token": token, // Remove this in production
	})
}

// Login handles user login
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req dto.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.JSONError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	// Login
	accessToken, refreshToken, user, err := h.authService.Login(r.Context(), req.Email, req.Password, r)
	if err != nil {
		utils.JSONError(w, http.StatusUnauthorized, err.Error())
		return
	}

	// Return tokens
	utils.JSONResponse(w, http.StatusOK, dto.AuthResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresIn:    900, // 15 minutes in seconds
		TokenType:    "Bearer",
		User:         user.SafeUser(),
	})
}

// RefreshToken handles token refresh
func (h *AuthHandler) RefreshToken(w http.ResponseWriter, r *http.Request) {
	var req dto.RefreshTokenRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.JSONError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	// Refresh token
	accessToken, refreshToken, err := h.authService.RefreshToken(r.Context(), req.RefreshToken, r)
	if err != nil {
		utils.JSONError(w, http.StatusUnauthorized, err.Error())
		return
	}

	// Return new tokens
	utils.JSONResponse(w, http.StatusOK, dto.AuthResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresIn:    900,
		TokenType:    "Bearer",
	})
}

// Logout handles user logout
func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	var req dto.RefreshTokenRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.JSONError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	// Logout
	if err := h.authService.Logout(r.Context(), req.RefreshToken); err != nil {
		utils.JSONError(w, http.StatusBadRequest, err.Error())
		return
	}

	utils.JSONResponse(w, http.StatusOK, dto.MessageResponse{
		Message: "Logged out successfully",
	})
}

// VerifyEmail handles email verification
func (h *AuthHandler) VerifyEmail(w http.ResponseWriter, r *http.Request) {
	token := r.URL.Query().Get("token")
	if token == "" {
		utils.JSONError(w, http.StatusBadRequest, "Token is required")
		return
	}

	if err := h.userService.VerifyEmail(r.Context(), token); err != nil {
		utils.JSONError(w, http.StatusBadRequest, err.Error())
		return
	}

	utils.JSONResponse(w, http.StatusOK, dto.MessageResponse{
		Message: "Email verified successfully",
	})
}
