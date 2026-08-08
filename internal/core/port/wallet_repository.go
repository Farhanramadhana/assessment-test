package port

import (
	"context"

	"github.com/google/uuid"

	"github.com/ovinsyah/ewallet/internal/core/domain"
)

// WalletRepository persists and retrieves wallets. GetByIDForUpdate must take a
// row-level lock (SELECT ... FOR UPDATE) so concurrent transfers serialize correctly.
type WalletRepository interface {
	Create(ctx context.Context, userID uuid.UUID) (*domain.Wallet, error)
	GetByUserID(ctx context.Context, userID uuid.UUID) (*domain.Wallet, error)
	GetByIDForUpdate(ctx context.Context, walletID uuid.UUID) (*domain.Wallet, error)
	UpdateBalance(ctx context.Context, walletID uuid.UUID, newBalance int64) (*domain.Wallet, error)
}
