package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/ovinsyah/ewallet/internal/adapter/http/dto"
	"github.com/ovinsyah/ewallet/internal/core/port"
)

const userIDContextKey = "userID"

// Auth validates the Bearer JWT and stores the authenticated user ID in the context.
func Auth(tokens port.TokenGenerator) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		parts := strings.SplitN(header, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") || parts[1] == "" {
			unauthorized(c)
			return
		}

		claims, err := tokens.Parse(parts[1])
		if err != nil {
			unauthorized(c)
			return
		}

		c.Set(userIDContextKey, claims.UserID)
		c.Next()
	}
}

// UserIDFromContext retrieves the authenticated user ID set by Auth.
func UserIDFromContext(c *gin.Context) (uuid.UUID, bool) {
	v, ok := c.Get(userIDContextKey)
	if !ok {
		return uuid.UUID{}, false
	}
	id, ok := v.(uuid.UUID)
	return id, ok
}

func unauthorized(c *gin.Context) {
	c.AbortWithStatusJSON(http.StatusUnauthorized, dto.ErrorResponse{
		Error: dto.ErrorBody{Code: "UNAUTHORIZED", Message: "missing or invalid access token"},
	})
}
