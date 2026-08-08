package service

import (
	"context"
	"errors"
	"time"

	"github.com/ovinsyah/ewallet/internal/core/domain"
	"github.com/ovinsyah/ewallet/internal/core/port"
)

// AuthService implements user registration and login. It depends only on ports,
// so it can be unit tested with mocks for every collaborator.
type AuthService struct {
	userRepo   port.UserRepository
	walletRepo port.WalletRepository
	txManager  port.TxManager
	hasher     port.PasswordHasher
	tokens     port.TokenGenerator
	tokenTTL   time.Duration
}

func NewAuthService(
	userRepo port.UserRepository,
	walletRepo port.WalletRepository,
	txManager port.TxManager,
	hasher port.PasswordHasher,
	tokens port.TokenGenerator,
	tokenTTL time.Duration,
) *AuthService {
	return &AuthService{
		userRepo:   userRepo,
		walletRepo: walletRepo,
		txManager:  txManager,
		hasher:     hasher,
		tokens:     tokens,
		tokenTTL:   tokenTTL,
	}
}

type RegisterInput struct {
	FullName string
	Email    string
	Password string
}

type RegisterOutput struct {
	User   domain.User
	Wallet domain.Wallet
}

// Register creates a user and its single zero-balance wallet atomically.
func (s *AuthService) Register(ctx context.Context, in RegisterInput) (*RegisterOutput, error) {
	hashed, err := s.hasher.Hash(in.Password)
	if err != nil {
		return nil, err
	}

	var out RegisterOutput
	err = s.txManager.WithinTx(ctx, func(ctx context.Context) error {
		user, err := s.userRepo.Create(ctx, domain.User{
			FullName:     in.FullName,
			Email:        in.Email,
			PasswordHash: hashed,
		})
		if err != nil {
			return err
		}

		wallet, err := s.walletRepo.Create(ctx, user.ID)
		if err != nil {
			return err
		}

		out.User = *user
		out.Wallet = *wallet
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &out, nil
}

type LoginInput struct {
	Email    string
	Password string
}

type LoginOutput struct {
	AccessToken string
	ExpiresIn   int64 // seconds
	User        domain.User
}

// Login verifies credentials and issues a JWT access token.
func (s *AuthService) Login(ctx context.Context, in LoginInput) (*LoginOutput, error) {
	user, err := s.userRepo.GetByEmail(ctx, in.Email)
	if err != nil {
		if errors.Is(err, domain.ErrUserNotFound) {
			return nil, domain.ErrInvalidCredentials
		}
		return nil, err
	}

	if err := s.hasher.Compare(user.PasswordHash, in.Password); err != nil {
		return nil, domain.ErrInvalidCredentials
	}

	token, err := s.tokens.Generate(user.ID, s.tokenTTL)
	if err != nil {
		return nil, err
	}

	return &LoginOutput{
		AccessToken: token,
		ExpiresIn:   int64(s.tokenTTL.Seconds()),
		User:        *user,
	}, nil
}
