package postgres

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ovinsyah/ewallet/internal/adapter/repository/postgres/sqlc"
	"github.com/ovinsyah/ewallet/internal/core/domain"
)

type WalletRepository struct {
	queries *sqlc.Queries
}

func NewWalletRepository(pool *pgxpool.Pool) *WalletRepository {
	return &WalletRepository{queries: sqlc.New(pool)}
}

func (r *WalletRepository) Create(ctx context.Context, userID uuid.UUID) (*domain.Wallet, error) {
	q := queriesFromContext(ctx, r.queries)
	row, err := q.CreateWallet(ctx, userID)
	if err != nil {
		return nil, err
	}
	return toDomainWallet(row), nil
}

func (r *WalletRepository) GetByUserID(ctx context.Context, userID uuid.UUID) (*domain.Wallet, error) {
	q := queriesFromContext(ctx, r.queries)
	row, err := q.GetWalletByUserID(ctx, userID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrWalletNotFound
		}
		return nil, err
	}
	return toDomainWallet(row), nil
}

func (r *WalletRepository) GetByIDForUpdate(ctx context.Context, walletID uuid.UUID) (*domain.Wallet, error) {
	q := queriesFromContext(ctx, r.queries)
	row, err := q.GetWalletByIDForUpdate(ctx, walletID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrWalletNotFound
		}
		return nil, err
	}
	return toDomainWallet(row), nil
}

func (r *WalletRepository) UpdateBalance(ctx context.Context, walletID uuid.UUID, newBalance int64) (*domain.Wallet, error) {
	q := queriesFromContext(ctx, r.queries)
	row, err := q.UpdateWalletBalance(ctx, sqlc.UpdateWalletBalanceParams{
		ID:      walletID,
		Balance: newBalance,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrWalletNotFound
		}
		return nil, err
	}
	return toDomainWallet(row), nil
}

func toDomainWallet(w sqlc.Wallet) *domain.Wallet {
	return &domain.Wallet{
		ID:        w.ID,
		UserID:    w.UserID,
		Balance:   w.Balance,
		CreatedAt: w.CreatedAt.Time,
		UpdatedAt: w.UpdatedAt.Time,
	}
}
