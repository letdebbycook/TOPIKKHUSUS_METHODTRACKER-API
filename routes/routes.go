package routes

import (
	"github.com/gorilla/mux"
	"github.com/method-tracker-api/internal/handlers"
	"github.com/method-tracker-api/internal/middleware"
	"github.com/method-tracker-api/internal/repository"
	"github.com/method-tracker-api/internal/tracker"
)

// Setup creates the router, registers all routes, and applies middleware.
func Setup(
	userHandler *handlers.UserHandler,
	healthHandler *handlers.HealthHandler,
	trackingRepo repository.TrackingRepository,
) *mux.Router {
	r := mux.NewRouter()

	// Global middleware chain (order matters: outermost first).
	r.Use(middleware.Recovery)
	r.Use(middleware.RequestID)
	r.Use(middleware.Logging)
	r.Use(tracker.Middleware(trackingRepo))

	// Health check.
	r.HandleFunc("/health", healthHandler.HealthCheck).Methods("GET")

	// User endpoints.
	r.HandleFunc("/users", userHandler.CreateUser).Methods("POST")
	r.HandleFunc("/users", userHandler.GetAllUsers).Methods("GET")
	r.HandleFunc("/users/{id}", userHandler.GetUserByID).Methods("GET")
	r.HandleFunc("/users/{id}", userHandler.DeleteUser).Methods("DELETE")

	return r
}
