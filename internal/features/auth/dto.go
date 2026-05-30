package auth

// The auth feature has no persisted model of its own — it operates on the
// shared user.User table. These are purely data-transfer objects (DTOs):
// the request/response shapes that cross the HTTP boundary.

// RegisterRequest is the inbound payload for creating an account.
type RegisterRequest struct {
	Name     string `json:"name" binding:"required"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=8"`
}

// LoginRequest is the inbound payload for logging in.
type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

// AuthResponse is returned after a successful register/login.
type AuthResponse struct {
	Token string `json:"token"`
}
