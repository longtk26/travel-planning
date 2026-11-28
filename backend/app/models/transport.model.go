package models

import (
	"time"

	"github.com/longtk26/travel-planning/backend/app/modules/transport/domain/entity"
	"github.com/longtk26/travel-planning/backend/pkg/jsonb"
)

type DestinationTransportProfile struct {
	DestinationID  string `gorm:"type:uuid;primaryKey"`
	Warnings       jsonb.JSONB[[]string]
	RainyMonths    jsonb.JSONB[[]int]
	WalkableCenter bool
	ProviderSlugs  jsonb.JSONB[[]string]
	NoteVi         string
	NoteEn         string
	UpdatedAt      time.Time `gorm:"autoUpdateTime"`
}

func (DestinationTransportProfile) TableName() string { return "destination_transport_profiles" }

type TransportArrivalPoint struct {
	ID            string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	DestinationID string `gorm:"type:uuid"`
	Code          string
	Kind          string
	NameVi        string
	NameEn        string
	Lat           float64
	Lng           float64
	Transfers     jsonb.JSONB[[]entity.Transfer]
	Position      int
}

func (TransportArrivalPoint) TableName() string { return "transport_arrival_points" }

type IntercityRoute struct {
	ID             string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	Slug           string
	OriginCity     string
	DestinationID  string `gorm:"type:uuid"`
	Mode           string
	TitleVi        string
	TitleEn        string
	DurationMin    int
	DeparturesOut  jsonb.JSONB[[]int]
	DeparturesBack jsonb.JSONB[[]int]
	PriceMinVnd    int64
	PriceMaxVnd    int64
	ArrivalPointID *string `gorm:"type:uuid"`
	PickupVi       string
	PickupEn       string
	Pros           jsonb.JSONB[[]string]
	Cons           jsonb.JSONB[[]string]
	ProviderSlugs  jsonb.JSONB[[]string]
	NoteVi         string
	NoteEn         string
	VerifiedAt     *time.Time `gorm:"type:date"`
	Position       int
	CreatedAt      time.Time `gorm:"autoCreateTime"`
	UpdatedAt      time.Time `gorm:"autoUpdateTime"`
}

func (IntercityRoute) TableName() string { return "intercity_routes" }

type LocalTransportOption struct {
	DestinationID string `gorm:"type:uuid;primaryKey"`
	Mode          string `gorm:"primaryKey"`
	Vehicle       string `gorm:"primaryKey"`
	PriceUnit     string
	PriceMinVnd   int64
	PriceMaxVnd   int64
	MinFareVnd    int64
	Requirements  jsonb.JSONB[[]string]
	NoteVi        string
	NoteEn        string
	VerifiedAt    *time.Time `gorm:"type:date"`
}

func (LocalTransportOption) TableName() string { return "local_transport_options" }

type TransportProvider struct {
	ID              string  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	Slug            *string // curated only
	DestinationID   *string `gorm:"type:uuid"`
	Source          string
	Type            string
	Name            string
	Phone           string
	Zalo            string
	Website         string
	BookingURL      string `gorm:"column:booking_url"`
	AppURL          string `gorm:"column:app_url"`
	IOSStoreURL     string `gorm:"column:ios_store_url"`
	AndroidStoreURL string `gorm:"column:android_store_url"`
	GooglePlaceID   *string
	DeliversToHotel *bool
	DepositVi       string
	DepositEn       string
	PriceMinVnd     *int64
	PriceMaxVnd     *int64
	PriceUnit       string
	NoteVi          string
	NoteEn          string
	Verified        bool
	VerifiedAt      *time.Time `gorm:"type:date"`
	Hidden          bool
	CreatedAt       time.Time `gorm:"autoCreateTime"`
	UpdatedAt       time.Time `gorm:"autoUpdateTime"`

	Snapshot *TransportProviderSnapshot `gorm:"foreignKey:ProviderID"`
}

func (TransportProvider) TableName() string { return "transport_providers" }

type TransportProviderSnapshot struct {
	ProviderID      string `gorm:"type:uuid;primaryKey"`
	Name            string
	Address         string
	Phone           string
	Website         string
	MapsURI         string `gorm:"column:maps_uri"`
	Rating          *float64
	UserRatingCount *int
	FetchedAt       time.Time
	ExpiresAt       time.Time
}

func (TransportProviderSnapshot) TableName() string { return "transport_provider_snapshots" }

type TransportProviderDiscovery struct {
	DestinationID string `gorm:"type:uuid;primaryKey"`
	DiscoveredAt  time.Time
}

func (TransportProviderDiscovery) TableName() string { return "transport_provider_discoveries" }
