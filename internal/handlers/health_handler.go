package handlers

import (
	"net/http"

	"github.com/method-tracker-api/pkg/redis"
)

// HealthHandler holds HTTP handlers for health check endpoints.
type HealthHandler struct {
	redisClient *redis.Client
}

// NewHealthHandler creates a new HealthHandler.
func NewHealthHandler(redisClient *redis.Client) *HealthHandler {
	return &HealthHandler{redisClient: redisClient}
}

// HealthCheck handles GET /health.
func (h *HealthHandler) HealthCheck(w http.ResponseWriter, r *http.Request) {
	if err := h.redisClient.HealthCheck(r.Context()); err != nil {
		RespondError(w, http.StatusServiceUnavailable, "redis is unreachable")
		return
	}

	RespondJSON(w, http.StatusOK, map[string]string{
		"status": "healthy",
		"redis":  "connected",
	})
}
