package trip

import (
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
	group.POST("/trips", h.createTrip)
	group.GET("/trips", h.listTrips)
	group.GET("/trips/:tripID", h.getTrip)
	group.POST("/trips/:tripID/join", h.joinTrip)
	group.POST("/trips/:tripID/leave", h.leaveTrip)
	group.GET("/trips/:tripID/members", h.listMembers)
	group.POST("/trips/:tripID/itinerary", h.addItineraryItem)
	group.GET("/trips/:tripID/itinerary", h.listItinerary)
	group.PUT("/trips/:tripID/itinerary/:itemID", h.updateItineraryItem)
	group.DELETE("/trips/:tripID/itinerary/:itemID", h.deleteItineraryItem)
}

func (h *Handler) createTrip(c *gin.Context) {
	var request struct {
		Name        string `json:"name" binding:"required,min=3,max=180"`
		Description string `json:"description" binding:"omitempty,max=1000"`
		Destination string `json:"destination" binding:"required,max=255"`
		Visibility  string `json:"visibility" binding:"required,oneof=public private"`
		StartDate   string `json:"startDate" binding:"required"`
		EndDate     string `json:"endDate" binding:"required"`
	}

	if err := c.ShouldBindJSON(&request); err != nil {
		c.Error(apperror.BadRequest("validation_error", "invalid create trip payload", err))
		return
	}

	startDate, err := parseTime(request.StartDate)
	if err != nil {
		c.Error(apperror.BadRequest("validation_error", "startDate must be RFC3339", err))
		return
	}

	endDate, err := parseTime(request.EndDate)
	if err != nil {
		c.Error(apperror.BadRequest("validation_error", "endDate must be RFC3339", err))
		return
	}

	trip, err := h.service.CreateTrip(c.Request.Context(), sharedmiddleware.CurrentUserID(c), CreateTripInput{
		Name:        request.Name,
		Description: request.Description,
		Destination: request.Destination,
		Visibility:  request.Visibility,
		StartDate:   startDate,
		EndDate:     endDate,
	})
	if err != nil {
		c.Error(err)
		return
	}

	response.Created(c, trip)
}

func (h *Handler) listTrips(c *gin.Context) {
	params := pagination.FromRequest(c)
	items, total, err := h.service.ListTrips(
		c.Request.Context(),
		sharedmiddleware.CurrentUserID(c),
		c.Query("q"),
		c.Query("role"),
		c.Query("visibility"),
		params.Limit,
		params.Offset,
	)
	if err != nil {
		c.Error(err)
		return
	}

	response.WithMeta(c, items, pagination.BuildMeta(params, total))
}

func (h *Handler) getTrip(c *gin.Context) {
	trip, err := h.service.GetTrip(c.Request.Context(), sharedmiddleware.CurrentUserID(c), c.Param("tripID"))
	if err != nil {
		c.Error(err)
		return
	}

	response.OK(c, trip)
}

func (h *Handler) joinTrip(c *gin.Context) {
	var request struct {
		InviteCode string `json:"inviteCode"`
	}

	if err := c.ShouldBindJSON(&request); err != nil && err.Error() != "EOF" {
		c.Error(apperror.BadRequest("validation_error", "invalid join payload", err))
		return
	}

	trip, err := h.service.JoinTrip(c.Request.Context(), sharedmiddleware.CurrentUserID(c), c.Param("tripID"), request.InviteCode)
	if err != nil {
		c.Error(err)
		return
	}

	response.OK(c, trip)
}

func (h *Handler) leaveTrip(c *gin.Context) {
	if err := h.service.LeaveTrip(c.Request.Context(), sharedmiddleware.CurrentUserID(c), c.Param("tripID")); err != nil {
		c.Error(err)
		return
	}

	response.NoContent(c)
}

func (h *Handler) listMembers(c *gin.Context) {
	members, err := h.service.ListMembers(c.Request.Context(), sharedmiddleware.CurrentUserID(c), c.Param("tripID"))
	if err != nil {
		c.Error(err)
		return
	}

	response.OK(c, members)
}

func (h *Handler) addItineraryItem(c *gin.Context) {
	input, err := bindItineraryPayload(c)
	if err != nil {
		c.Error(err)
		return
	}

	item, err := h.service.AddItineraryItem(c.Request.Context(), sharedmiddleware.CurrentUserID(c), c.Param("tripID"), *input)
	if err != nil {
		c.Error(err)
		return
	}

	response.Created(c, item)
}

func (h *Handler) listItinerary(c *gin.Context) {
	items, err := h.service.ListItinerary(c.Request.Context(), sharedmiddleware.CurrentUserID(c), c.Param("tripID"))
	if err != nil {
		c.Error(err)
		return
	}

	response.OK(c, items)
}

func (h *Handler) updateItineraryItem(c *gin.Context) {
	input, err := bindItineraryPayload(c)
	if err != nil {
		c.Error(err)
		return
	}

	item, err := h.service.UpdateItineraryItem(c.Request.Context(), sharedmiddleware.CurrentUserID(c), c.Param("tripID"), c.Param("itemID"), *input)
	if err != nil {
		c.Error(err)
		return
	}

	response.OK(c, item)
}

func (h *Handler) deleteItineraryItem(c *gin.Context) {
	if err := h.service.DeleteItineraryItem(c.Request.Context(), sharedmiddleware.CurrentUserID(c), c.Param("tripID"), c.Param("itemID")); err != nil {
		c.Error(err)
		return
	}

	response.NoContent(c)
}

func bindItineraryPayload(c *gin.Context) (*UpdateItineraryInput, error) {
	var request struct {
		Title       string   `json:"title" binding:"required,min=2,max=180"`
		Description string   `json:"description" binding:"omitempty,max=1000"`
		PlaceName   string   `json:"placeName" binding:"required,max=255"`
		Address     string   `json:"address" binding:"omitempty,max=500"`
		Latitude    *float64 `json:"latitude"`
		Longitude   *float64 `json:"longitude"`
		StartTime   string   `json:"startTime" binding:"required"`
		EndTime     string   `json:"endTime" binding:"required"`
		SortOrder   int      `json:"sortOrder" binding:"min=0,max=999"`
	}

	if err := c.ShouldBindJSON(&request); err != nil {
		return nil, apperror.BadRequest("validation_error", "invalid itinerary payload", err)
	}

	startTime, err := parseTime(request.StartTime)
	if err != nil {
		return nil, apperror.BadRequest("validation_error", "startTime must be RFC3339", err)
	}

	endTime, err := parseTime(request.EndTime)
	if err != nil {
		return nil, apperror.BadRequest("validation_error", "endTime must be RFC3339", err)
	}

	return &UpdateItineraryInput{
		Title:       request.Title,
		Description: request.Description,
		PlaceName:   request.PlaceName,
		Address:     request.Address,
		Latitude:    request.Latitude,
		Longitude:   request.Longitude,
		StartTime:   startTime,
		EndTime:     endTime,
		SortOrder:   request.SortOrder,
	}, nil
}

func parseTime(raw string) (time.Time, error) {
	return time.Parse(time.RFC3339, raw)
}
