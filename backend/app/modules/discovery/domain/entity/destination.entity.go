package entity

import "time"

type DestinationStatus string

const (
	DestinationDraft      DestinationStatus = "draft"
	DestinationComingSoon DestinationStatus = "coming_soon"
	DestinationPublished  DestinationStatus = "published"
)

func (s DestinationStatus) IsValid() bool {
	switch s {
	case DestinationDraft, DestinationComingSoon, DestinationPublished:
		return true
	}
	return false
}

type MonthlyWeather struct {
	Month      int           `json:"month"`
	TempMinC   float64       `json:"temp_min_c"`
	TempMaxC   float64       `json:"temp_max_c"`
	RainfallMm float64       `json:"rainfall_mm"`
	Note       LocalizedText `json:"note"`
}

type DestinationArea struct {
	Name        LocalizedText `json:"name"`
	Description LocalizedText `json:"description"`
}

type Destination struct {
	ID                 string
	Slug               string // Vietnamese slug, e.g. "da-lat"
	SlugEn             string // English slug, e.g. "dalat"
	Name               LocalizedText
	Tagline            LocalizedText
	Intro              LocalizedText
	Province           string
	Center             GeoPoint
	Bounds             GeoBounds // restricts Google Text Search during discovery and import
	RadiusKm           float64   // search radius around Center; Bounds are derived from it when not curated
	HeroImageURL       string
	BestMonths         []int
	TypicalWeather     []MonthlyWeather
	TopAreas           []DestinationArea
	BudgetPerDayMinVnd int64
	BudgetPerDayMaxVnd int64
	Status             DestinationStatus
	SortOrder          int
	SearchKey          string // diacritic-free key derived from names, see rules.DestinationSearchKey

	PlacesDiscoveredAt *time.Time // last successful Google discovery run; nil = never
	PlaceCount         int        // read model: visible places (filled by List)
}
