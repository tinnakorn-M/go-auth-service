package auth

import (
	"go-auth-service/internal/shared/apperror"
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
	group.POST("/register", h.register)
	group.POST("/login", h.login)
	group.POST("/refresh", h.refresh)
	group.POST("/logout", h.logout)
}

func (h *Handler) register(c *gin.Context) {
	var request struct {
		Email    string `json:"email" binding:"required,email"`
		Password string `json:"password" binding:"required,min=8,max=72"`
		FullName string `json:"fullName" binding:"required,min=2,max=160"`
	}

	if err := c.ShouldBindJSON(&request); err != nil {
		c.Error(apperror.BadRequest("validation_error", "invalid register payload", err))
		return
	}

	result, err := h.service.Register(c.Request.Context(), RegisterInput{
		Email:    request.Email,
		Password: request.Password,
		FullName: request.FullName,
	}, requestMeta(c))
	if err != nil {
		c.Error(err)
		return
	}

	response.Created(c, result)
}

func (h *Handler) login(c *gin.Context) {
	var request struct {
		Email    string `json:"email" binding:"required,email"`
		Password string `json:"password" binding:"required,min=8,max=72"`
	}

	if err := c.ShouldBindJSON(&request); err != nil {
		c.Error(apperror.BadRequest("validation_error", "invalid login payload", err))
		return
	}

	result, err := h.service.Login(c.Request.Context(), LoginInput{Email: request.Email, Password: request.Password}, requestMeta(c))
	if err != nil {
		c.Error(err)
		return
	}

	response.OK(c, result)
}

func (h *Handler) refresh(c *gin.Context) {
	var request struct {
		RefreshToken string `json:"refreshToken" binding:"required"`
	}

	if err := c.ShouldBindJSON(&request); err != nil {
		c.Error(apperror.BadRequest("validation_error", "invalid refresh payload", err))
		return
	}

	result, err := h.service.Refresh(c.Request.Context(), request.RefreshToken, requestMeta(c))
	if err != nil {
		c.Error(err)
		return
	}

	response.OK(c, result)
}

func (h *Handler) logout(c *gin.Context) {
	var request struct {
		RefreshToken string `json:"refreshToken" binding:"required"`
	}

	if err := c.ShouldBindJSON(&request); err != nil {
		c.Error(apperror.BadRequest("validation_error", "invalid logout payload", err))
		return
	}

	if err := h.service.Logout(c.Request.Context(), request.RefreshToken); err != nil {
		c.Error(err)
		return
	}

	response.NoContent(c)
}

func requestMeta(c *gin.Context) TokenMeta {
	return TokenMeta{IPAddress: c.ClientIP(), UserAgent: c.Request.UserAgent()}
}
