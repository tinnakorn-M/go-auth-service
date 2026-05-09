package middleware

import (
	"log/slog"

	"go-auth-service/internal/shared/apperror"
	"go-auth-service/internal/shared/response"

	"github.com/gin-gonic/gin"
)

func ErrorHandler(logger *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()

		if len(c.Errors) == 0 {
			return
		}

		err := c.Errors.Last().Err
		if appErr, ok := apperror.As(err); ok {
			response.Error(c, appErr.StatusCode, appErr.Code, appErr.Message)
			return
		}

		logger.Error("unhandled_error", slog.String("error", err.Error()))
		response.Error(c, 500, "internal_error", "internal server error")
	}
}
