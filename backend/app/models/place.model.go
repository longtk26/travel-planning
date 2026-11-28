package models

import (
	"time"

	"github.com/longtk26/travel-planning/backend/app/modules/discovery/domain/entity"
	"github.com/longtk26/travel-planning/backend/pkg/jsonb"
)

type Place struct {
	ID                   string `gorm:"type:uuid;primaryKey"`
	DestinationID        string `gorm:"type:uuid"`
	Source               string
	GooglePlaceID        *string
	Name                 string
	SearchKey            string
	Category             string
	Tags                 jsonb.JSONB[[]string]
	SuggestedDurationMin *int
	BestTimeOfDay        *string
	TicketPriceVnd       *int64
	AvgSpendVnd          *int64
	Area                 *string
	Address              *string
	EditorialNoteVi      *string
	EditorialNoteEn      *string
	EditorialBoost       int
	Hidden               bool
	NeedsReview          bool
	ReviewReason         *string

	Score            *float64
	WeightedRating   *float64
	ScoreRating      *float64
	ScoreReviewCount *int
	ScoreMeanRating  *float64
	ScoreConfidence  *float64
	Eligible         bool
	ScoreComputedAt  *time.Time

	CreatedAt time.Time `gorm:"autoCreateTime"`
	UpdatedAt time.Time `gorm:"autoUpdateTime"`

	Snapshot *PlaceGoogleSnapshot `gorm:"foreignKey:PlaceID;references:ID"`
}

func (Place) TableName() string { return "places" }

type PlaceGoogleSnapshot struct {
	PlaceID         string `gorm:"type:uuid;primaryKey"`
	Rating          *float64
	UserRatingCount *int
	PriceLevel      *string
	BusinessStatus  *string
	OpeningHours    jsonb.JSONB[*entity.OpeningHours]
	Lat             *float64
	Lng             *float64
	Photos          jsonb.JSONB[[]entity.PhotoRef]
	FetchedAt       time.Time
	ExpiresAt       time.Time
}

func (PlaceGoogleSnapshot) TableName() string { return "place_google_snapshots" }

type PlaceOpeningPeriod struct {
	ID          int64  `gorm:"primaryKey"`
	PlaceID     string `gorm:"type:uuid"`
	OpenMinute  int
	CloseMinute int
}

func (PlaceOpeningPeriod) TableName() string { return "place_opening_periods" }
