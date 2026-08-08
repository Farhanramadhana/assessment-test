package domain

import (
	"time"

	"github.com/google/uuid"
)

// Wallet balance is stored as an integer in the smallest currency unit
// (plain integer Rupiah for this MVP) to avoid floating-point rounding issues.
type Wallet struct {
	ID        uuid.UUID
	UserID    uuid.UUID
	Balance   int64
	CreatedAt time.Time
	UpdatedAt time.Time
}
