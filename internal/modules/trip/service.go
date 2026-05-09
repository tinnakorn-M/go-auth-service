package trip

import (
	"context"
	"fmt"
	"strings"
	"time"

	"go-auth-service/internal/domain"
	"go-auth-service/internal/repository"
	"go-auth-service/internal/shared/apperror"
	"go-auth-service/internal/shared/cache"

	gonanoid "github.com/matoous/go-nanoid/v2"
)

type CreateTripInput struct {
	Name        string
	Description string
	Destination string
	Visibility  string
	StartDate   time.Time
	EndDate     time.Time
}

type UpdateItineraryInput struct {
	Title       string
	Description string
	PlaceName   string
	Address     string
	Latitude    *float64
	Longitude   *float64
	StartTime   time.Time
	EndTime     time.Time
	SortOrder   int
}

type TripPayload struct {
	ID          string          `json:"id"`
	Name        string          `json:"name"`
	Description string          `json:"description"`
	Destination string          `json:"destination"`
	Visibility  string          `json:"visibility"`
	InviteCode  string          `json:"inviteCode"`
	OwnerID     string          `json:"ownerId"`
	StartDate   time.Time       `json:"startDate"`
	EndDate     time.Time       `json:"endDate"`
	CreatedAt   time.Time       `json:"createdAt"`
	Members     []MemberPayload `json:"members,omitempty"`
}

type MemberPayload struct {
	UserID    string    `json:"userId"`
	Email     string    `json:"email"`
	FullName  string    `json:"fullName"`
	AvatarURL string    `json:"avatarUrl"`
	Role      string    `json:"role"`
	JoinedAt  time.Time `json:"joinedAt"`
}

type ItineraryPayload struct {
	ID          string    `json:"id"`
	TripID      string    `json:"tripId"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	PlaceName   string    `json:"placeName"`
	Address     string    `json:"address"`
	Latitude    *float64  `json:"latitude,omitempty"`
	Longitude   *float64  `json:"longitude,omitempty"`
	StartTime   time.Time `json:"startTime"`
	EndTime     time.Time `json:"endTime"`
	SortOrder   int       `json:"sortOrder"`
	CreatedByID string    `json:"createdById"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

type Service struct {
	trips repository.TripRepository
	users repository.UserRepository
	cache cache.Cache
}

func NewService(trips repository.TripRepository, users repository.UserRepository, cache cache.Cache) *Service {
	return &Service{trips: trips, users: users, cache: cache}
}

func (s *Service) CreateTrip(ctx context.Context, userID string, input CreateTripInput) (*TripPayload, error) {
	if input.EndDate.Before(input.StartDate) {
		return nil, apperror.BadRequest("validation_error", "endDate must be after startDate", nil)
	}

	inviteCode, err := gonanoid.Generate("ABCDEFGHJKLMNPQRSTUVWXYZ23456789", 8)
	if err != nil {
		return nil, apperror.Internal("failed to generate invite code", err)
	}

	trip := &domain.Trip{
		Name:        strings.TrimSpace(input.Name),
		Description: strings.TrimSpace(input.Description),
		Destination: strings.TrimSpace(input.Destination),
		Visibility:  input.Visibility,
		InviteCode:  inviteCode,
		OwnerID:     userID,
		StartDate:   input.StartDate,
		EndDate:     input.EndDate,
	}

	owner := &domain.TripMember{UserID: userID, Role: domain.TripRoleOwner, JoinedAt: time.Now().UTC()}
	if err := s.trips.Create(ctx, trip, owner); err != nil {
		return nil, apperror.Internal("failed to create trip", err)
	}

	return s.GetTrip(ctx, userID, trip.ID)
}

func (s *Service) ListTrips(ctx context.Context, userID string, search string, role string, visibility string, limit int, offset int) ([]TripPayload, int64, error) {
	trips, total, err := s.trips.List(ctx, repository.TripFilter{UserID: userID, Search: strings.TrimSpace(search), Role: role, Visibility: visibility, Limit: limit, Offset: offset})
	if err != nil {
		return nil, 0, apperror.Internal("failed to list trips", err)
	}

	items := make([]TripPayload, 0, len(trips))
	for _, trip := range trips {
		items = append(items, TripPayload{
			ID:          trip.ID,
			Name:        trip.Name,
			Description: trip.Description,
			Destination: trip.Destination,
			Visibility:  trip.Visibility,
			InviteCode:  trip.InviteCode,
			OwnerID:     trip.OwnerID,
			StartDate:   trip.StartDate,
			EndDate:     trip.EndDate,
			CreatedAt:   trip.CreatedAt,
		})
	}

	return items, total, nil
}

func (s *Service) GetTrip(ctx context.Context, userID string, tripID string) (*TripPayload, error) {
	if _, err := s.ensureMembership(ctx, tripID, userID); err != nil {
		return nil, err
	}

	cacheKey := "trip:" + tripID
	var cached TripPayload
	if found, _ := s.cache.Get(ctx, cacheKey, &cached); found {
		return &cached, nil
	}

	trip, err := s.trips.GetByID(ctx, tripID)
	if err != nil {
		if repository.IsNotFound(err) {
			return nil, apperror.NotFound("trip")
		}

		return nil, apperror.Internal("failed to load trip", err)
	}

	members, err := s.memberPayloads(ctx, tripID)
	if err != nil {
		return nil, err
	}

	payload := &TripPayload{
		ID:          trip.ID,
		Name:        trip.Name,
		Description: trip.Description,
		Destination: trip.Destination,
		Visibility:  trip.Visibility,
		InviteCode:  trip.InviteCode,
		OwnerID:     trip.OwnerID,
		StartDate:   trip.StartDate,
		EndDate:     trip.EndDate,
		CreatedAt:   trip.CreatedAt,
		Members:     members,
	}

	_ = s.cache.Set(ctx, cacheKey, payload, 2*time.Minute)
	return payload, nil
}

func (s *Service) JoinTrip(ctx context.Context, userID string, tripID string, inviteCode string) (*TripPayload, error) {
	trip, err := s.trips.GetByID(ctx, tripID)
	if err != nil {
		if repository.IsNotFound(err) {
			return nil, apperror.NotFound("trip")
		}

		return nil, apperror.Internal("failed to load trip", err)
	}

	if _, err := s.trips.GetMember(ctx, tripID, userID); err == nil {
		return nil, apperror.Conflict("user already joined the trip", nil)
	}

	if trip.Visibility == domain.TripVisibilityPrivate && strings.TrimSpace(inviteCode) != trip.InviteCode {
		return nil, apperror.Forbidden("valid invite code is required to join this trip")
	}

	member := &domain.TripMember{TripID: tripID, UserID: userID, Role: domain.TripRoleMember, JoinedAt: time.Now().UTC()}
	if err := s.trips.AddMember(ctx, member); err != nil {
		return nil, apperror.Internal("failed to join trip", err)
	}

	_ = s.cache.Delete(ctx, "trip:"+tripID)
	return s.GetTrip(ctx, userID, tripID)
}

func (s *Service) LeaveTrip(ctx context.Context, userID string, tripID string) error {
	member, err := s.ensureMembership(ctx, tripID, userID)
	if err != nil {
		return err
	}

	if member.Role == domain.TripRoleOwner {
		return apperror.Forbidden("trip owner cannot leave without transferring ownership")
	}

	if err := s.trips.RemoveMember(ctx, tripID, userID); err != nil {
		return apperror.Internal("failed to leave trip", err)
	}

	_ = s.cache.Delete(ctx, "trip:"+tripID)
	return nil
}

func (s *Service) ListMembers(ctx context.Context, userID string, tripID string) ([]MemberPayload, error) {
	if _, err := s.ensureMembership(ctx, tripID, userID); err != nil {
		return nil, err
	}

	return s.memberPayloads(ctx, tripID)
}

func (s *Service) AddItineraryItem(ctx context.Context, userID string, tripID string, input UpdateItineraryInput) (*ItineraryPayload, error) {
	if _, err := s.ensureMembership(ctx, tripID, userID); err != nil {
		return nil, err
	}

	if input.EndTime.Before(input.StartTime) {
		return nil, apperror.BadRequest("validation_error", "endTime must be after startTime", nil)
	}

	item := &domain.ItineraryItem{
		TripID:      tripID,
		Title:       strings.TrimSpace(input.Title),
		Description: strings.TrimSpace(input.Description),
		PlaceName:   strings.TrimSpace(input.PlaceName),
		Address:     strings.TrimSpace(input.Address),
		Latitude:    input.Latitude,
		Longitude:   input.Longitude,
		StartTime:   input.StartTime,
		EndTime:     input.EndTime,
		SortOrder:   input.SortOrder,
		CreatedByID: userID,
	}

	if err := s.trips.CreateItineraryItem(ctx, item); err != nil {
		return nil, apperror.Internal("failed to add itinerary item", err)
	}

	_ = s.cache.Delete(ctx, "trip:"+tripID)
	payload := toItineraryPayload(item)
	return &payload, nil
}

func (s *Service) ListItinerary(ctx context.Context, userID string, tripID string) ([]ItineraryPayload, error) {
	if _, err := s.ensureMembership(ctx, tripID, userID); err != nil {
		return nil, err
	}

	items, err := s.trips.ListItinerary(ctx, tripID)
	if err != nil {
		return nil, apperror.Internal("failed to load itinerary", err)
	}

	payloads := make([]ItineraryPayload, 0, len(items))
	for _, item := range items {
		payloads = append(payloads, toItineraryPayload(&item))
	}

	return payloads, nil
}

func (s *Service) UpdateItineraryItem(ctx context.Context, userID string, tripID string, itemID string, input UpdateItineraryInput) (*ItineraryPayload, error) {
	if _, err := s.ensureMembership(ctx, tripID, userID); err != nil {
		return nil, err
	}

	item, err := s.trips.GetItineraryItem(ctx, tripID, itemID)
	if err != nil {
		if repository.IsNotFound(err) {
			return nil, apperror.NotFound("itinerary item")
		}

		return nil, apperror.Internal("failed to load itinerary item", err)
	}

	item.Title = strings.TrimSpace(input.Title)
	item.Description = strings.TrimSpace(input.Description)
	item.PlaceName = strings.TrimSpace(input.PlaceName)
	item.Address = strings.TrimSpace(input.Address)
	item.Latitude = input.Latitude
	item.Longitude = input.Longitude
	item.StartTime = input.StartTime
	item.EndTime = input.EndTime
	item.SortOrder = input.SortOrder

	if err := s.trips.UpdateItineraryItem(ctx, item); err != nil {
		return nil, apperror.Internal("failed to update itinerary item", err)
	}

	_ = s.cache.Delete(ctx, "trip:"+tripID)
	payload := toItineraryPayload(item)
	return &payload, nil
}

func (s *Service) DeleteItineraryItem(ctx context.Context, userID string, tripID string, itemID string) error {
	if _, err := s.ensureMembership(ctx, tripID, userID); err != nil {
		return err
	}

	if err := s.trips.DeleteItineraryItem(ctx, tripID, itemID); err != nil {
		if repository.IsNotFound(err) {
			return apperror.NotFound("itinerary item")
		}

		return apperror.Internal("failed to delete itinerary item", err)
	}

	_ = s.cache.Delete(ctx, "trip:"+tripID)
	return nil
}

func (s *Service) ensureMembership(ctx context.Context, tripID string, userID string) (*domain.TripMember, error) {
	member, err := s.trips.GetMember(ctx, tripID, userID)
	if err != nil {
		if repository.IsNotFound(err) {
			return nil, apperror.Forbidden("user is not a member of this trip")
		}

		return nil, apperror.Internal("failed to verify trip membership", err)
	}

	return member, nil
}

func (s *Service) memberPayloads(ctx context.Context, tripID string) ([]MemberPayload, error) {
	members, err := s.trips.ListMembers(ctx, tripID)
	if err != nil {
		return nil, apperror.Internal("failed to load trip members", err)
	}

	payloads := make([]MemberPayload, 0, len(members))
	for _, member := range members {
		user, err := s.users.GetByID(ctx, member.UserID)
		if err != nil {
			return nil, apperror.Internal("failed to load trip member profile", err)
		}

		payloads = append(payloads, MemberPayload{
			UserID:    user.ID,
			Email:     user.Email,
			FullName:  user.FullName,
			AvatarURL: user.AvatarURL,
			Role:      member.Role,
			JoinedAt:  member.JoinedAt,
		})
	}

	return payloads, nil
}

func toItineraryPayload(item *domain.ItineraryItem) ItineraryPayload {
	return ItineraryPayload{
		ID:          item.ID,
		TripID:      item.TripID,
		Title:       item.Title,
		Description: item.Description,
		PlaceName:   item.PlaceName,
		Address:     item.Address,
		Latitude:    item.Latitude,
		Longitude:   item.Longitude,
		StartTime:   item.StartTime,
		EndTime:     item.EndTime,
		SortOrder:   item.SortOrder,
		CreatedByID: item.CreatedByID,
		CreatedAt:   item.CreatedAt,
		UpdatedAt:   item.UpdatedAt,
	}
}

func cacheTripKey(tripID string) string {
	return fmt.Sprintf("trip:%s", tripID)
}
