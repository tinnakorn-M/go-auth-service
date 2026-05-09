package response

import "github.com/gin-gonic/gin"

type ErrorBody struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func OK(c *gin.Context, data any) {
	c.JSON(200, gin.H{"data": data})
}

func Created(c *gin.Context, data any) {
	c.JSON(201, gin.H{"data": data})
}

func WithMeta(c *gin.Context, data any, meta any) {
	c.JSON(200, gin.H{"data": data, "meta": meta})
}

func NoContent(c *gin.Context) {
	c.Status(204)
}

func Error(c *gin.Context, statusCode int, code string, message string) {
	c.JSON(statusCode, gin.H{"error": ErrorBody{Code: code, Message: message}})
}
