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
	SearchKey          string
	SortOrder          int
	PlacesDiscoveredAt *time.Time
	PlaceCount         int `gorm:"->;-:migration"` // read-only, selected by DestinationRepository.List

	CreatedAt time.Time `gorm:"autoCreateTime"`
	UpdatedAt time.Time `gorm:"autoUpdateTime"`
}

func (Destination) TableName() string { return "destinations" }
