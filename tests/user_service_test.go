package tests

import (
	"context"
	"testing"

	"github.com/method-tracker-api/internal/models"
	"github.com/method-tracker-api/internal/services"
)

// ── Mock Repository ─────────────────────────────────────────────────────────

type mockUserRepository struct {
	users map[string]*models.User
}

func newMockUserRepository() *mockUserRepository {
	return &mockUserRepository{users: make(map[string]*models.User)}
}

func (m *mockUserRepository) Create(_ context.Context, user *models.User) error {
	m.users[user.ID] = user
	return nil
}

func (m *mockUserRepository) GetByID(_ context.Context, id string) (*models.User, error) {
	user, ok := m.users[id]
	if !ok {
		return nil, nil
	}
	return user, nil
}

func (m *mockUserRepository) GetAll(_ context.Context) ([]*models.User, error) {
	result := make([]*models.User, 0, len(m.users))
	for _, u := range m.users {
		result = append(result, u)
	}
	return result, nil
}

func (m *mockUserRepository) Delete(_ context.Context, id string) error {
	delete(m.users, id)
	return nil
}

// ── Tests ───────────────────────────────────────────────────────────────────

func TestCreateUser_Success(t *testing.T) {
	repo := newMockUserRepository()
	svc := services.NewUserService(repo)

	req := &models.CreateUserRequest{
		Name:  "John Doe",
		Email: "john@example.com",
	}

	user, err := svc.CreateUser(context.Background(), req)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if user.Name != req.Name {
		t.Errorf("expected name %q, got %q", req.Name, user.Name)
	}
	if user.Email != req.Email {
		t.Errorf("expected email %q, got %q", req.Email, user.Email)
	}
	if user.ID == "" {
		t.Error("expected user ID to be set")
	}
	if user.CreatedAt.IsZero() {
		t.Error("expected created_at to be set")
	}
}

func TestCreateUser_ValidationError(t *testing.T) {
	repo := newMockUserRepository()
	svc := services.NewUserService(repo)

	req := &models.CreateUserRequest{
		Name:  "",
		Email: "",
	}

	_, err := svc.CreateUser(context.Background(), req)
	if err == nil {
		t.Fatal("expected validation error, got nil")
	}

	var validationErr *services.ValidationError
	if !isValidationError(err, &validationErr) {
		t.Fatalf("expected ValidationError, got %T", err)
	}

	if _, ok := validationErr.Fields["name"]; !ok {
		t.Error("expected validation error for 'name'")
	}
	if _, ok := validationErr.Fields["email"]; !ok {
		t.Error("expected validation error for 'email'")
	}
}

func TestGetUserByID_NotFound(t *testing.T) {
	repo := newMockUserRepository()
	svc := services.NewUserService(repo)

	_, err := svc.GetUserByID(context.Background(), "nonexistent-id")
	if err == nil {
		t.Fatal("expected not found error, got nil")
	}

	var notFoundErr *services.NotFoundError
	if !isNotFoundError(err, &notFoundErr) {
		t.Fatalf("expected NotFoundError, got %T", err)
	}
}

func TestGetAllUsers(t *testing.T) {
	repo := newMockUserRepository()
	svc := services.NewUserService(repo)

	// Create two users.
	_, _ = svc.CreateUser(context.Background(), &models.CreateUserRequest{Name: "Alice", Email: "alice@example.com"})
	_, _ = svc.CreateUser(context.Background(), &models.CreateUserRequest{Name: "Bob", Email: "bob@example.com"})

	users, err := svc.GetAllUsers(context.Background())
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(users) != 2 {
		t.Errorf("expected 2 users, got %d", len(users))
	}
}

func TestDeleteUser_Success(t *testing.T) {
	repo := newMockUserRepository()
	svc := services.NewUserService(repo)

	user, _ := svc.CreateUser(context.Background(), &models.CreateUserRequest{Name: "Jane", Email: "jane@example.com"})

	err := svc.DeleteUser(context.Background(), user.ID)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	// Verify deletion.
	_, err = svc.GetUserByID(context.Background(), user.ID)
	if err == nil {
		t.Fatal("expected not found error after deletion")
	}
}

func TestDeleteUser_NotFound(t *testing.T) {
	repo := newMockUserRepository()
	svc := services.NewUserService(repo)

	err := svc.DeleteUser(context.Background(), "nonexistent-id")
	if err == nil {
		t.Fatal("expected not found error, got nil")
	}
}

// ── Helpers ─────────────────────────────────────────────────────────────────

func isValidationError(err error, target **services.ValidationError) bool {
	ve, ok := err.(*services.ValidationError)
	if ok {
		*target = ve
	}
	return ok
}

func isNotFoundError(err error, target **services.NotFoundError) bool {
	ne, ok := err.(*services.NotFoundError)
	if ok {
		*target = ne
	}
	return ok
}
