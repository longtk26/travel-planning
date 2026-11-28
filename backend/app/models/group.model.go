package models

import (
	"time"

	"github.com/longtk26/travel-planning/backend/pkg/jsonb"
)

type TripGroup struct {
	TripID          string `gorm:"type:uuid;primaryKey"`
	Name            string
	InviteCode      *string
	InviteExpiresAt *time.Time
	EditPermission  string
	MaxMembers      int
	CreatedBy       *string   `gorm:"type:uuid"`
	CreatedAt       time.Time `gorm:"autoCreateTime"`
	UpdatedAt       time.Time `gorm:"autoUpdateTime"`
}

func (TripGroup) TableName() string { return "trip_groups" }

type TripMember struct {
	ID          string  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TripID      string  `gorm:"type:uuid"`
	UserID      *string `gorm:"type:uuid"`
	Email       *string
	DisplayName string
	Phone       string
	Role        string
	Status      string
	MemberCode  string
	JoinedAt    time.Time
	LeftAt      *time.Time
	ClaimUserID *string `gorm:"type:uuid"`
	ClaimedAt   *time.Time

	// Read-only, joined from users.
	AvatarURL string `gorm:"->;-:migration"`
	ClaimName string `gorm:"->;-:migration"`
}

func (TripMember) TableName() string { return "trip_members" }

type TripActivity struct {
	ID        int64  `gorm:"primaryKey"`
	TripID    string `gorm:"type:uuid"`
	ActorName string
	Kind      string
	Params    jsonb.JSONB[map[string]string]
	CreatedAt time.Time `gorm:"autoCreateTime"`
}

func (TripActivity) TableName() string { return "trip_activities" }

type CostNote struct {
	ID                string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TripID            string `gorm:"type:uuid"`
	DayIndex          *int
	PlaceID           *string `gorm:"type:uuid"`
	Title             string
	Category          string
	AmountVnd         int64
	PaidByMemberID    *string `gorm:"type:uuid"`
	SplitMode         string
	SpentOn           time.Time `gorm:"type:date"`
	Note              string
	CreatedByMemberID *string   `gorm:"type:uuid"`
	CreatedAt         time.Time `gorm:"autoCreateTime"`
	UpdatedAt         time.Time `gorm:"autoUpdateTime"`

	Shares []CostNoteShare `gorm:"foreignKey:NoteID"`
}

func (CostNote) TableName() string { return "cost_notes" }

type CostNoteShare struct {
	NoteID    string `gorm:"type:uuid;primaryKey"`
	MemberID  string `gorm:"type:uuid;primaryKey"`
	AmountVnd int64
}

func (CostNoteShare) TableName() string { return "cost_note_shares" }

// TripPayout is where a member wants to be paid back, for one trip only (Epic 7).
type TripPayout struct {
	MemberID      string `gorm:"type:uuid;primaryKey"`
	TripID        string `gorm:"type:uuid"`
	Kind          string
	BankBin       *string
	AccountNumber *string
	AccountName   string
	Image         []byte
	ImageType     *string
	ExpiresAt     time.Time
	UpdatedAt     time.Time
}

func (TripPayout) TableName() string { return "trip_payouts" }

// TripPayment is money one member gave another (Epic 7).
type TripPayment struct {
	ID                string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TripID            string `gorm:"type:uuid"`
	FromMemberID      string `gorm:"type:uuid"`
	ToMemberID        string `gorm:"type:uuid"`
	AmountVnd         int64
	Status            string
	Note              string
	CreatedByMemberID *string   `gorm:"type:uuid"`
	CreatedAt         time.Time `gorm:"autoCreateTime"`
	ConfirmedAt       *time.Time
}

func (TripPayment) TableName() string { return "trip_payments" }
