package handlers

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/professional-auth-system/internal/dto"
	"github.com/professional-auth-system/internal/middleware"
	"github.com/professional-auth-system/internal/services"
	"github.com/professional-auth-system/internal/utils"
)

type SessionHandler struct {
	sessionService *services.SessionService
}

func NewSessionHandler(sessionService *services.SessionService) *SessionHandler {
	return &SessionHandler{sessionService: sessionService}
}

// ListSessions returns all active sessions for the current user
func (h *SessionHandler) ListSessions(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())
	if userID == "" {
		utils.JSONError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	sessions, err := h.sessionService.GetActiveSessions(r.Context(), userID)
	if err != nil {
		utils.JSONError(w, http.StatusInternalServerError, "Failed to get sessions")
		return
	}

	// Convert to DTO
	var sessionInfos []dto.SessionInfo
	for _, s := range sessions {
		sessionInfos = append(sessionInfos, dto.SessionInfo{
			ID:         s.ID,
			DeviceName: s.DeviceName,
			DeviceType: s.DeviceType,
			Browser:    s.Browser,
			OS:         s.OS,
			IPAddress:  s.IPAddress,
			LastUsedAt: s.LastUsedAt.Format("2006-01-02 15:04:05"),
			CreatedAt:  s.CreatedAt.Format("2006-01-02 15:04:05"),
			IsCurrent:  s.IsCurrent,
		})
	}

	utils.JSONResponse(w, http.StatusOK, dto.SessionListResponse{
		Sessions: sessionInfos,
	})
}

// RevokeSession revokes a specific session
func (h *SessionHandler) RevokeSession(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())
	if userID == "" {
		utils.JSONError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	sessionID := chi.URLParam(r, "id")
	if sessionID == "" {
		utils.JSONError(w, http.StatusBadRequest, "Session ID is required")
		return
	}

	if err := h.sessionService.RevokeSession(r.Context(), userID, sessionID); err != nil {
		utils.JSONError(w, http.StatusInternalServerError, "Failed to revoke session")
		return
	}

	utils.JSONResponse(w, http.StatusOK, dto.MessageResponse{
		Message: "Session revoked successfully",
	})
}

// RevokeAllSessions revokes all sessions for the current user
func (h *SessionHandler) RevokeAllSessions(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())
	if userID == "" {
		utils.JSONError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	if err := h.sessionService.RevokeAllSessions(r.Context(), userID); err != nil {
		utils.JSONError(w, http.StatusInternalServerError, "Failed to revoke sessions")
		return
	}

	utils.JSONResponse(w, http.StatusOK, dto.MessageResponse{
		Message: "All sessions revoked successfully",
	})
}
