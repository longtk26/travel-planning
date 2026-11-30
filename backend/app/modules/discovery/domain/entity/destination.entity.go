package entity

import "time"

type DestinationStatus string

const (
	DestinationDraft      DestinationStatus = "draft"
	DestinationComingSoon DestinationStatus = "coming_soon"
	DestinationPublished  DestinationStatus = "published"
)

// DestinationOrigin: curated destinations come from seeds/destinations.json; requested ones were looked up by a
// traveller and prepared automatically (places only: no curated stays, transport, templates or photo).
type DestinationOrigin string

const (
	OriginCurated   DestinationOrigin = "curated"
	OriginRequested DestinationOrigin = "requested"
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
	Origin             DestinationOrigin // "" is read as curated
	CountryCode        string            // ISO 3166-1 alpha-2; "" when Google gives none (open sea, disputed islands)
	TimeZone           string            // IANA zone from our own lookup, see Zone
	SortOrder          int
	SearchKey          string // diacritic-free key derived from names, see rules.DestinationSearchKey

	PlacesDiscoveredAt *time.Time // last successful Google discovery run; nil = never
	PlaceCount         int        // read model: visible places (filled by List)

	// Google's time zone, more exact than ours in countries with several; Google content, read only until it expires.
	GoogleTimeZone          string
	GoogleTimeZoneExpiresAt *time.Time
}

// CountryVietnam is the only country with curated content, prices and transport.
const CountryVietnam = "VN"

// InVietnam reports whether our Vietnamese prices, transport and stays apply.
func (d *Destination) InVietnam() bool { return d.CountryCode == CountryVietnam }

// Zone is the IANA time zone in use at now: Google's while it may be kept, otherwise ours.
func (d *Destination) Zone(now time.Time) string {
	if d.GoogleTimeZone != "" && d.GoogleTimeZoneExpiresAt != nil && now.Before(*d.GoogleTimeZoneExpiresAt) {
		return d.GoogleTimeZone
	}
	return d.TimeZone
}

// IsRequested reports a destination prepared on request rather than curated.
func (d *Destination) IsRequested() bool { return d.Origin == OriginRequested }

type PrepState string

const (
	PrepQueued  PrepState = "queued"  // waiting for the background preparer
	PrepRunning PrepState = "running" // place discovery in progress
	PrepReady   PrepState = "ready"
	PrepFailed  PrepState = "failed" // PrepError says why: "quota" (try again later) or "no_places"
)

// DestinationRequest tracks a requested destination: its Google place (the key to refresh its coordinates, which are
// Google content kept ≤ 30 days), its preparation and who asked for it.
type DestinationRequest struct {
	DestinationID string
	GooglePlaceID string
	PrepState     PrepState
	PrepError     string
	PrepStartedAt *time.Time
	GeoFetchedAt  time.Time
	GeoExpiresAt  time.Time
	RequestedBy   *string
	LastViewedAt  *time.Time
	CreatedAt     time.Time
}

// OpenedDestination is a requested destination on a traveller's own list, with its preparation state.
type OpenedDestination struct {
	Destination
	PrepState PrepState
}

// GeocodedArea is a place Google Geocoding found for a traveller's search (Google content: cached ≤ 30 days).
type GeocodedArea struct {
	QueryKey      string
	Found         bool
	GooglePlaceID string
	Name          string
	Province      string
	CountryCode   string
	Types         []string
	Center        GeoPoint
	Viewport      GeoBounds
	FetchedAt     time.Time
	ExpiresAt     time.Time
}
