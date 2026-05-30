package auth

import (
	"context"
	"errors"

	"fento-be/internal/common/auth"
	"fento-be/internal/features/user"

	"golang.org/x/crypto/bcrypt"
)

// ErrEmailTaken is returned when registering with an email that already exists.
var ErrEmailTaken = errors.New("email already registered")

// ErrInvalidCredentials is returned for a wrong email/password on login.
// Deliberately vague so attackers can't tell which part was wrong.
var ErrInvalidCredentials = errors.New("invalid email or password")

// Service holds the auth business logic. It reuses the user repository for
// persistence and the token Manager to issue JWTs.
type Service interface {
	Register(ctx context.Context, req RegisterRequest) (string, error)
	Login(ctx context.Context, req LoginRequest) (string, error)
}

type service struct {
	users  user.Repository
	tokens *auth.Manager
}

// NewService wires the auth service to the user repository and token manager.
func NewService(users user.Repository, tokens *auth.Manager) Service {
	return &service{users: users, tokens: tokens}
}

func (s *service) Register(ctx context.Context, req RegisterRequest) (string, error) {
	// Reject duplicate emails up front.
	if _, err := s.users.FindByEmail(ctx, req.Email); err == nil {
		return "", ErrEmailTaken
	} else if !errors.Is(err, user.ErrNotFound) {
		return "", err
	}

	// Never store the raw password — store a bcrypt hash.
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}

	u := &user.User{Name: req.Name, Email: req.Email, Password: string(hash)}
	if err := s.users.Create(ctx, u); err != nil {
		return "", err
	}

	return s.tokens.Generate(u.ID)
}

func (s *service) Login(ctx context.Context, req LoginRequest) (string, error) {
	u, err := s.users.FindByEmail(ctx, req.Email)
	if errors.Is(err, user.ErrNotFound) {
		return "", ErrInvalidCredentials
	}
	if err != nil {
		return "", err
	}

	// Compare the submitted password against the stored hash.
	if err := bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(req.Password)); err != nil {
		return "", ErrInvalidCredentials
	}

	return s.tokens.Generate(u.ID)
}
