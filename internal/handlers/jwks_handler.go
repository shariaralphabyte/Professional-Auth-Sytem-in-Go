package handlers

import (
	"net/http"

	"github.com/professional-auth-system/internal/jwt"
	"github.com/professional-auth-system/internal/utils"
)

type JWKSHandler struct {
	jwtManager *jwt.JWTManager
}

func NewJWKSHandler(jwtManager *jwt.JWTManager) *JWKSHandler {
	return &JWKSHandler{jwtManager: jwtManager}
}

// GetJWKS returns the JSON Web Key Set
func (h *JWKSHandler) GetJWKS(w http.ResponseWriter, r *http.Request) {
	jwks := h.jwtManager.GenerateJWKS()
	utils.JSONResponse(w, http.StatusOK, jwks)
}
