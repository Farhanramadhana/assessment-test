package service_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/ovinsyah/ewallet/internal/core/domain"
	"github.com/ovinsyah/ewallet/internal/core/service"
	"github.com/ovinsyah/ewallet/internal/core/service/mocks"
)

func passthroughTx(txManager *mocks.MockTxManager) {
	txManager.EXPECT().
		WithinTx(mock.Anything, mock.Anything).
		RunAndReturn(func(ctx context.Context, fn func(context.Context) error) error {
			return fn(ctx)
		})
}

func newAuthService(t *testing.T) (*service.AuthService, *mocks.MockUserRepository, *mocks.MockWalletRepository, *mocks.MockTxManager, *mocks.MockPasswordHasher, *mocks.MockTokenGenerator) {
	userRepo := mocks.NewMockUserRepository(t)
	walletRepo := mocks.NewMockWalletRepository(t)
	txManager := mocks.NewMockTxManager(t)
	hasher := mocks.NewMockPasswordHasher(t)
	tokens := mocks.NewMockTokenGenerator(t)

	svc := service.NewAuthService(userRepo, walletRepo, txManager, hasher, tokens, time.Hour)
	return svc, userRepo, walletRepo, txManager, hasher, tokens
}

func TestAuthService_Register_Success(t *testing.T) {
	svc, userRepo, walletRepo, txManager, hasher, _ := newAuthService(t)
	ctx := context.Background()

	in := service.RegisterInput{FullName: "Jane Doe", Email: "jane@example.com", Password: "secret123"}
	createdUser := &domain.User{ID: uuid.New(), FullName: in.FullName, Email: in.Email, PasswordHash: "hashed-secret"}
	createdWallet := &domain.Wallet{ID: uuid.New(), UserID: createdUser.ID, Balance: 0}

	hasher.EXPECT().Hash(in.Password).Return("hashed-secret", nil)
	passthroughTx(txManager)
	userRepo.EXPECT().
		Create(ctx, mock.MatchedBy(func(u domain.User) bool {
			return u.FullName == in.FullName && u.Email == in.Email && u.PasswordHash == "hashed-secret"
		})).
		Return(createdUser, nil)
	walletRepo.EXPECT().Create(ctx, createdUser.ID).Return(createdWallet, nil)

	out, err := svc.Register(ctx, in)
	require.NoError(t, err)
	assert.Equal(t, *createdUser, out.User)
	assert.Equal(t, *createdWallet, out.Wallet)
}

func TestAuthService_Register_DuplicateEmail(t *testing.T) {
	svc, userRepo, _, txManager, hasher, _ := newAuthService(t)
	ctx := context.Background()

	in := service.RegisterInput{FullName: "Jane Doe", Email: "jane@example.com", Password: "secret123"}

	hasher.EXPECT().Hash(in.Password).Return("hashed-secret", nil)
	passthroughTx(txManager)
	userRepo.EXPECT().Create(ctx, mock.Anything).Return(nil, domain.ErrEmailAlreadyExists)

	out, err := svc.Register(ctx, in)
	assert.Nil(t, out)
	assert.ErrorIs(t, err, domain.ErrEmailAlreadyExists)
}

func TestAuthService_Login_Success(t *testing.T) {
	svc, userRepo, _, _, hasher, tokens := newAuthService(t)
	ctx := context.Background()

	user := &domain.User{ID: uuid.New(), Email: "jane@example.com", PasswordHash: "hashed-secret"}

	userRepo.EXPECT().GetByEmail(ctx, user.Email).Return(user, nil)
	hasher.EXPECT().Compare(user.PasswordHash, "secret123").Return(nil)
	tokens.EXPECT().Generate(user.ID, time.Hour).Return("token123", nil)

	out, err := svc.Login(ctx, service.LoginInput{Email: user.Email, Password: "secret123"})
	require.NoError(t, err)
	assert.Equal(t, "token123", out.AccessToken)
	assert.Equal(t, int64(time.Hour.Seconds()), out.ExpiresIn)
}

func TestAuthService_Login_UserNotFound(t *testing.T) {
	svc, userRepo, _, _, _, _ := newAuthService(t)
	ctx := context.Background()

	userRepo.EXPECT().GetByEmail(ctx, "missing@example.com").Return(nil, domain.ErrUserNotFound)

	out, err := svc.Login(ctx, service.LoginInput{Email: "missing@example.com", Password: "secret123"})
	assert.Nil(t, out)
	assert.ErrorIs(t, err, domain.ErrInvalidCredentials)
}

func TestAuthService_Login_WrongPassword(t *testing.T) {
	svc, userRepo, _, _, hasher, _ := newAuthService(t)
	ctx := context.Background()

	user := &domain.User{ID: uuid.New(), Email: "jane@example.com", PasswordHash: "hashed-secret"}

	userRepo.EXPECT().GetByEmail(ctx, user.Email).Return(user, nil)
	hasher.EXPECT().Compare(user.PasswordHash, "wrong-password").Return(assert.AnError)

	out, err := svc.Login(ctx, service.LoginInput{Email: user.Email, Password: "wrong-password"})
	assert.Nil(t, out)
	assert.ErrorIs(t, err, domain.ErrInvalidCredentials)
}
