package models

import "time"

// User represents the core user domain entity.
type User struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at"`
}

// CreateUserRequest is the input DTO for creating a user.
type CreateUserRequest struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

// Validate performs basic input validation on a create-user request.
func (r *CreateUserRequest) Validate() map[string]string {
	errs := make(map[string]string)

	if r.Name == "" {
		errs["name"] = "name is required"
	} else if len(r.Name) > 100 {
		errs["name"] = "name must be at most 100 characters"
	}

	if r.Email == "" {
		errs["email"] = "email is required"
	} else if len(r.Email) > 255 {
		errs["email"] = "email must be at most 255 characters"
	}

	if len(errs) == 0 {
		return nil
	}
	return errs
}
