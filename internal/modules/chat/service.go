package chat

import (
	"context"
	"time"

	"go-auth-service/internal/domain"
	"go-auth-service/internal/repository"
	"go-auth-service/internal/shared/apperror"
)

type Payload struct {
	ID          string    `json:"id"`
	TripID      string    `json:"tripId"`
	SenderID    string    `json:"senderId"`
	SenderName  string    `json:"senderName"`
	MessageType string    `json:"messageType"`
	Content     string    `json:"content"`
	CreatedAt   time.Time `json:"createdAt"`
}

type Service struct {
	chat  repository.ChatRepository
	trips repository.TripRepository
	users repository.UserRepository
}

func NewService(chat repository.ChatRepository, trips repository.TripRepository, users repository.UserRepository) *Service {
	return &Service{chat: chat, trips: trips, users: users}
}

func (s *Service) CreateMessage(ctx context.Context, tripID string, senderID string, content string) (*Payload, error) {
	if _, err := s.trips.GetMember(ctx, tripID, senderID); err != nil {
		if repository.IsNotFound(err) {
			return nil, apperror.Forbidden("user is not a member of this trip")
		}

		return nil, apperror.Internal("failed to verify trip membership", err)
	}

	message := &domain.ChatMessage{TripID: tripID, SenderID: senderID, MessageType: domain.MessageTypeText, Content: content}
	if err := s.chat.CreateMessage(ctx, message); err != nil {
		return nil, apperror.Internal("failed to create message", err)
	}

	user, err := s.users.GetByID(ctx, senderID)
	if err != nil {
		return nil, apperror.Internal("failed to load sender", err)
	}

	return &Payload{ID: message.ID, TripID: message.TripID, SenderID: message.SenderID, SenderName: user.FullName, MessageType: message.MessageType, Content: message.Content, CreatedAt: message.CreatedAt}, nil
}

func (s *Service) ListMessages(ctx context.Context, tripID string, userID string, limit int, offset int) ([]Payload, int64, error) {
	if _, err := s.trips.GetMember(ctx, tripID, userID); err != nil {
		if repository.IsNotFound(err) {
			return nil, 0, apperror.Forbidden("user is not a member of this trip")
		}

		return nil, 0, apperror.Internal("failed to verify trip membership", err)
	}

	messages, total, err := s.chat.ListMessages(ctx, tripID, limit, offset)
	if err != nil {
		return nil, 0, apperror.Internal("failed to list messages", err)
	}

	payloads := make([]Payload, 0, len(messages))
	for _, message := range messages {
		user, err := s.users.GetByID(ctx, message.SenderID)
		if err != nil {
			return nil, 0, apperror.Internal("failed to load sender", err)
		}

		payloads = append(payloads, Payload{ID: message.ID, TripID: message.TripID, SenderID: message.SenderID, SenderName: user.FullName, MessageType: message.MessageType, Content: message.Content, CreatedAt: message.CreatedAt})
	}

	return payloads, total, nil
}
