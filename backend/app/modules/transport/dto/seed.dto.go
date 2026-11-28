package dto

// Seed file (seeds/transport.json). Curated, approximate content: every option shows "needs review" until an
// admin sets verified_at (Epic 8).

type LocalizedSeedDto struct {
	Vi string `json:"vi"`
	En string `json:"en"`
}

type TransportSeedDto struct {
	Providers    []ProviderSeedDto             `json:"providers"`
	Destinations []DestinationTransportSeedDto `json:"destinations"`
}

type ProviderSeedDto struct {
	Slug            string           `json:"slug"`
	Type            string           `json:"type"`
	Destination     *string          `json:"destination,omitempty"` // slug; omitted = nationwide
	Name            string           `json:"name"`
	Phone           string           `json:"phone"`
	Zalo            string           `json:"zalo"`
	Website         string           `json:"website"`
	BookingURL      string           `json:"booking_url"`
	AppURL          string           `json:"app_url"`
	IOSStoreURL     string           `json:"ios_store_url"`
	AndroidStoreURL string           `json:"android_store_url"`
	DeliversToHotel *bool            `json:"delivers_to_hotel,omitempty"`
	Deposit         LocalizedSeedDto `json:"deposit"`
	PriceMinVnd     *int64           `json:"price_min_vnd,omitempty"`
	PriceMaxVnd     *int64           `json:"price_max_vnd,omitempty"`
	PriceUnit       string           `json:"price_unit,omitempty"`
	Note            LocalizedSeedDto `json:"note"`
	Verified        bool             `json:"verified,omitempty"`
	VerifiedAt      *string          `json:"verified_at"` // YYYY-MM-DD
}

type DestinationTransportSeedDto struct {
	Destination   string                `json:"destination"`
	Profile       ProfileSeedDto        `json:"profile"`
	LocalOptions  []LocalOptionSeedDto  `json:"local_options"`
	ArrivalPoints []ArrivalPointSeedDto `json:"arrival_points"`
	Routes        []RouteSeedDto        `json:"routes"`
}

type ProfileSeedDto struct {
	Warnings       []string         `json:"warnings"`
	RainyMonths    []int            `json:"rainy_months"`
	WalkableCenter bool             `json:"walkable_center"`
	ProviderSlugs  []string         `json:"provider_slugs"`
	Note           LocalizedSeedDto `json:"note"`
}

// LocalOptionSeedDto overrides the national default price of one mode + vehicle at a destination.
type LocalOptionSeedDto struct {
	Mode         string           `json:"mode"`
	Vehicle      string           `json:"vehicle"`
	PriceUnit    string           `json:"price_unit"`
	PriceMinVnd  int64            `json:"price_min_vnd"`
	PriceMaxVnd  int64            `json:"price_max_vnd"`
	MinFareVnd   int64            `json:"min_fare_vnd"`
	Requirements []string         `json:"requirements"`
	Note         LocalizedSeedDto `json:"note"`
	VerifiedAt   *string          `json:"verified_at"`
}

type ArrivalPointSeedDto struct {
	Code      string            `json:"code"`
	Kind      string            `json:"kind"`
	Name      LocalizedSeedDto  `json:"name"`
	Lat       float64           `json:"lat"`
	Lng       float64           `json:"lng"`
	Transfers []TransferSeedDto `json:"transfers"`
}

type TransferSeedDto struct {
	Mode        string           `json:"mode"`
	Minutes     int              `json:"minutes"`
	PriceMinVnd int64            `json:"price_min_vnd"`
	PriceMaxVnd int64            `json:"price_max_vnd"`
	PriceUnit   string           `json:"price_unit"`
	Note        LocalizedSeedDto `json:"note"`
}

type RouteSeedDto struct {
	Slug           string           `json:"slug"`
	Origin         string           `json:"origin"`
	Mode           string           `json:"mode"`
	Title          LocalizedSeedDto `json:"title"`
	DurationMin    int              `json:"duration_min"`
	DeparturesOut  []string         `json:"departures_out"`
	DeparturesBack []string         `json:"departures_back"`
	PriceMinVnd    int64            `json:"price_min_vnd"`
	PriceMaxVnd    int64            `json:"price_max_vnd"`
	ArrivalPoint   string           `json:"arrival_point"`
	Pickup         LocalizedSeedDto `json:"pickup"`
	Pros           []string         `json:"pros"`
	Cons           []string         `json:"cons"`
	Providers      []string         `json:"providers"`
	Note           LocalizedSeedDto `json:"note"`
	VerifiedAt     *string          `json:"verified_at,omitempty"`
}

type TransportSeedResultDto struct {
	Providers     int `json:"providers"`
	Destinations  int `json:"destinations"`
	Routes        int `json:"routes"`
	ArrivalPoints int `json:"arrival_points"`
	LocalOptions  int `json:"local_options"`
	Removed       int `json:"removed"`
}

type ProviderDiscoveryRowDto struct {
	Destination string `json:"destination"`
	Status      string `json:"status"` // discovered | skipped_fresh | quota_reached | failed
	Calls       int    `json:"calls"`
	Found       int    `json:"found"`
	Created     int    `json:"created"`
	Rejected    int    `json:"rejected"`
	Error       string `json:"error,omitempty"`
}

type ProviderDiscoveryResultDto struct {
	Enabled        bool                      `json:"enabled"`
	Destinations   []ProviderDiscoveryRowDto `json:"destinations"`
	ExpiredDeleted int64                     `json:"expired_snapshots_deleted"`
	StoppedByQuota bool                      `json:"stopped_by_quota"`
}
