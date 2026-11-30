package dto

import "github.com/longtk26/travel-planning/backend/app/modules/discovery/domain/entity"

type LangQueryDto struct {
	Lang string `form:"lang" binding:"omitempty,oneof=vi en"`
}

type ListDestinationsQueryDto struct {
	Q    string `form:"q" binding:"max=100"`
	Lang string `form:"lang" binding:"omitempty,oneof=vi en"`
}

type DestinationCardDto struct {
	ID              string              `json:"id"`
	Slug            string              `json:"slug"`
	SlugEn          string              `json:"slug_en"`
	Name            string              `json:"name"`
	Tagline         string              `json:"tagline"`
	Province        string              `json:"province"`
	HeroImageURL    string              `json:"hero_image_url"`
	HeroImageCredit *entity.ImageCredit `json:"hero_image_credit"`
	BestMonths      []int               `json:"best_months"`
	Status          string              `json:"status"` // published | coming_soon
	Origin          string              `json:"origin"` // curated | requested
	CountryCode     string              `json:"country_code"`
	PlaceCount      int                 `json:"place_count"`
	// Where to pin it on a map and how far around to show.
	Center   GeoPointDto `json:"center"`
	RadiusKm float64     `json:"radius_km"`
}

type DestinationListResponseDto struct {
	Items []DestinationCardDto `json:"items"`
}

type MonthlyWeatherDto struct {
	Month      int     `json:"month"`
	TempMinC   float64 `json:"temp_min_c"`
	TempMaxC   float64 `json:"temp_max_c"`
	RainfallMm float64 `json:"rainfall_mm"`
	Note       string  `json:"note"`
}

type AreaDto struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

type BudgetDto struct {
	MinVnd int64 `json:"min_vnd"`
	MaxVnd int64 `json:"max_vnd"`
}

type SeoDto struct {
	Title         string            `json:"title"`
	Description   string            `json:"description"`
	CanonicalSlug string            `json:"canonical_slug"`
	Alternates    map[string]string `json:"alternates"` // lang → slug
}

type DestinationOverviewDto struct {
	ID              string              `json:"id"`
	Slug            string              `json:"slug"`
	SlugEn          string              `json:"slug_en"`
	Name            string              `json:"name"`
	Tagline         string              `json:"tagline"`
	Intro           string              `json:"intro"`
	Province        string              `json:"province"`
	HeroImageURL    string              `json:"hero_image_url"`
	HeroImageCredit *entity.ImageCredit `json:"hero_image_credit"`
	Center          GeoPointDto         `json:"center"`
	BestMonths      []int               `json:"best_months"`
	TypicalWeather  []MonthlyWeatherDto `json:"typical_weather"`
	TopAreas        []AreaDto           `json:"top_areas"`
	BudgetPerDay    BudgetDto           `json:"budget_per_person_per_day"`
	TopPlaces       []PlaceCardDto      `json:"top_places"`
	PlaceCount      int                 `json:"place_count"`
	Seo             SeoDto              `json:"seo"`

	// Destinations on request: places only, prepared in the background.
	Origin      string `json:"origin"` // curated | requested
	CountryCode string `json:"country_code"`
	PrepState   string `json:"prep_state"`           // queued | running | ready | failed (curated: ready)
	PrepError   string `json:"prep_error,omitempty"` // failed: quota (try again later) | no_places
	PlaceID     string `json:"place_id,omitempty"`   // requested: the Google place id, to ask again after a failure
}

// DestinationLookupQueryDto is the homepage search ("where do you want to go?").
type DestinationLookupQueryDto struct {
	Q    string `form:"q" binding:"required,max=100"`
	Lang string `form:"lang" binding:"omitempty,oneof=vi en"`
}

// DestinationLookupDto: destinations we know that match, or a place found on Google that is not in the notebook yet.
type DestinationLookupDto struct {
	Destinations []DestinationCardDto `json:"destinations"`
	Area         *LookupAreaDto       `json:"area"`
	MapSearch    bool                 `json:"map_search"` // Google lookup available (key set, quota left)
	TooBroad     bool                 `json:"too_broad,omitempty"`
}

// LookupAreaDto is Google content (Geocoding): shown, never kept beyond 30 days.
type LookupAreaDto struct {
	PlaceID  string `json:"place_id"`
	Name     string `json:"name"`
	Province string `json:"province"`
	// CountryCode is ISO 3166-1 alpha-2, "" when unknown. Outside VN there is no cost estimate; CN gets a warning.
	CountryCode string           `json:"country_code"`
	Center      GeoPointDto      `json:"center"`
	Bounds      entity.GeoBounds `json:"bounds"`
	RadiusKm    float64          `json:"radius_km"` // the area that would be searched
}

type RequestDestinationDto struct {
	PlaceID string `json:"place_id" binding:"required,max=255"`
	Lang    string `json:"lang" binding:"omitempty,oneof=vi en"`
}

type RequestDestinationResultDto struct {
	Slug      string `json:"slug"`
	SlugEn    string `json:"slug_en"`
	PrepState string `json:"prep_state"`
}

// MyDestinationDto is a requested destination the signed-in traveller asked for or opened.
type MyDestinationDto struct {
	DestinationCardDto
	PrepState string `json:"prep_state"` // queued | running | ready | failed
}

type MyDestinationsDto struct {
	Items []MyDestinationDto `json:"items"`
}

// DestinationSeedDto is one entry of seeds/destinations.json.
type DestinationSeedDto struct {
	Slug            string                   `json:"slug"`
	SlugEn          string                   `json:"slug_en"`
	Name            entity.LocalizedText     `json:"name"`
	Tagline         entity.LocalizedText     `json:"tagline"`
	Intro           entity.LocalizedText     `json:"intro"`
	Province        string                   `json:"province"`
	Center          entity.GeoPoint          `json:"center"`
	Bounds          entity.GeoBounds         `json:"bounds"`    // optional: derived from center + radius_km
	RadiusKm        float64                  `json:"radius_km"` // search radius for place discovery (default 12)
	HeroImageURL    string                   `json:"hero_image_url"`
	HeroImageCredit *entity.ImageCredit      `json:"hero_image_credit"` // required with a hero image
	BestMonths      []int                    `json:"best_months"`
	TypicalWeather  []entity.MonthlyWeather  `json:"typical_weather"`
	TopAreas        []entity.DestinationArea `json:"top_areas"`
	BudgetPerDay    BudgetDto                `json:"budget_per_person_per_day"`
	Status          string                   `json:"status"`
	SortOrder       int                      `json:"sort_order"`
}

type SeedResultDto struct {
	Created int `json:"created"`
	Updated int `json:"updated"`
}
