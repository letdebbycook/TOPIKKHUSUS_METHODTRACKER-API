package handlers

import (
	"encoding/json"
	"net/http"
)

// APIResponse is the standardized JSON response envelope.
type APIResponse struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Error   *APIError   `json:"error,omitempty"`
}

// APIError represents a structured error payload.
type APIError struct {
	Message string            `json:"message"`
	Details map[string]string `json:"details,omitempty"`
}

// RespondJSON writes a JSON response with the given status code.
func RespondJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	resp := APIResponse{
		Success: status >= 200 && status < 300,
		Data:    data,
	}

	_ = json.NewEncoder(w).Encode(resp)
}

// RespondError writes a JSON error response.
func RespondError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	resp := APIResponse{
		Success: false,
		Error: &APIError{
			Message: message,
		},
	}

	_ = json.NewEncoder(w).Encode(resp)
}

// RespondValidationError writes a JSON validation error response.
func RespondValidationError(w http.ResponseWriter, fields map[string]string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusBadRequest)

	resp := APIResponse{
		Success: false,
		Error: &APIError{
			Message: "validation failed",
			Details: fields,
		},
	}

	_ = json.NewEncoder(w).Encode(resp)
}
