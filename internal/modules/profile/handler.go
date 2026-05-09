package profile

import (
	"go-auth-service/internal/shared/apperror"
	sharedmiddleware "go-auth-service/internal/shared/middleware"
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
	group.GET("/me", h.getProfile)
	group.PUT("/me", h.updateProfile)
	group.POST("/me/avatar", h.uploadAvatar)
}

func (h *Handler) getProfile(c *gin.Context) {
	profile, err := h.service.Get(c.Request.Context(), sharedmiddleware.CurrentUserID(c))
	if err != nil {
		c.Error(err)
		return
	}

	response.OK(c, profile)
}

func (h *Handler) updateProfile(c *gin.Context) {
	var request struct {
		FullName string `json:"fullName" binding:"required,min=2,max=160"`
		Bio      string `json:"bio" binding:"omitempty,max=500"`
	}

	if err := c.ShouldBindJSON(&request); err != nil {
		c.Error(apperror.BadRequest("validation_error", "invalid profile payload", err))
		return
	}

	profile, err := h.service.Update(c.Request.Context(), sharedmiddleware.CurrentUserID(c), request.FullName, request.Bio)
	if err != nil {
		c.Error(err)
		return
	}

	response.OK(c, profile)
}

func (h *Handler) uploadAvatar(c *gin.Context) {
	fileHeader, err := c.FormFile("avatar")
	if err != nil {
		c.Error(apperror.BadRequest("validation_error", "avatar file is required", err))
		return
	}

	profile, err := h.service.UploadAvatar(c.Request.Context(), sharedmiddleware.CurrentUserID(c), fileHeader)
	if err != nil {
		c.Error(err)
		return
	}

	response.OK(c, profile)
}
