package models

import (
	"time"

	"github.com/longtk26/travel-planning/backend/app/modules/discovery/domain/entity"
	"github.com/longtk26/travel-planning/backend/pkg/jsonb"
)

type Destination struct {
	ID                 string `gorm:"type:uuid;primaryKey"`
	Slug               string
	SlugEn             string
	NameVi             string
	NameEn             string
	TaglineVi          string
	TaglineEn          string
	IntroVi            string
	IntroEn            string
	Province           string
	CenterLat          float64
	CenterLng          float64
	BoundsLowLat       float64
	BoundsLowLng       float64
	BoundsHighLat      float64
	BoundsHighLng      float64
	RadiusKm           float64
	HeroImageURL       string
	HeroImageCredit    *jsonb.JSONB[entity.ImageCredit]
	BestMonths         jsonb.JSONB[[]int]
	TypicalWeather     jsonb.JSONB[[]entity.MonthlyWeather]
	TopAreas           jsonb.JSONB[[]entity.DestinationArea]
	BudgetPerDayMinVnd int64
	BudgetPerDayMaxVnd int64
	Status             string
	Origin             string
	CountryCode        string
	TimeZone           string
	SearchKey          string
	SortOrder          int
	PlacesDiscoveredAt *time.Time
	PlaceCount         int `gorm:"->;-:migration"` // read-only, selected by DestinationRepository.List

	GoogleTimeZone          string // Google content, ≤ 30 days
	GoogleTimeZoneFetchedAt *time.Time
	GoogleTimeZoneExpiresAt *time.Time

	CreatedAt time.Time `gorm:"autoCreateTime"`
	UpdatedAt time.Time `gorm:"autoUpdateTime"`
}

func (Destination) TableName() string { return "destinations" }

// DestinationRequest tracks a destination prepared on a traveller's request.
type DestinationRequest struct {
	DestinationID string `gorm:"type:uuid;primaryKey"`
	GooglePlaceID string
	PrepState     string
	PrepError     string
	PrepStartedAt *time.Time
	GeoFetchedAt  time.Time
	GeoExpiresAt  time.Time
	RequestedBy   *string `gorm:"type:uuid"`
	LastViewedAt  *time.Time
	CreatedAt     time.Time `gorm:"autoCreateTime"`
	UpdatedAt     time.Time `gorm:"autoUpdateTime"`
}

func (DestinationRequest) TableName() string { return "destination_requests" }

// UserDestination remembers that a traveller asked for or opened a destination prepared on request.
type UserDestination struct {
	UserID        string `gorm:"type:uuid;primaryKey"`
	DestinationID string `gorm:"type:uuid;primaryKey"`
	OpenedAt      time.Time
}

func (UserDestination) TableName() string { return "user_destinations" }

// GeocodeCache keeps Google Geocoding results by normalised query (≤ 30 days).
type GeocodeCache struct {
	QueryKey      string `gorm:"primaryKey"`
	Found         bool
	GooglePlaceID string
	Name          string
	Province      string
	CountryCode   string
	Types         jsonb.JSONB[[]string]
	Lat           float64
	Lng           float64
	LowLat        float64
	LowLng        float64
	HighLat       float64
	HighLng       float64
	FetchedAt     time.Time
	ExpiresAt     time.Time
}

func (GeocodeCache) TableName() string { return "geocode_cache" }
