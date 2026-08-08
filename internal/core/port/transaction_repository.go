package port

import (
	"context"

	"github.com/google/uuid"

	"github.com/ovinsyah/ewallet/internal/core/domain"
)

type CreateTransactionParams struct {
	Type          domain.TransactionType
	Status        domain.TransactionStatus
	FromWalletID  *uuid.UUID
	ToWalletID    uuid.UUID
	Amount        int64
	FailureReason *string
}

type ListTransactionsParams struct {
	WalletID uuid.UUID
	Page     int
	PageSize int
}

type ListTransactionsResult struct {
	Transactions []domain.Transaction
	Total        int64
	Page         int
	PageSize     int
}

// TransactionRepository logs every top-up/transfer attempt and lists a wallet's history.
type TransactionRepository interface {
	Create(ctx context.Context, params CreateTransactionParams) (*domain.Transaction, error)
	ListByWalletID(ctx context.Context, params ListTransactionsParams) (*ListTransactionsResult, error)
}
