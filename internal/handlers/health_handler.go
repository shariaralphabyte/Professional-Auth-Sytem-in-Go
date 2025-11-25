package handlers

import (
	"net/http"

	"github.com/professional-auth-system/internal/database"
	"github.com/professional-auth-system/internal/utils"
)

type HealthHandler struct {
	db    *database.DB
	redis *database.RedisClient
}

func NewHealthHandler(db *database.DB, redis *database.RedisClient) *HealthHandler {
	return &HealthHandler{db: db, redis: redis}
}

// Health returns the health status of the service
func (h *HealthHandler) Health(w http.ResponseWriter, r *http.Request) {
	status := map[string]interface{}{
		"status": "healthy",
		"checks": map[string]string{
			"database": "ok",
			"redis":    "ok",
		},
	}

	// Check database
	if err := h.db.HealthCheck(); err != nil {
		status["status"] = "unhealthy"
		status["checks"].(map[string]string)["database"] = "error: " + err.Error()
	}

	// Check Redis
	if err := h.redis.HealthCheck(r.Context()); err != nil {
		status["status"] = "unhealthy"
		status["checks"].(map[string]string)["redis"] = "error: " + err.Error()
	}

	statusCode := http.StatusOK
	if status["status"] == "unhealthy" {
		statusCode = http.StatusServiceUnavailable
	}

	utils.JSONResponse(w, statusCode, status)
}
