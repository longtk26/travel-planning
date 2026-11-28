package models

import (
	"time"

	"github.com/longtk26/travel-planning/backend/app/modules/itinerary/domain/entity"
	"github.com/longtk26/travel-planning/backend/pkg/jsonb"
)

type Trip struct {
	ID                  string `gorm:"type:uuid;primaryKey"`
	DestinationID       string `gorm:"type:uuid"`
	OwnerID             *string
	EditTokenHash       string
	StartDate           time.Time `gorm:"type:date"`
	Days                int
	Nights              int
	OriginCity          string
	PartySize           int
	BudgetLevel         string
	Pace                string
	Interests           jsonb.JSONB[[]string]
	MustVisitPlaceIDs   jsonb.JSONB[[]string] `gorm:"column:must_visit_place_ids"`
	ArriveMin           int
	DepartMin           int
	ArriveBlockMin      int
	DepartBlockMin      int
	OutboundRouteID     *string `gorm:"type:uuid"`
	OutboundDepartMin   *int
	ReturnRouteID       *string `gorm:"type:uuid"`
	ReturnDepartMin     *int
	ArrivalTransfer     string
	LocalMode           string
	StayAccommodationID *string `gorm:"type:uuid"`
	StayRoomOption      string
	StayBooked          bool
	StayActualTotalVnd  *int64
	Status              string
	ItineraryVersion    int
	GeneratedSource     *string
	Notices             jsonb.JSONB[[]entity.Notice]
	CreatedAt           time.Time `gorm:"autoCreateTime"`
	UpdatedAt           time.Time `gorm:"autoUpdateTime"`
}

func (Trip) TableName() string { return "trips" }

type ItineraryItem struct {
	ID         string `gorm:"type:uuid;primaryKey"`
	TripID     string `gorm:"type:uuid"`
	DayIndex   int
	Position   int
	Type       string
	Kind       string
	StartMin   int
	EndMin     int
	PlaceID    *string `gorm:"type:uuid"`
	Title      string
	NoteVi     string
	NoteEn     string
	Lat        *float64
	Lng        *float64
	CostMinVnd *int64
	CostMaxVnd *int64
	Locked     bool
}

func (ItineraryItem) TableName() string { return "itinerary_items" }

type ItineraryVersion struct {
	TripID    string `gorm:"type:uuid;primaryKey"`
	Version   int    `gorm:"primaryKey"`
	Reason    string
	Source    *string
	Days      jsonb.JSONB[[]entity.Day]
	CreatedAt time.Time `gorm:"autoCreateTime"`
}

func (ItineraryVersion) TableName() string { return "itinerary_versions" }

type ItineraryTemplate struct {
	ID            string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	Slug          string
	DestinationID string `gorm:"type:uuid"`
	Days          int
	Nights        int
	NameVi        string
	NameEn        string
	DescriptionVi string
	DescriptionEn string
	Pace          string
	Interests     jsonb.JSONB[[]string]
	Items         jsonb.JSONB[[]entity.TemplateItem]
	Status        string
	Issues        jsonb.JSONB[[]string]
	CreatedAt     time.Time `gorm:"autoCreateTime"`
	UpdatedAt     time.Time `gorm:"autoUpdateTime"`
}

func (ItineraryTemplate) TableName() string { return "itinerary_templates" }

type ItineraryGeneration struct {
	ID             int64 `gorm:"primaryKey"`
	TripID         *string
	Source         string
	TemplateSlug   *string
	Model          *string
	Prompt         *string
	Response       *string
	InputTokens    int
	OutputTokens   int
	CostUsd        float64
	DurationMs     int
	RepairRounds   int
	Accepted       bool
	FallbackReason *string
	Issues         jsonb.JSONB[[]string]
	CreatedAt      time.Time `gorm:"autoCreateTime"`
}

func (ItineraryGeneration) TableName() string { return "itinerary_generations" }
