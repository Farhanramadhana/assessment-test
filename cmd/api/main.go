package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	_ "github.com/ovinsyah/ewallet/docs"
	httpadapter "github.com/ovinsyah/ewallet/internal/adapter/http"
	"github.com/ovinsyah/ewallet/internal/adapter/http/handler"
	"github.com/ovinsyah/ewallet/internal/adapter/repository/postgres"
	"github.com/ovinsyah/ewallet/internal/adapter/security"
	"github.com/ovinsyah/ewallet/internal/config"
	"github.com/ovinsyah/ewallet/internal/core/service"
)

// @title           E-Wallet MVP API
// @version         1.0
// @description     Simple e-wallet backend: register, top-up, transfer, balance check, transaction history.
// @host            localhost:8080
// @BasePath        /api/v1
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
func main() {
	cfg := config.Load()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("connect to database: %v", err)
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		log.Fatalf("ping database: %v", err)
	}

	userRepo := postgres.NewUserRepository(pool)
	walletRepo := postgres.NewWalletRepository(pool)
	txRepo := postgres.NewTransactionRepository(pool)
	txManager := postgres.NewTxManager(pool)

	hasher := security.NewBcryptHasher()
	tokens := security.NewJWTTokenGenerator(cfg.JWTSecret)

	authService := service.NewAuthService(userRepo, walletRepo, txManager, hasher, tokens, cfg.JWTAccessTTL)
	walletService := service.NewWalletService(walletRepo, txRepo, txManager)

	router := httpadapter.NewRouter(httpadapter.Handlers{
		Auth:   handler.NewAuthHandler(authService),
		Wallet: handler.NewWalletHandler(walletService),
	}, tokens)

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		log.Printf("listening on :%s", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server error: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("graceful shutdown failed: %v", err)
	}
}
