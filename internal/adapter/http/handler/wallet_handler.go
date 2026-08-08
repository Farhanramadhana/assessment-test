package handler

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/ovinsyah/ewallet/internal/adapter/http/dto"
	"github.com/ovinsyah/ewallet/internal/adapter/http/middleware"
	"github.com/ovinsyah/ewallet/internal/core/domain"
	"github.com/ovinsyah/ewallet/internal/core/service"
)

type WalletHandler struct {
	walletService *service.WalletService
}

func NewWalletHandler(walletService *service.WalletService) *WalletHandler {
	return &WalletHandler{walletService: walletService}
}

// TopUp godoc
// @Summary      Top up own wallet
// @Description  Adds the given amount to the authenticated user's wallet and logs a SUCCESS transaction.
// @Tags         wallet
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        request body dto.TopUpRequest true "Top-up payload"
// @Success      200 {object} dto.TransactionResponse
// @Failure      400 {object} dto.ErrorResponse
// @Failure      401 {object} dto.ErrorResponse
// @Router       /wallet/topup [post]
func (h *WalletHandler) TopUp(c *gin.Context) {
	userID, ok := middleware.UserIDFromContext(c)
	if !ok {
		respondError(c, domain.ErrInvalidCredentials)
		return
	}

	var req dto.TopUpRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondValidationError(c, err)
		return
	}

	tx, err := h.walletService.TopUp(c.Request.Context(), service.TopUpInput{UserID: userID, Amount: req.Amount})
	if err != nil {
		respondError(c, err)
		return
	}

	c.JSON(http.StatusOK, toTransactionResponse(tx))
}

// Transfer godoc
// @Summary      Transfer to another user's wallet
// @Description  Moves funds from the authenticated user's wallet to to_user_id's wallet, only if the balance is sufficient. Every attempt is logged; an insufficient-balance attempt still returns the logged FAILED transaction with a 422 status.
// @Tags         wallet
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        request body dto.TransferRequest true "Transfer payload"
// @Success      200 {object} dto.TransactionResponse
// @Failure      400 {object} dto.ErrorResponse
// @Failure      401 {object} dto.ErrorResponse
// @Failure      404 {object} dto.ErrorResponse "Recipient not found"
// @Failure      422 {object} dto.TransactionResponse "Insufficient balance (logged as FAILED)"
// @Router       /wallet/transfer [post]
func (h *WalletHandler) Transfer(c *gin.Context) {
	userID, ok := middleware.UserIDFromContext(c)
	if !ok {
		respondError(c, domain.ErrInvalidCredentials)
		return
	}

	var req dto.TransferRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondValidationError(c, err)
		return
	}

	toUserID, err := uuid.Parse(req.ToUserID)
	if err != nil {
		respondValidationError(c, err)
		return
	}

	tx, err := h.walletService.Transfer(c.Request.Context(), service.TransferInput{
		FromUserID: userID,
		ToUserID:   toUserID,
		Amount:     req.Amount,
	})
	if err != nil {
		if errors.Is(err, domain.ErrInsufficientBalance) && tx != nil {
			c.JSON(http.StatusUnprocessableEntity, toTransactionResponse(tx))
			return
		}
		respondError(c, err)
		return
	}

	c.JSON(http.StatusOK, toTransactionResponse(tx))
}

// GetBalance godoc
// @Summary      Check wallet balance
// @Tags         wallet
// @Security     BearerAuth
// @Produce      json
// @Success      200 {object} dto.BalanceResponse
// @Failure      401 {object} dto.ErrorResponse
// @Router       /wallet/balance [get]
func (h *WalletHandler) GetBalance(c *gin.Context) {
	userID, ok := middleware.UserIDFromContext(c)
	if !ok {
		respondError(c, domain.ErrInvalidCredentials)
		return
	}

	wallet, err := h.walletService.GetBalance(c.Request.Context(), userID)
	if err != nil {
		respondError(c, err)
		return
	}

	c.JSON(http.StatusOK, dto.BalanceResponse{WalletID: wallet.ID.String(), Balance: wallet.Balance})
}

// GetHistory godoc
// @Summary      List transaction history
// @Description  Returns a paginated list of the authenticated user's transactions, as sender or receiver.
// @Tags         wallet
// @Security     BearerAuth
// @Produce      json
// @Param        page      query int false "Page number (default 1)"
// @Param        page_size query int false "Items per page (default 10, max 100)"
// @Success      200 {object} dto.TransactionHistoryResponse
// @Failure      401 {object} dto.ErrorResponse
// @Router       /wallet/transactions [get]
func (h *WalletHandler) GetHistory(c *gin.Context) {
	userID, ok := middleware.UserIDFromContext(c)
	if !ok {
		respondError(c, domain.ErrInvalidCredentials)
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))

	result, err := h.walletService.GetHistory(c.Request.Context(), service.ListHistoryInput{
		UserID:   userID,
		Page:     page,
		PageSize: pageSize,
	})
	if err != nil {
		respondError(c, err)
		return
	}

	items := make([]dto.TransactionResponse, 0, len(result.Transactions))
	for i := range result.Transactions {
		items = append(items, toTransactionResponse(&result.Transactions[i]))
	}

	c.JSON(http.StatusOK, dto.TransactionHistoryResponse{
		Transactions: items,
		Page:         result.Page,
		PageSize:     result.PageSize,
		Total:        result.Total,
	})
}

func toTransactionResponse(tx *domain.Transaction) dto.TransactionResponse {
	var fromWalletID *string
	if tx.FromWalletID != nil {
		s := tx.FromWalletID.String()
		fromWalletID = &s
	}
	return dto.TransactionResponse{
		ID:            tx.ID.String(),
		Type:          string(tx.Type),
		Status:        string(tx.Status),
		FromWalletID:  fromWalletID,
		ToWalletID:    tx.ToWalletID.String(),
		Amount:        tx.Amount,
		FailureReason: tx.FailureReason,
		CreatedAt:     tx.CreatedAt,
	}
}
