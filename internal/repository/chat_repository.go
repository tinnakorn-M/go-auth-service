package repository

import (
	"context"

	"go-auth-service/internal/domain"

	"gorm.io/gorm"
)

type ChatRepository interface {
	CreateMessage(ctx context.Context, message *domain.ChatMessage) error
	ListMessages(ctx context.Context, tripID string, limit int, offset int) ([]domain.ChatMessage, int64, error)
}

type GormChatRepository struct {
	db *gorm.DB
}

func NewGormChatRepository(db *gorm.DB) *GormChatRepository {
	return &GormChatRepository{db: db}
}

func (r *GormChatRepository) CreateMessage(ctx context.Context, message *domain.ChatMessage) error {
	return r.db.WithContext(ctx).Create(message).Error
}

func (r *GormChatRepository) ListMessages(ctx context.Context, tripID string, limit int, offset int) ([]domain.ChatMessage, int64, error) {
	query := r.db.WithContext(ctx).Model(&domain.ChatMessage{}).Where("trip_id = ?", tripID)

	var count int64
	if err := query.Count(&count).Error; err != nil {
		return nil, 0, err
	}

	var messages []domain.ChatMessage
	err := query.Order("created_at DESC").Limit(limit).Offset(offset).Find(&messages).Error
	return messages, count, err
}
