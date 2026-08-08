package handler

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/ovinsyah/ewallet/internal/adapter/http/dto"
	"github.com/ovinsyah/ewallet/internal/core/domain"
)

func respondError(c *gin.Context, err error) {
	status, code := mapError(err)
	c.JSON(status, dto.ErrorResponse{Error: dto.ErrorBody{Code: code, Message: err.Error()}})
}

func respondValidationError(c *gin.Context, err error) {
	c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: dto.ErrorBody{Code: "VALIDATION_ERROR", Message: err.Error()}})
}

func mapError(err error) (int, string) {
	switch {
	case errors.Is(err, domain.ErrEmailAlreadyExists):
		return http.StatusConflict, "EMAIL_ALREADY_EXISTS"
	case errors.Is(err, domain.ErrInvalidCredentials):
		return http.StatusUnauthorized, "INVALID_CREDENTIALS"
	case errors.Is(err, domain.ErrUserNotFound), errors.Is(err, domain.ErrWalletNotFound):
		return http.StatusNotFound, "NOT_FOUND"
	case errors.Is(err, domain.ErrInsufficientBalance):
		return http.StatusUnprocessableEntity, "INSUFFICIENT_BALANCE"
	case errors.Is(err, domain.ErrInvalidAmount), errors.Is(err, domain.ErrSelfTransfer):
		return http.StatusBadRequest, "BAD_REQUEST"
	default:
		return http.StatusInternalServerError, "INTERNAL_ERROR"
	}
}
