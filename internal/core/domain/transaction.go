package domain

import (
	"time"

	"github.com/google/uuid"
)

type TransactionType string

const (
	TransactionTypeTopUp    TransactionType = "TOPUP"
	TransactionTypeTransfer TransactionType = "TRANSFER"
)

type TransactionStatus string

const (
	TransactionStatusSuccess TransactionStatus = "SUCCESS"
	TransactionStatusFailed  TransactionStatus = "FAILED"
)

const (
	FailureReasonInsufficientBalance = "INSUFFICIENT_BALANCE"
)

// Transaction is a single ledger entry for a top-up or transfer attempt.
// FromWalletID is nil for TOPUP (money enters from outside the system).
type Transaction struct {
	ID            uuid.UUID
	Type          TransactionType
	Status        TransactionStatus
	FromWalletID  *uuid.UUID
	ToWalletID    uuid.UUID
	Amount        int64
	FailureReason *string
	CreatedAt     time.Time
}
