package service_test

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/ovinsyah/ewallet/internal/core/domain"
	"github.com/ovinsyah/ewallet/internal/core/port"
	"github.com/ovinsyah/ewallet/internal/core/service"
	"github.com/ovinsyah/ewallet/internal/core/service/mocks"
)

func newWalletService(t *testing.T) (*service.WalletService, *mocks.MockWalletRepository, *mocks.MockTransactionRepository, *mocks.MockTxManager) {
	walletRepo := mocks.NewMockWalletRepository(t)
	txRepo := mocks.NewMockTransactionRepository(t)
	txManager := mocks.NewMockTxManager(t)

	svc := service.NewWalletService(walletRepo, txRepo, txManager)
	return svc, walletRepo, txRepo, txManager
}

func TestWalletService_GetBalance_Success(t *testing.T) {
	svc, walletRepo, _, _ := newWalletService(t)
	ctx := context.Background()
	userID := uuid.New()
	wallet := &domain.Wallet{ID: uuid.New(), UserID: userID, Balance: 1500}

	walletRepo.EXPECT().GetByUserID(ctx, userID).Return(wallet, nil)

	out, err := svc.GetBalance(ctx, userID)
	require.NoError(t, err)
	assert.Equal(t, wallet, out)
}

func TestWalletService_TopUp_InvalidAmount(t *testing.T) {
	svc, _, _, _ := newWalletService(t)
	ctx := context.Background()

	out, err := svc.TopUp(ctx, service.TopUpInput{UserID: uuid.New(), Amount: 0})
	assert.Nil(t, out)
	assert.ErrorIs(t, err, domain.ErrInvalidAmount)
}

func TestWalletService_TopUp_Success(t *testing.T) {
	svc, walletRepo, txRepo, txManager := newWalletService(t)
	ctx := context.Background()
	userID := uuid.New()
	wallet := &domain.Wallet{ID: uuid.New(), UserID: userID, Balance: 1000}
	amount := int64(500)

	passthroughTx(txManager)
	walletRepo.EXPECT().GetByUserID(ctx, userID).Return(wallet, nil)
	walletRepo.EXPECT().GetByIDForUpdate(ctx, wallet.ID).Return(wallet, nil)
	walletRepo.EXPECT().UpdateBalance(ctx, wallet.ID, wallet.Balance+amount).
		Return(&domain.Wallet{ID: wallet.ID, UserID: userID, Balance: wallet.Balance + amount}, nil)

	expectedTx := &domain.Transaction{
		ID:         uuid.New(),
		Type:       domain.TransactionTypeTopUp,
		Status:     domain.TransactionStatusSuccess,
		ToWalletID: wallet.ID,
		Amount:     amount,
	}
	txRepo.EXPECT().
		Create(ctx, mock.MatchedBy(func(p port.CreateTransactionParams) bool {
			return p.Type == domain.TransactionTypeTopUp &&
				p.Status == domain.TransactionStatusSuccess &&
				p.FromWalletID == nil &&
				p.ToWalletID == wallet.ID &&
				p.Amount == amount
		})).
		Return(expectedTx, nil)

	out, err := svc.TopUp(ctx, service.TopUpInput{UserID: userID, Amount: amount})
	require.NoError(t, err)
	assert.Equal(t, expectedTx, out)
}

func TestWalletService_Transfer_InvalidAmount(t *testing.T) {
	svc, _, _, _ := newWalletService(t)
	out, err := svc.Transfer(context.Background(), service.TransferInput{FromUserID: uuid.New(), ToUserID: uuid.New(), Amount: 0})
	assert.Nil(t, out)
	assert.ErrorIs(t, err, domain.ErrInvalidAmount)
}

func TestWalletService_Transfer_SelfTransfer(t *testing.T) {
	svc, _, _, _ := newWalletService(t)
	userID := uuid.New()
	out, err := svc.Transfer(context.Background(), service.TransferInput{FromUserID: userID, ToUserID: userID, Amount: 100})
	assert.Nil(t, out)
	assert.ErrorIs(t, err, domain.ErrSelfTransfer)
}

func TestWalletService_Transfer_RecipientNotFound(t *testing.T) {
	svc, walletRepo, _, txManager := newWalletService(t)
	ctx := context.Background()
	fromUserID, toUserID := uuid.New(), uuid.New()
	fromWallet := &domain.Wallet{ID: uuid.New(), UserID: fromUserID, Balance: 1000}

	passthroughTx(txManager)
	walletRepo.EXPECT().GetByUserID(ctx, fromUserID).Return(fromWallet, nil)
	walletRepo.EXPECT().GetByUserID(ctx, toUserID).Return(nil, domain.ErrWalletNotFound)

	out, err := svc.Transfer(ctx, service.TransferInput{FromUserID: fromUserID, ToUserID: toUserID, Amount: 100})
	assert.Nil(t, out)
	assert.ErrorIs(t, err, domain.ErrWalletNotFound)
}

func TestWalletService_Transfer_Success(t *testing.T) {
	svc, walletRepo, txRepo, txManager := newWalletService(t)
	ctx := context.Background()
	fromUserID, toUserID := uuid.New(), uuid.New()
	fromWallet := &domain.Wallet{ID: uuid.New(), UserID: fromUserID, Balance: 1000}
	toWallet := &domain.Wallet{ID: uuid.New(), UserID: toUserID, Balance: 200}
	amount := int64(300)

	passthroughTx(txManager)
	walletRepo.EXPECT().GetByUserID(ctx, fromUserID).Return(fromWallet, nil)
	walletRepo.EXPECT().GetByUserID(ctx, toUserID).Return(toWallet, nil)
	walletRepo.EXPECT().GetByIDForUpdate(ctx, mock.Anything).RunAndReturn(func(_ context.Context, id uuid.UUID) (*domain.Wallet, error) {
		if id == fromWallet.ID {
			return fromWallet, nil
		}
		return toWallet, nil
	})
	walletRepo.EXPECT().UpdateBalance(ctx, fromWallet.ID, fromWallet.Balance-amount).
		Return(&domain.Wallet{ID: fromWallet.ID, Balance: fromWallet.Balance - amount}, nil)
	walletRepo.EXPECT().UpdateBalance(ctx, toWallet.ID, toWallet.Balance+amount).
		Return(&domain.Wallet{ID: toWallet.ID, Balance: toWallet.Balance + amount}, nil)

	expectedTx := &domain.Transaction{
		ID:           uuid.New(),
		Type:         domain.TransactionTypeTransfer,
		Status:       domain.TransactionStatusSuccess,
		FromWalletID: &fromWallet.ID,
		ToWalletID:   toWallet.ID,
		Amount:       amount,
	}
	txRepo.EXPECT().
		Create(ctx, mock.MatchedBy(func(p port.CreateTransactionParams) bool {
			return p.Type == domain.TransactionTypeTransfer &&
				p.Status == domain.TransactionStatusSuccess &&
				p.FromWalletID != nil && *p.FromWalletID == fromWallet.ID &&
				p.ToWalletID == toWallet.ID &&
				p.Amount == amount
		})).
		Return(expectedTx, nil)

	out, err := svc.Transfer(ctx, service.TransferInput{FromUserID: fromUserID, ToUserID: toUserID, Amount: amount})
	require.NoError(t, err)
	assert.Equal(t, expectedTx, out)
}

func TestWalletService_Transfer_InsufficientBalance(t *testing.T) {
	svc, walletRepo, txRepo, txManager := newWalletService(t)
	ctx := context.Background()
	fromUserID, toUserID := uuid.New(), uuid.New()
	fromWallet := &domain.Wallet{ID: uuid.New(), UserID: fromUserID, Balance: 100}
	toWallet := &domain.Wallet{ID: uuid.New(), UserID: toUserID, Balance: 200}
	amount := int64(300)

	passthroughTx(txManager)
	walletRepo.EXPECT().GetByUserID(ctx, fromUserID).Return(fromWallet, nil)
	walletRepo.EXPECT().GetByUserID(ctx, toUserID).Return(toWallet, nil)
	walletRepo.EXPECT().GetByIDForUpdate(ctx, mock.Anything).RunAndReturn(func(_ context.Context, id uuid.UUID) (*domain.Wallet, error) {
		if id == fromWallet.ID {
			return fromWallet, nil
		}
		return toWallet, nil
	})

	expectedTx := &domain.Transaction{
		ID:           uuid.New(),
		Type:         domain.TransactionTypeTransfer,
		Status:       domain.TransactionStatusFailed,
		FromWalletID: &fromWallet.ID,
		ToWalletID:   toWallet.ID,
		Amount:       amount,
	}
	txRepo.EXPECT().
		Create(ctx, mock.MatchedBy(func(p port.CreateTransactionParams) bool {
			return p.Status == domain.TransactionStatusFailed &&
				p.FailureReason != nil && *p.FailureReason == domain.FailureReasonInsufficientBalance
		})).
		Return(expectedTx, nil)

	// UpdateBalance must never be called when the balance check fails.
	out, err := svc.Transfer(ctx, service.TransferInput{FromUserID: fromUserID, ToUserID: toUserID, Amount: amount})
	assert.ErrorIs(t, err, domain.ErrInsufficientBalance)
	require.NotNil(t, out)
	assert.Equal(t, domain.TransactionStatusFailed, out.Status)
}

func TestWalletService_GetHistory_DefaultsPagination(t *testing.T) {
	svc, walletRepo, txRepo, _ := newWalletService(t)
	ctx := context.Background()
	userID := uuid.New()
	wallet := &domain.Wallet{ID: uuid.New(), UserID: userID, Balance: 0}

	walletRepo.EXPECT().GetByUserID(ctx, userID).Return(wallet, nil)

	expected := &port.ListTransactionsResult{Transactions: []domain.Transaction{}, Total: 0, Page: 1, PageSize: 10}
	txRepo.EXPECT().
		ListByWalletID(ctx, port.ListTransactionsParams{WalletID: wallet.ID, Page: 1, PageSize: 10}).
		Return(expected, nil)

	out, err := svc.GetHistory(ctx, service.ListHistoryInput{UserID: userID, Page: 0, PageSize: 0})
	require.NoError(t, err)
	assert.Equal(t, expected, out)
}
