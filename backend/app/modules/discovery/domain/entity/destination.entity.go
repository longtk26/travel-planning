package entity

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
	Bounds             GeoBounds // restricts Google Text Search during place import
	HeroImageURL       string
	BestMonths         []int
	TypicalWeather     []MonthlyWeather
	TopAreas           []DestinationArea
	BudgetPerDayMinVnd int64
	BudgetPerDayMaxVnd int64
	Status             DestinationStatus
	SortOrder          int
	SearchKey          string // diacritic-free key derived from names, see rules.DestinationSearchKey
}
