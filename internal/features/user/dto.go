package user

// This file holds the data-transfer objects (DTOs) for the user feature:
// the shapes that cross the HTTP boundary (requests in, responses out),
// kept separate from the persisted User model in model.go.

// CreateUserRequest is the inbound payload for creating a user.
type CreateUserRequest struct {
	Name  string `json:"name" binding:"required"`
	Email string `json:"email" binding:"required,email"`
}

// UpdateUserRequest is the inbound payload for updating a user.
type UpdateUserRequest struct {
	Name  string `json:"name" binding:"required"`
	Email string `json:"email" binding:"required,email"`
}
