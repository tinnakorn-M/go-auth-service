package domain

import (
	"time"

	gonanoid "github.com/matoous/go-nanoid/v2"
	"gorm.io/gorm"
)

const (
	TripVisibilityPublic  = "public"
	TripVisibilityPrivate = "private"

	TripRoleOwner  = "owner"
	TripRoleMember = "member"

	SplitModeEqual  = "equal"
	SplitModeCustom = "custom"

	SettlementStatusCompleted = "completed"

	MessageTypeText = "text"
)

type User struct {
	ID           string         `gorm:"primaryKey;size:11"`
	Email        string         `gorm:"size:255;uniqueIndex;not null"`
	PasswordHash string         `gorm:"column:password_hash;not null"`
	FullName     string         `gorm:"size:160;not null"`
	Bio          string         `gorm:"size:500"`
	AvatarURL    string         `gorm:"column:avatar_url;size:500"`
	CreatedAt    time.Time      `gorm:"not null"`
	UpdatedAt    time.Time      `gorm:"not null"`
	DeletedAt    gorm.DeletedAt `gorm:"index"`
}

type RefreshToken struct {
	ID        string     `gorm:"primaryKey;size:11"`
	UserID    string     `gorm:"size:11;index;not null"`
	TokenHash string     `gorm:"column:token_hash;size:128;uniqueIndex;not null"`
	UserAgent string     `gorm:"size:255"`
	IPAddress string     `gorm:"column:ip_address;size:64"`
	ExpiresAt time.Time  `gorm:"index;not null"`
	RevokedAt *time.Time `gorm:"index"`
	CreatedAt time.Time  `gorm:"not null"`
	UpdatedAt time.Time  `gorm:"not null"`
}

type Trip struct {
	ID          string    `gorm:"primaryKey;size:11"`
	Name        string    `gorm:"size:180;not null"`
	Description string    `gorm:"size:1000"`
	Destination string    `gorm:"size:255"`
	Visibility  string    `gorm:"size:20;index;not null"`
	InviteCode  string    `gorm:"size:32;uniqueIndex;not null"`
	OwnerID     string    `gorm:"size:11;index;not null"`
	StartDate   time.Time `gorm:"not null"`
	EndDate     time.Time `gorm:"not null"`
	CreatedAt   time.Time `gorm:"not null"`
	UpdatedAt   time.Time `gorm:"not null"`
}

type TripMember struct {
	ID        string    `gorm:"primaryKey;size:11"`
	TripID    string    `gorm:"size:11;index:idx_trip_members_trip_user,unique;not null"`
	UserID    string    `gorm:"size:11;index:idx_trip_members_trip_user,unique;not null"`
	Role      string    `gorm:"size:20;not null"`
	JoinedAt  time.Time `gorm:"not null"`
	CreatedAt time.Time `gorm:"not null"`
	UpdatedAt time.Time `gorm:"not null"`
}

type ItineraryItem struct {
	ID          string     `gorm:"primaryKey;size:11"`
	TripID      string     `gorm:"size:11;index;not null"`
	Title       string     `gorm:"size:180;not null"`
	Description string     `gorm:"size:1000"`
	PlaceName   string     `gorm:"column:place_name;size:255;not null"`
	Address     string     `gorm:"size:500"`
	Latitude    *float64   `gorm:"type:numeric(10,7)"`
	Longitude   *float64   `gorm:"type:numeric(10,7)"`
	StartTime   time.Time  `gorm:"not null"`
	EndTime     time.Time  `gorm:"not null"`
	SortOrder   int        `gorm:"not null"`
	CreatedByID string     `gorm:"column:created_by_id;size:11;not null"`
	CreatedAt   time.Time  `gorm:"not null"`
	UpdatedAt   time.Time  `gorm:"not null"`
	DeletedAt   *time.Time `gorm:"index"`
}

type Expense struct {
	ID           string    `gorm:"primaryKey;size:11"`
	TripID       string    `gorm:"size:11;index;not null"`
	PaidByUserID string    `gorm:"column:paid_by_user_id;size:11;index;not null"`
	Title        string    `gorm:"size:180;not null"`
	Description  string    `gorm:"size:1000"`
	AmountCents  int64     `gorm:"column:amount_cents;not null"`
	Currency     string    `gorm:"size:3;not null"`
	SplitMode    string    `gorm:"column:split_mode;size:20;not null"`
	IncurredAt   time.Time `gorm:"column:incurred_at;not null"`
	CreatedByID  string    `gorm:"column:created_by_id;size:11;not null"`
	CreatedAt    time.Time `gorm:"not null"`
	UpdatedAt    time.Time `gorm:"not null"`
}

type ExpenseSplit struct {
	ID                 string    `gorm:"primaryKey;size:11"`
	ExpenseID          string    `gorm:"size:11;index;not null"`
	UserID             string    `gorm:"size:11;index;not null"`
	ShareAmountCents   int64     `gorm:"column:share_amount_cents;not null"`
	SettledAmountCents int64     `gorm:"column:settled_amount_cents;not null;default:0"`
	CreatedAt          time.Time `gorm:"not null"`
	UpdatedAt          time.Time `gorm:"not null"`
}

type Settlement struct {
	ID          string     `gorm:"primaryKey;size:11"`
	TripID      string     `gorm:"size:11;index;not null"`
	FromUserID  string     `gorm:"column:from_user_id;size:11;index;not null"`
	ToUserID    string     `gorm:"column:to_user_id;size:11;index;not null"`
	AmountCents int64      `gorm:"column:amount_cents;not null"`
	Currency    string     `gorm:"size:3;not null"`
	Status      string     `gorm:"size:30;not null"`
	SettledAt   *time.Time `gorm:"column:settled_at"`
	CreatedAt   time.Time  `gorm:"not null"`
	UpdatedAt   time.Time  `gorm:"not null"`
}

type ChatMessage struct {
	ID          string    `gorm:"primaryKey;size:11"`
	TripID      string    `gorm:"size:11;index;not null"`
	SenderID    string    `gorm:"column:sender_id;size:11;index;not null"`
	MessageType string    `gorm:"column:message_type;size:20;not null"`
	Content     string    `gorm:"size:2000;not null"`
	CreatedAt   time.Time `gorm:"not null"`
	UpdatedAt   time.Time `gorm:"not null"`
}

func (u *User) BeforeCreate(tx *gorm.DB) error          { return ensureID(&u.ID) }
func (r *RefreshToken) BeforeCreate(tx *gorm.DB) error  { return ensureID(&r.ID) }
func (t *Trip) BeforeCreate(tx *gorm.DB) error          { return ensureID(&t.ID) }
func (m *TripMember) BeforeCreate(tx *gorm.DB) error    { return ensureID(&m.ID) }
func (i *ItineraryItem) BeforeCreate(tx *gorm.DB) error { return ensureID(&i.ID) }
func (e *Expense) BeforeCreate(tx *gorm.DB) error       { return ensureID(&e.ID) }
func (s *ExpenseSplit) BeforeCreate(tx *gorm.DB) error  { return ensureID(&s.ID) }
func (s *Settlement) BeforeCreate(tx *gorm.DB) error    { return ensureID(&s.ID) }
func (m *ChatMessage) BeforeCreate(tx *gorm.DB) error   { return ensureID(&m.ID) }

func ensureID(target *string) error {
	if *target != "" {
		return nil
	}

	id, err := gonanoid.New(11)
	if err != nil {
		return err
	}

	*target = id
	return nil
}
