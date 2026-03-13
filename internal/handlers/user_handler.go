package handlers

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/gorilla/mux"
	"github.com/method-tracker-api/internal/models"
	"github.com/method-tracker-api/internal/services"
)

// UserHandler holds HTTP handlers for user endpoints.
type UserHandler struct {
	service services.UserService
}

// NewUserHandler creates a new UserHandler.
func NewUserHandler(service services.UserService) *UserHandler {
	return &UserHandler{service: service}
}

// CreateUser handles POST /users.
func (h *UserHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
	var req models.CreateUserRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		RespondError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	defer r.Body.Close()

	user, err := h.service.CreateUser(r.Context(), &req)
	if err != nil {
		var validationErr *services.ValidationError
		if errors.As(err, &validationErr) {
			RespondValidationError(w, validationErr.Fields)
			return
		}
		RespondError(w, http.StatusInternalServerError, "failed to create user")
		return
	}

	RespondJSON(w, http.StatusCreated, user)
}

// GetAllUsers handles GET /users.
func (h *UserHandler) GetAllUsers(w http.ResponseWriter, r *http.Request) {
	users, err := h.service.GetAllUsers(r.Context())
	if err != nil {
		RespondError(w, http.StatusInternalServerError, "failed to retrieve users")
		return
	}

	RespondJSON(w, http.StatusOK, users)
}

// GetUserByID handles GET /users/{id}.
func (h *UserHandler) GetUserByID(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]

	user, err := h.service.GetUserByID(r.Context(), id)
	if err != nil {
		var notFoundErr *services.NotFoundError
		if errors.As(err, &notFoundErr) {
			RespondError(w, http.StatusNotFound, notFoundErr.Error())
			return
		}
		RespondError(w, http.StatusInternalServerError, "failed to retrieve user")
		return
	}

	RespondJSON(w, http.StatusOK, user)
}

// DeleteUser handles DELETE /users/{id}.
func (h *UserHandler) DeleteUser(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]

	err := h.service.DeleteUser(r.Context(), id)
	if err != nil {
		var notFoundErr *services.NotFoundError
		if errors.As(err, &notFoundErr) {
			RespondError(w, http.StatusNotFound, notFoundErr.Error())
			return
		}
		RespondError(w, http.StatusInternalServerError, "failed to delete user")
		return
	}

	RespondJSON(w, http.StatusOK, map[string]string{"message": "user deleted successfully"})
}
