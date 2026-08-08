package dto

import "time"

type TopUpRequest struct {
	Amount int64 `json:"amount" binding:"required,gt=0" example:"100000"`
}

type TransferRequest struct {
	ToUserID string `json:"to_user_id" binding:"required,uuid" example:"3fa85f64-5717-4562-b3fc-2c963f66afa6"`
	Amount   int64  `json:"amount" binding:"required,gt=0" example:"50000"`
}

type TransactionResponse struct {
	ID            string    `json:"id"`
	Type          string    `json:"type" example:"TRANSFER"`
	Status        string    `json:"status" example:"SUCCESS"`
	FromWalletID  *string   `json:"from_wallet_id,omitempty"`
	ToWalletID    string    `json:"to_wallet_id"`
	Amount        int64     `json:"amount"`
	FailureReason *string   `json:"failure_reason,omitempty"`
	CreatedAt     time.Time `json:"created_at"`
}

type BalanceResponse struct {
	WalletID string `json:"wallet_id"`
	Balance  int64  `json:"balance"`
}

type TransactionHistoryResponse struct {
	Transactions []TransactionResponse `json:"transactions"`
	Page         int                   `json:"page"`
	PageSize     int                   `json:"page_size"`
	Total        int64                 `json:"total"`
}
