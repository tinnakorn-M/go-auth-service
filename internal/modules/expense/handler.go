package expense

import (
	"strings"
	"time"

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
	group.POST("/trips/:tripID/expenses", h.createExpense)
	group.GET("/trips/:tripID/expenses", h.listExpenses)
	group.GET("/trips/:tripID/balances", h.getBalances)
	group.POST("/trips/:tripID/settlements", h.createSettlement)
	group.GET("/trips/:tripID/settlements", h.listSettlements)
}

func (h *Handler) createExpense(c *gin.Context) {
	var request struct {
		Title        string `json:"title" binding:"required,min=2,max=180"`
		Description  string `json:"description" binding:"omitempty,max=1000"`
		AmountCents  int64  `json:"amountCents" binding:"required,min=1"`
		Currency     string `json:"currency" binding:"required,len=3"`
		SplitMode    string `json:"splitMode" binding:"required,oneof=equal custom"`
		IncurredAt   string `json:"incurredAt" binding:"required"`
		Participants []struct {
			UserID           string `json:"userId" binding:"required"`
			ShareAmountCents int64  `json:"shareAmountCents"`
		} `json:"participants"`
	}

	if err := c.ShouldBindJSON(&request); err != nil {
		c.Error(apperror.BadRequest("validation_error", "invalid expense payload", err))
		return
	}

	incurredAt, err := time.Parse(time.RFC3339, request.IncurredAt)
	if err != nil {
		c.Error(apperror.BadRequest("validation_error", "incurredAt must be RFC3339", err))
		return
	}

	participants := make([]SplitInput, 0, len(request.Participants))
	for _, participant := range request.Participants {
		participants = append(participants, SplitInput{UserID: participant.UserID, ShareAmountCents: participant.ShareAmountCents})
	}

	expense, err := h.service.CreateExpense(c.Request.Context(), sharedmiddleware.CurrentUserID(c), c.Param("tripID"), CreateExpenseInput{
		Title:        request.Title,
		Description:  request.Description,
		AmountCents:  request.AmountCents,
		Currency:     strings.ToUpper(request.Currency),
		SplitMode:    request.SplitMode,
		Participants: participants,
		IncurredAt:   incurredAt,
	})
	if err != nil {
		c.Error(err)
		return
	}

	response.Created(c, expense)
}

func (h *Handler) listExpenses(c *gin.Context) {
	params := pagination.FromRequest(c)
	items, total, err := h.service.ListExpenses(c.Request.Context(), sharedmiddleware.CurrentUserID(c), c.Param("tripID"), params.Limit, params.Offset)
	if err != nil {
		c.Error(err)
		return
	}

	response.WithMeta(c, items, pagination.BuildMeta(params, total))
}

func (h *Handler) getBalances(c *gin.Context) {
	balances, err := h.service.GetBalances(c.Request.Context(), sharedmiddleware.CurrentUserID(c), c.Param("tripID"))
	if err != nil {
		c.Error(err)
		return
	}

	response.OK(c, balances)
}

func (h *Handler) createSettlement(c *gin.Context) {
	var request struct {
		ToUserID    string `json:"toUserId" binding:"required"`
		AmountCents int64  `json:"amountCents" binding:"required,min=1"`
		Currency    string `json:"currency" binding:"required,len=3"`
	}

	if err := c.ShouldBindJSON(&request); err != nil {
		c.Error(apperror.BadRequest("validation_error", "invalid settlement payload", err))
		return
	}

	settlement, err := h.service.RecordSettlement(c.Request.Context(), c.Param("tripID"), sharedmiddleware.CurrentUserID(c), request.ToUserID, request.AmountCents, strings.ToUpper(request.Currency))
	if err != nil {
		c.Error(err)
		return
	}

	response.Created(c, settlement)
}

func (h *Handler) listSettlements(c *gin.Context) {
	settlements, err := h.service.ListSettlements(c.Request.Context(), sharedmiddleware.CurrentUserID(c), c.Param("tripID"))
	if err != nil {
		c.Error(err)
		return
	}

	response.OK(c, settlements)
}
