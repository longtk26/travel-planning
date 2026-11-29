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

// ImageCredit names a photo's author and licence (Wikimedia Commons photos must be credited where shown).
type ImageCredit struct {
	Author     string `json:"author"`
	License    string `json:"license"`     // e.g. "CC BY-SA 4.0"
	LicenseURL string `json:"license_url"` // the licence deed
	SourceURL  string `json:"source_url"`  // the file page on Wikimedia Commons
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
	HeroImageCredit    *ImageCredit // nil when there is no photo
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
