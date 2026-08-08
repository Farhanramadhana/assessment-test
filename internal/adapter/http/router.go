package http

import (
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	"github.com/ovinsyah/ewallet/internal/adapter/http/handler"
	"github.com/ovinsyah/ewallet/internal/adapter/http/middleware"
	"github.com/ovinsyah/ewallet/internal/core/port"
)

type Handlers struct {
	Auth   *handler.AuthHandler
	Wallet *handler.WalletHandler
}

func NewRouter(h Handlers, tokens port.TokenGenerator) *gin.Engine {
	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery())

	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	v1 := r.Group("/api/v1")
	{
		auth := v1.Group("/auth")
		auth.POST("/register", h.Auth.Register)
		auth.POST("/login", h.Auth.Login)

		wallet := v1.Group("/wallet")
		wallet.Use(middleware.Auth(tokens))
		wallet.POST("/topup", h.Wallet.TopUp)
		wallet.POST("/transfer", h.Wallet.Transfer)
		wallet.GET("/balance", h.Wallet.GetBalance)
		wallet.GET("/transactions", h.Wallet.GetHistory)
	}

	return r
}
