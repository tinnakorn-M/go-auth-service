package chat

import (
	"strings"

	"go-auth-service/internal/shared/apperror"
	sharedmiddleware "go-auth-service/internal/shared/middleware"
	"go-auth-service/internal/shared/pagination"
	"go-auth-service/internal/shared/response"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) RegisterRoutes(group *gin.RouterGroup) {
	group.POST("/trips/:tripID/messages", h.createMessage)
	group.GET("/trips/:tripID/messages", h.listMessages)
}

func (h *Handler) createMessage(c *gin.Context) {
	var request struct {
		Content string `json:"content" binding:"required,min=1,max=2000"`
	}

	if err := c.ShouldBindJSON(&request); err != nil {
		c.Error(apperror.BadRequest("validation_error", "invalid message payload", err))
		return
	}

	message, err := h.service.CreateMessage(c.Request.Context(), c.Param("tripID"), sharedmiddleware.CurrentUserID(c), strings.TrimSpace(request.Content))
	if err != nil {
		c.Error(err)
		return
	}

	response.Created(c, message)
}

func (h *Handler) listMessages(c *gin.Context) {
	params := pagination.FromRequest(c)
	messages, total, err := h.service.ListMessages(c.Request.Context(), c.Param("tripID"), sharedmiddleware.CurrentUserID(c), params.Limit, params.Offset)
	if err != nil {
		c.Error(err)
		return
	}

	response.WithMeta(c, messages, pagination.BuildMeta(params, total))
}
