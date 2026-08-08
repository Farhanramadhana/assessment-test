package port

import (
	"context"

	"github.com/google/uuid"

	"github.com/ovinsyah/ewallet/internal/core/domain"
)

// UserRepository persists and retrieves users. Implementations must honor the
// tx-scoped connection injected into ctx by TxManager.WithinTx, if present.
type UserRepository interface {
	Create(ctx context.Context, user domain.User) (*domain.User, error)
	GetByEmail(ctx context.Context, email string) (*domain.User, error)
	GetByID(ctx context.Context, id uuid.UUID) (*domain.User, error)
}
