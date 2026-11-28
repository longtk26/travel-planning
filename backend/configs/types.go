package configs

import "time"

type ServerConfig struct {
	Port     string `mapstructure:"PORT"`
	Env      string `mapstructure:"ENV"`
	LogLevel string `mapstructure:"LOG_LEVEL"`
}

type DatabaseConfig struct {
	Host     string `mapstructure:"DB_HOST"`
	Port     string `mapstructure:"DB_PORT"`
	User     string `mapstructure:"DB_USER"`
	Password string `mapstructure:"DB_PASSWORD"`
	Name     string `mapstructure:"DB_NAME"`
}

type GooglePlacesConfig struct {
	APIKey          string        // empty disables Google calls (curated data only)
	BaseURL         string        // Places API (New) base URL
	LanguageCode    string        // language for display names and weekday descriptions
	QPS             float64       // client-side rate limit
	MaxRetries      int           // retries on 429/5xx/network errors, with exponential backoff
	Timeout         time.Duration // per-request HTTP timeout
	DailyCallBudget int           // max Google calls per billing day (Pacific Time) across all SKUs; 0 = no limit

	// Monthly caps per SKU (billing month, Pacific Time). Google gives 1,000 free calls/month for each of
	// these SKUs; keeping caps at or below that means we never pay. 0 = no cap (pay as you go).
	MonthlyCapTextSearchEnterprise   int
	MonthlyCapPlaceDetailsEnterprise int
	MonthlyCapPlacePhotos            int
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
}

type Config struct {
	Server       ServerConfig
	Database     DatabaseConfig
	GooglePlaces GooglePlacesConfig
	Ranking      RankingConfig
	Sync         SyncConfig
	Discovery    DiscoveryConfig
}
