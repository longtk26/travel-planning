package models

import (
	"time"

	"github.com/longtk26/travel-planning/backend/app/modules/accommodation/domain/entity"
	"github.com/longtk26/travel-planning/backend/pkg/jsonb"
)

type AccommodationArea struct {
	ID            string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	DestinationID string `gorm:"type:uuid"`
	Code          string
	NameVi        string
	NameEn        string
	DescriptionVi string
	DescriptionEn string
	Lat           float64
	Lng           float64
	RadiusKm      float64
	Pros          jsonb.JSONB[[]string]
	Cons          jsonb.JSONB[[]string]
	Types         jsonb.JSONB[[]string]
	Prices        jsonb.JSONB[map[entity.BudgetTier]entity.PriceRange]
	Position      int
}

func (AccommodationArea) TableName() string { return "accommodation_areas" }

type Accommodation struct {
	ID              string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	DestinationID   string `gorm:"type:uuid"`
	Source          string
	Type            string
	GooglePlaceID   *string
	Name            string
	Phone           string
	Zalo            string
	Website         string
	CheckInMin      *int
	CheckOutMin     *int
	PriceMinVnd     *int64
	PriceMaxVnd     *int64
	CapacityPerUnit *int
	WholeUnit       bool
	Amenities       jsonb.JSONB[[]string]
	EditorialBoost  int
	Hidden          bool
	VerifiedAt      *time.Time `gorm:"type:date"`
	CreatedAt       time.Time  `gorm:"autoCreateTime"`
	UpdatedAt       time.Time  `gorm:"autoUpdateTime"`

	Snapshot *AccommodationSnapshot `gorm:"foreignKey:AccommodationID"`
}

func (Accommodation) TableName() string { return "accommodations" }

type AccommodationSnapshot struct {
	AccommodationID string `gorm:"type:uuid;primaryKey"`
	Name            string
	Address         string
	Phone           string
	Website         string
	MapsURI         string `gorm:"column:maps_uri"`
	Lat             *float64
	Lng             *float64
	Rating          *float64
	UserRatingCount *int
	PriceLevel      *string
	PrimaryType     string
	FetchedAt       time.Time
	ExpiresAt       time.Time
}

func (AccommodationSnapshot) TableName() string { return "accommodation_snapshots" }

type AccommodationDiscovery struct {
	DestinationID string `gorm:"type:uuid;primaryKey"`
	DiscoveredAt  time.Time
}

func (AccommodationDiscovery) TableName() string { return "accommodation_discoveries" }

type AccommodationClick struct {
	ID              int64  `gorm:"primaryKey"`
	AccommodationID string `gorm:"type:uuid"`
	Channel         string
	TripID          *string `gorm:"type:uuid"`
	Affiliate       bool
	CreatedAt       time.Time `gorm:"autoCreateTime"`
}

func (AccommodationClick) TableName() string { return "accommodation_clicks" }
