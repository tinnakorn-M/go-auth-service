package repository

import (
	"context"
	"strings"

	"go-auth-service/internal/domain"

	"gorm.io/gorm"
)

type TripFilter struct {
	UserID     string
	Search     string
	Role       string
	Visibility string
	Limit      int
	Offset     int
}

type TripRepository interface {
	Create(ctx context.Context, trip *domain.Trip, owner *domain.TripMember) error
	GetByID(ctx context.Context, tripID string) (*domain.Trip, error)
	List(ctx context.Context, filter TripFilter) ([]domain.Trip, int64, error)
	AddMember(ctx context.Context, member *domain.TripMember) error
	GetMember(ctx context.Context, tripID string, userID string) (*domain.TripMember, error)
	RemoveMember(ctx context.Context, tripID string, userID string) error
	ListMembers(ctx context.Context, tripID string) ([]domain.TripMember, error)
	CreateItineraryItem(ctx context.Context, item *domain.ItineraryItem) error
	ListItinerary(ctx context.Context, tripID string) ([]domain.ItineraryItem, error)
	GetItineraryItem(ctx context.Context, tripID string, itemID string) (*domain.ItineraryItem, error)
	UpdateItineraryItem(ctx context.Context, item *domain.ItineraryItem) error
	DeleteItineraryItem(ctx context.Context, tripID string, itemID string) error
}

type GormTripRepository struct {
	db *gorm.DB
}

func NewGormTripRepository(db *gorm.DB) *GormTripRepository {
	return &GormTripRepository{db: db}
}

func (r *GormTripRepository) Create(ctx context.Context, trip *domain.Trip, owner *domain.TripMember) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(trip).Error; err != nil {
			return err
		}

		owner.TripID = trip.ID
		return tx.Create(owner).Error
	})
}

func (r *GormTripRepository) GetByID(ctx context.Context, tripID string) (*domain.Trip, error) {
	var trip domain.Trip
	if err := r.db.WithContext(ctx).First(&trip, "id = ?", tripID).Error; err != nil {
		return nil, err
	}

	return &trip, nil
}

func (r *GormTripRepository) List(ctx context.Context, filter TripFilter) ([]domain.Trip, int64, error) {
	query := r.db.WithContext(ctx).
		Model(&domain.Trip{}).
		Joins("JOIN trip_members ON trip_members.trip_id = trips.id").
		Where("trip_members.user_id = ?", filter.UserID)

	if filter.Search != "" {
		search := "%" + strings.ToLower(filter.Search) + "%"
		query = query.Where("LOWER(trips.name) LIKE ? OR LOWER(trips.destination) LIKE ?", search, search)
	}

	if filter.Role != "" {
		query = query.Where("trip_members.role = ?", filter.Role)
	}

	if filter.Visibility != "" {
		query = query.Where("trips.visibility = ?", filter.Visibility)
	}

	var count int64
	if err := query.Count(&count).Error; err != nil {
		return nil, 0, err
	}

	var trips []domain.Trip
	err := query.
		Order("trips.start_date ASC").
		Limit(filter.Limit).
		Offset(filter.Offset).
		Find(&trips).Error

	return trips, count, err
}

func (r *GormTripRepository) AddMember(ctx context.Context, member *domain.TripMember) error {
	return r.db.WithContext(ctx).Create(member).Error
}

func (r *GormTripRepository) GetMember(ctx context.Context, tripID string, userID string) (*domain.TripMember, error) {
	var member domain.TripMember
	if err := r.db.WithContext(ctx).Where("trip_id = ? AND user_id = ?", tripID, userID).First(&member).Error; err != nil {
		return nil, err
	}

	return &member, nil
}

func (r *GormTripRepository) RemoveMember(ctx context.Context, tripID string, userID string) error {
	result := r.db.WithContext(ctx).Where("trip_id = ? AND user_id = ?", tripID, userID).Delete(&domain.TripMember{})
	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return nil
}

func (r *GormTripRepository) ListMembers(ctx context.Context, tripID string) ([]domain.TripMember, error) {
	var members []domain.TripMember
	err := r.db.WithContext(ctx).Where("trip_id = ?", tripID).Order("joined_at ASC").Find(&members).Error
	return members, err
}

func (r *GormTripRepository) CreateItineraryItem(ctx context.Context, item *domain.ItineraryItem) error {
	return r.db.WithContext(ctx).Create(item).Error
}

func (r *GormTripRepository) ListItinerary(ctx context.Context, tripID string) ([]domain.ItineraryItem, error) {
	var items []domain.ItineraryItem
	err := r.db.WithContext(ctx).
		Where("trip_id = ? AND deleted_at IS NULL", tripID).
		Order("start_time ASC, sort_order ASC").
		Find(&items).Error
	return items, err
}

func (r *GormTripRepository) GetItineraryItem(ctx context.Context, tripID string, itemID string) (*domain.ItineraryItem, error) {
	var item domain.ItineraryItem
	if err := r.db.WithContext(ctx).Where("trip_id = ? AND id = ? AND deleted_at IS NULL", tripID, itemID).First(&item).Error; err != nil {
		return nil, err
	}

	return &item, nil
}

func (r *GormTripRepository) UpdateItineraryItem(ctx context.Context, item *domain.ItineraryItem) error {
	return r.db.WithContext(ctx).Model(&domain.ItineraryItem{}).
		Where("trip_id = ? AND id = ? AND deleted_at IS NULL", item.TripID, item.ID).
		Updates(map[string]any{
			"title":       item.Title,
			"description": item.Description,
			"place_name":  item.PlaceName,
			"address":     item.Address,
			"latitude":    item.Latitude,
			"longitude":   item.Longitude,
			"start_time":  item.StartTime,
			"end_time":    item.EndTime,
			"sort_order":  item.SortOrder,
		}).Error
}

func (r *GormTripRepository) DeleteItineraryItem(ctx context.Context, tripID string, itemID string) error {
	result := r.db.WithContext(ctx).Model(&domain.ItineraryItem{}).
		Where("trip_id = ? AND id = ? AND deleted_at IS NULL", tripID, itemID).
		Update("deleted_at", gorm.Expr("CURRENT_TIMESTAMP"))
	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return nil
}
