package database

import (
	"go-auth-service/internal/domain"

	"gorm.io/gorm"
)

func Migrate(db *gorm.DB) error {
	return db.AutoMigrate(
		&domain.User{},
		&domain.RefreshToken{},
		&domain.Trip{},
		&domain.TripMember{},
		&domain.ItineraryItem{},
		&domain.Expense{},
		&domain.ExpenseSplit{},
		&domain.Settlement{},
		&domain.ChatMessage{},
	)
}
