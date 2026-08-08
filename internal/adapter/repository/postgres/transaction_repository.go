package postgres

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/ovinsyah/ewallet/internal/adapter/repository/postgres/sqlc"
	"github.com/ovinsyah/ewallet/internal/core/domain"
	"github.com/ovinsyah/ewallet/internal/core/port"
)

type TransactionRepository struct {
	queries *sqlc.Queries
}

func NewTransactionRepository(pool *pgxpool.Pool) *TransactionRepository {
	return &TransactionRepository{queries: sqlc.New(pool)}
}

func (r *TransactionRepository) Create(ctx context.Context, params port.CreateTransactionParams) (*domain.Transaction, error) {
	q := queriesFromContext(ctx, r.queries)
	row, err := q.CreateTransaction(ctx, sqlc.CreateTransactionParams{
		Type:          sqlc.TransactionType(params.Type),
		Status:        sqlc.TransactionStatus(params.Status),
		FromWalletID:  uuidPtrToPgtype(params.FromWalletID),
		ToWalletID:    params.ToWalletID,
		Amount:        params.Amount,
		FailureReason: params.FailureReason,
	})
	if err != nil {
		return nil, err
	}
	return toDomainTransaction(row), nil
}

func (r *TransactionRepository) ListByWalletID(ctx context.Context, params port.ListTransactionsParams) (*port.ListTransactionsResult, error) {
	q := queriesFromContext(ctx, r.queries)
	walletIDParam := pgtype.UUID{Bytes: params.WalletID, Valid: true}

	total, err := q.CountTransactionsByWalletID(ctx, walletIDParam)
	if err != nil {
		return nil, err
	}

	rows, err := q.ListTransactionsByWalletID(ctx, sqlc.ListTransactionsByWalletIDParams{
		FromWalletID: walletIDParam,
		Limit:        int32(params.PageSize),
		Offset:       int32((params.Page - 1) * params.PageSize),
	})
	if err != nil {
		return nil, err
	}

	txs := make([]domain.Transaction, 0, len(rows))
	for _, row := range rows {
		txs = append(txs, *toDomainTransaction(row))
	}

	return &port.ListTransactionsResult{
		Transactions: txs,
		Total:        total,
		Page:         params.Page,
		PageSize:     params.PageSize,
	}, nil
}

func uuidPtrToPgtype(id *uuid.UUID) pgtype.UUID {
	if id == nil {
		return pgtype.UUID{Valid: false}
	}
	return pgtype.UUID{Bytes: *id, Valid: true}
}

func pgtypeToUUIDPtr(u pgtype.UUID) *uuid.UUID {
	if !u.Valid {
		return nil
	}
	id := uuid.UUID(u.Bytes)
	return &id
}

func toDomainTransaction(t sqlc.Transaction) *domain.Transaction {
	return &domain.Transaction{
		ID:            t.ID,
		Type:          domain.TransactionType(t.Type),
		Status:        domain.TransactionStatus(t.Status),
		FromWalletID:  pgtypeToUUIDPtr(t.FromWalletID),
		ToWalletID:    t.ToWalletID,
		Amount:        t.Amount,
		FailureReason: t.FailureReason,
		CreatedAt:     t.CreatedAt.Time,
	}
}
