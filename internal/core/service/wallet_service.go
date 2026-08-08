package service

import (
	"bytes"
	"context"

	"github.com/google/uuid"

	"github.com/ovinsyah/ewallet/internal/core/domain"
	"github.com/ovinsyah/ewallet/internal/core/port"
)

const (
	defaultPageSize = 10
	maxPageSize     = 100
)

// WalletService implements top-up, transfer, balance check and history use cases.
type WalletService struct {
	walletRepo port.WalletRepository
	txRepo     port.TransactionRepository
	txManager  port.TxManager
}

func NewWalletService(walletRepo port.WalletRepository, txRepo port.TransactionRepository, txManager port.TxManager) *WalletService {
	return &WalletService{walletRepo: walletRepo, txRepo: txRepo, txManager: txManager}
}

func (s *WalletService) GetBalance(ctx context.Context, userID uuid.UUID) (*domain.Wallet, error) {
	return s.walletRepo.GetByUserID(ctx, userID)
}

type TopUpInput struct {
	UserID uuid.UUID
	Amount int64
}

// TopUp credits the caller's own wallet and logs a SUCCESS transaction, atomically.
func (s *WalletService) TopUp(ctx context.Context, in TopUpInput) (*domain.Transaction, error) {
	if in.Amount <= 0 {
		return nil, domain.ErrInvalidAmount
	}

	var result *domain.Transaction
	err := s.txManager.WithinTx(ctx, func(ctx context.Context) error {
		wallet, err := s.walletRepo.GetByUserID(ctx, in.UserID)
		if err != nil {
			return err
		}

		wallet, err = s.walletRepo.GetByIDForUpdate(ctx, wallet.ID)
		if err != nil {
			return err
		}

		if _, err := s.walletRepo.UpdateBalance(ctx, wallet.ID, wallet.Balance+in.Amount); err != nil {
			return err
		}

		tx, err := s.txRepo.Create(ctx, port.CreateTransactionParams{
			Type:       domain.TransactionTypeTopUp,
			Status:     domain.TransactionStatusSuccess,
			ToWalletID: wallet.ID,
			Amount:     in.Amount,
		})
		if err != nil {
			return err
		}
		result = tx
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

type TransferInput struct {
	FromUserID uuid.UUID
	ToUserID   uuid.UUID
	Amount     int64
}

// Transfer moves funds between two wallets if the sender has sufficient balance.
// The balance check, mutation (if any) and transaction log are one atomic DB
// transaction: an insufficient-balance outcome still commits a FAILED log row
// instead of rolling back, since it is a valid business outcome, not an error.
func (s *WalletService) Transfer(ctx context.Context, in TransferInput) (*domain.Transaction, error) {
	if in.Amount <= 0 {
		return nil, domain.ErrInvalidAmount
	}
	if in.FromUserID == in.ToUserID {
		return nil, domain.ErrSelfTransfer
	}

	var result *domain.Transaction
	var businessErr error

	err := s.txManager.WithinTx(ctx, func(ctx context.Context) error {
		fromRef, err := s.walletRepo.GetByUserID(ctx, in.FromUserID)
		if err != nil {
			return err
		}
		toRef, err := s.walletRepo.GetByUserID(ctx, in.ToUserID)
		if err != nil {
			return err
		}

		// Lock both wallet rows in a fixed byte order so concurrent transfers
		// between the same two wallets (in either direction) can't deadlock.
		firstID, secondID := fromRef.ID, toRef.ID
		if bytes.Compare(firstID[:], secondID[:]) > 0 {
			firstID, secondID = secondID, firstID
		}
		first, err := s.walletRepo.GetByIDForUpdate(ctx, firstID)
		if err != nil {
			return err
		}
		second, err := s.walletRepo.GetByIDForUpdate(ctx, secondID)
		if err != nil {
			return err
		}

		fromWallet, toWallet := first, second
		if fromWallet.ID != fromRef.ID {
			fromWallet, toWallet = second, first
		}

		if fromWallet.Balance < in.Amount {
			reason := domain.FailureReasonInsufficientBalance
			tx, err := s.txRepo.Create(ctx, port.CreateTransactionParams{
				Type:          domain.TransactionTypeTransfer,
				Status:        domain.TransactionStatusFailed,
				FromWalletID:  &fromWallet.ID,
				ToWalletID:    toWallet.ID,
				Amount:        in.Amount,
				FailureReason: &reason,
			})
			if err != nil {
				return err
			}
			result = tx
			businessErr = domain.ErrInsufficientBalance
			return nil // commit the FAILED log; no balances were touched
		}

		if _, err := s.walletRepo.UpdateBalance(ctx, fromWallet.ID, fromWallet.Balance-in.Amount); err != nil {
			return err
		}
		if _, err := s.walletRepo.UpdateBalance(ctx, toWallet.ID, toWallet.Balance+in.Amount); err != nil {
			return err
		}

		tx, err := s.txRepo.Create(ctx, port.CreateTransactionParams{
			Type:         domain.TransactionTypeTransfer,
			Status:       domain.TransactionStatusSuccess,
			FromWalletID: &fromWallet.ID,
			ToWalletID:   toWallet.ID,
			Amount:       in.Amount,
		})
		if err != nil {
			return err
		}
		result = tx
		return nil
	})
	if err != nil {
		return nil, err
	}
	if businessErr != nil {
		return result, businessErr
	}
	return result, nil
}

type ListHistoryInput struct {
	UserID   uuid.UUID
	Page     int
	PageSize int
}

func (s *WalletService) GetHistory(ctx context.Context, in ListHistoryInput) (*port.ListTransactionsResult, error) {
	wallet, err := s.walletRepo.GetByUserID(ctx, in.UserID)
	if err != nil {
		return nil, err
	}

	page := in.Page
	if page < 1 {
		page = 1
	}
	pageSize := in.PageSize
	if pageSize < 1 || pageSize > maxPageSize {
		pageSize = defaultPageSize
	}

	return s.txRepo.ListByWalletID(ctx, port.ListTransactionsParams{
		WalletID: wallet.ID,
		Page:     page,
		PageSize: pageSize,
	})
}
