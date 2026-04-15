package models

import (
	"time"

	gonanoid "github.com/matoous/go-nanoid/v2"
	"gorm.io/gorm"
)

type RefreshToken struct {
	ID        string `gorm:"primaryKey;size:11"`
	UserID    string `gorm:"not null"`
	Token     string `gorm:"uniqueIndex"`
	ExpiresAt time.Time
	CreatedAt time.Time
}

func (rt *RefreshToken) BeforeCreate(tx *gorm.DB) error {
	if rt.ID == "" {
		id, err := gonanoid.New(11)
		if err != nil {
			return err
		}
		rt.ID = id
	}
	return nil
}
