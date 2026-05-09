package middleware

import (
	"strings"

	"go-auth-service/internal/shared/authn"
	"go-auth-service/internal/shared/response"

	"github.com/gin-gonic/gin"
)

const (
	ContextUserIDKey = "userID"
	ContextEmailKey  = "userEmail"
)

func Auth(tokenManager *authn.TokenManager) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			response.Error(c, 401, "unauthorized", "missing or invalid authorization header")
			c.Abort()
			return
		}

		claims, err := tokenManager.ParseAccessToken(parts[1])
		if err != nil {
			response.Error(c, 401, "unauthorized", "invalid access token")
			c.Abort()
			return
		}

		c.Set(ContextUserIDKey, claims.UserID)
		c.Set(ContextEmailKey, claims.Email)
		c.Next()
	}
}

func CurrentUserID(c *gin.Context) string {
	value, _ := c.Get(ContextUserIDKey)
	userID, _ := value.(string)
	return userID
}
