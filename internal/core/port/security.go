package port

import (
	"time"

	"github.com/google/uuid"
)

// PasswordHasher hashes and verifies user passwords.
type PasswordHasher interface {
	Hash(password string) (string, error)
	Compare(hashedPassword, password string) error
}

type TokenClaims struct {
	UserID uuid.UUID
}

// TokenGenerator issues and validates access tokens (JWT).
type TokenGenerator interface {
	Generate(userID uuid.UUID, ttl time.Duration) (string, error)
	Parse(token string) (*TokenClaims, error)
}
