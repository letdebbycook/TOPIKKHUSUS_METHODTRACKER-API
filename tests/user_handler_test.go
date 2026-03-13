package tests

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gorilla/mux"
	"github.com/method-tracker-api/internal/handlers"
	"github.com/method-tracker-api/internal/models"
	"github.com/method-tracker-api/internal/services"
)

// ── Mock Service ────────────────────────────────────────────────────────────

type mockUserService struct {
	repo *mockUserRepository
	svc  services.UserService
}

func newMockUserService() *mockUserService {
	repo := newMockUserRepository()
	return &mockUserService{
		repo: repo,
		svc:  services.NewUserService(repo),
	}
}

func (m *mockUserService) handler() *handlers.UserHandler {
	return handlers.NewUserHandler(m.svc)
}

// ── Tests ───────────────────────────────────────────────────────────────────

func TestCreateUserHandler_Success(t *testing.T) {
	ms := newMockUserService()
	h := ms.handler()

	body := `{"name":"Test User","email":"test@example.com"}`
	req := httptest.NewRequest(http.MethodPost, "/users", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	h.CreateUser(rec, req)

	if rec.Code != http.StatusCreated {
		t.Errorf("expected status 201, got %d", rec.Code)
	}

	var resp handlers.APIResponse
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if !resp.Success {
		t.Error("expected success to be true")
	}
}

func TestCreateUserHandler_InvalidJSON(t *testing.T) {
	ms := newMockUserService()
	h := ms.handler()

	req := httptest.NewRequest(http.MethodPost, "/users", bytes.NewBufferString(`{invalid`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	h.CreateUser(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected status 400, got %d", rec.Code)
	}
}

func TestCreateUserHandler_ValidationError(t *testing.T) {
	ms := newMockUserService()
	h := ms.handler()

	body := `{"name":"","email":""}`
	req := httptest.NewRequest(http.MethodPost, "/users", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	h.CreateUser(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected status 400, got %d", rec.Code)
	}
}

func TestGetAllUsersHandler_Empty(t *testing.T) {
	ms := newMockUserService()
	h := ms.handler()

	req := httptest.NewRequest(http.MethodGet, "/users", nil)
	rec := httptest.NewRecorder()

	h.GetAllUsers(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rec.Code)
	}
}

func TestGetUserByIDHandler_NotFound(t *testing.T) {
	ms := newMockUserService()
	h := ms.handler()

	req := httptest.NewRequest(http.MethodGet, "/users/nonexistent", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "nonexistent"})
	rec := httptest.NewRecorder()

	h.GetUserByID(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Errorf("expected status 404, got %d", rec.Code)
	}
}

func TestDeleteUserHandler_NotFound(t *testing.T) {
	ms := newMockUserService()
	h := ms.handler()

	req := httptest.NewRequest(http.MethodDelete, "/users/nonexistent", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "nonexistent"})
	rec := httptest.NewRecorder()

	h.DeleteUser(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Errorf("expected status 404, got %d", rec.Code)
	}
}

func TestGetUserByIDHandler_Success(t *testing.T) {
	ms := newMockUserService()
	h := ms.handler()

	// Create a user first.
	createBody := `{"name":"Found User","email":"found@example.com"}`
	createReq := httptest.NewRequest(http.MethodPost, "/users", bytes.NewBufferString(createBody))
	createReq.Header.Set("Content-Type", "application/json")
	createRec := httptest.NewRecorder()
	h.CreateUser(createRec, createReq)

	// Extract the user ID from the create response.
	var createResp handlers.APIResponse
	_ = json.NewDecoder(createRec.Body).Decode(&createResp)
	dataMap := createResp.Data.(map[string]interface{})
	userID := dataMap["id"].(string)

	// Now get the user by ID.
	getReq := httptest.NewRequest(http.MethodGet, "/users/"+userID, nil)
	getReq = mux.SetURLVars(getReq, map[string]string{"id": userID})
	getRec := httptest.NewRecorder()

	h.GetUserByID(getRec, getReq)

	if getRec.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", getRec.Code)
	}

	var resp handlers.APIResponse
	_ = json.NewDecoder(getRec.Body).Decode(&resp)
	if !resp.Success {
		t.Error("expected success to be true")
	}

	userData := resp.Data.(map[string]interface{})
	if userData["name"] != "Found User" {
		t.Errorf("expected name 'Found User', got %v", userData["name"])
	}
}

// Helper to create a user via handler (unused for now, kept for test expansion).
func createTestUser(t *testing.T, h *handlers.UserHandler, name, email string) *models.User {
	t.Helper()

	body, _ := json.Marshal(models.CreateUserRequest{Name: name, Email: email})
	req := httptest.NewRequest(http.MethodPost, "/users", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	h.CreateUser(rec, req)

	var resp handlers.APIResponse
	_ = json.NewDecoder(rec.Body).Decode(&resp)

	dataBytes, _ := json.Marshal(resp.Data)
	var user models.User
	_ = json.Unmarshal(dataBytes, &user)

	return &user
}
