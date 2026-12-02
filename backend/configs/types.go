package configs

import "time"

type ServerConfig struct {
	Port     string `mapstructure:"PORT"`
	Env      string `mapstructure:"ENV"`
	LogLevel string `mapstructure:"LOG_LEVEL"`
}

type DatabaseConfig struct {
	URL      string `mapstructure:"DB_URL"` // when set, used instead of the DB_* fields below (and by migrations)
	Host     string `mapstructure:"DB_HOST"`
	Port     string `mapstructure:"DB_PORT"`
	User     string `mapstructure:"DB_USER"`
	Password string `mapstructure:"DB_PASSWORD"`
	Name     string `mapstructure:"DB_NAME"`
	SSLMode  string `mapstructure:"DB_SSLMODE"` // disable (local) | require | verify-full (managed Postgres)
}

type GooglePlacesConfig struct {
	APIKey          string        // empty disables Google calls (curated data only)
	BaseURL         string        // Places API (New) base URL
	LanguageCode    string        // language for display names and weekday descriptions
	QPS             float64       // client-side rate limit
	MaxRetries      int           // retries on 429/5xx/network errors, with exponential backoff
	Timeout         time.Duration // per-request HTTP timeout
	DailyCallBudget int           // max Places calls per billing day (Pacific Time) across the Places SKUs; 0 = no limit

	// Monthly caps per SKU (billing month, Pacific Time). Google gives 1,000 free calls/month for each of
	// these SKUs; keeping caps at or below that means we never pay. 0 = no cap (pay as you go).
	MonthlyCapTextSearchEnterprise   int
	MonthlyCapPlaceDetailsEnterprise int
	MonthlyCapPlacePhotos            int

	// Geocoding API (destinations on request): an Essentials SKU with 10,000 free calls/month, budgeted apart from
	// the Places calls so traveller searches can never use up place discovery.
	GeocodingBaseURL     string
	MonthlyCapGeocoding  int
	DailyGeocodingBudget int
}

type RankingConfig struct {
	MinReviewCount        int
	ReviewCountPercentile float64
	BoostStep             float64
}

type SyncConfig struct {
	SnapshotTTL   time.Duration // capped at 30 days (Google Maps Platform terms)
	RefreshBefore time.Duration // refresh snapshots expiring within this window
	BatchSize     int           // max places refreshed per run
}

type DiscoveryConfig struct {
	RefreshAfter    time.Duration // re-run Google discovery for a destination after this long (< 30 days)
	ResultsPerQuery int           // places requested per category search (max 20)

	// Destinations on request: prepared in the background by the API process (never inside a request).
	PrepareRequests      bool // run the background preparer in the API process
	MonthlyRequestCap    int  // new requested destinations per calendar month (7 Text Search calls each)
	DailyRequestsPerUser int
}

type ItineraryConfig struct {
	AnthropicAPIKey   string        // empty = no LLM: the heuristic planner and templates generate plans
	LLMModel          string        // default claude-opus-5-5
	LLMEffort         string        // low | medium | high: lower keeps generation under the 20 s target
	LLMMaxTokens      int           // per proposal
	LLMInputUsdPerMT  float64       // price per million input tokens, for the per-generation cost log
	LLMOutputUsdPerMT float64       // price per million output tokens
	GenerationTimeout time.Duration // whole pipeline incl. repair rounds; falls back to template/heuristic after
	RepairRounds      int           // max LLM repair rounds (E2-S4: 2)
	KeepVersions      int           // itinerary versions kept per trip (E2-S6: 20)
	EditCookieMaxAge  time.Duration // lifetime of the anonymous edit-token cookie
	CookieSecure      bool          // Secure flag on cookies (on outside development)
}

// AccommodationConfig: affiliate ids appended to booking links when we have partner accounts (E4-S4).
type AccommodationConfig struct {
	AgodaCID   string
	BookingAID string
}

// AuthConfig: Google sign-in (the only account type) and sessions.
type AuthConfig struct {
	GoogleClientID     string // empty = sign-in disabled (the API reports "not configured")
	GoogleClientSecret string
	AppBaseURL         string        // public site origin; the OAuth redirect URI is <AppBaseURL>/api/v1/auth/google/callback
	SessionMaxAge      time.Duration // sliding: renewed when the session token rotates
	SessionRotateAfter time.Duration // a session token older than this is replaced on the next request
	CookieSecure       bool
	// AdminEmails are the Google accounts (lower case) that may open the admin pages. Empty = nobody.
	AdminEmails []string
}

type Config struct {
	Server        ServerConfig
	Database      DatabaseConfig
	GooglePlaces  GooglePlacesConfig
	Ranking       RankingConfig
	Sync          SyncConfig
	Discovery     DiscoveryConfig
	Itinerary     ItineraryConfig
	Accommodation AccommodationConfig
	Auth          AuthConfig
}
