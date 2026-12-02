package configs

import (
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
	"github.com/rs/zerolog"
)

// Google Maps Platform terms: Places content other than place_id may be cached for at most 30 days.
const maxSnapshotTTLDays = 30

func LoadConfig() *Config {
	// .env is optional: real environment variables (CI, containers) take precedence.
	_ = godotenv.Load()

	day := 24 * time.Hour
	return &Config{
		Server: ServerConfig{
			Port:     getEnv("PORT", "8080"),
			Env:      getEnv("ENV", "development"),
			LogLevel: getEnv("LOG_LEVEL", "info"),
		},
		Database: DatabaseConfig{
			URL:      getEnv("DB_URL", ""),
			Host:     getEnv("DB_HOST", "localhost"),
			Port:     getEnv("DB_PORT", "5432"),
			User:     getEnv("DB_USER", "postgres"),
			Password: getEnv("DB_PASSWORD", "postgres"),
			Name:     getEnv("DB_NAME", "travel_planning"),
			SSLMode:  getEnv("DB_SSLMODE", "disable"),
		},
		GooglePlaces: GooglePlacesConfig{
			APIKey:          getEnv("GOOGLE_PLACES_API_KEY", ""),
			BaseURL:         getEnv("GOOGLE_PLACES_BASE_URL", "https://places.googleapis.com/v1"),
			LanguageCode:    getEnv("GOOGLE_PLACES_LANGUAGE", "vi"),
			QPS:             getEnvFloat("GOOGLE_PLACES_QPS", 5),
			MaxRetries:      getEnvInt("GOOGLE_PLACES_MAX_RETRIES", 3),
			Timeout:         time.Duration(getEnvInt("GOOGLE_PLACES_TIMEOUT_SECONDS", 10)) * time.Second,
			DailyCallBudget: getEnvInt("GOOGLE_PLACES_DAILY_CALL_BUDGET", 500),
			// Defaults keep a 50-call margin under Google's 1,000 free calls (retries, calls made outside the app).
			MonthlyCapTextSearchEnterprise:   getEnvInt("GOOGLE_PLACES_MONTHLY_CAP_TEXT_SEARCH", 950),
			MonthlyCapPlaceDetailsEnterprise: getEnvInt("GOOGLE_PLACES_MONTHLY_CAP_PLACE_DETAILS", 950),
			MonthlyCapPlacePhotos:            getEnvInt("GOOGLE_PLACES_MONTHLY_CAP_PHOTOS", 950),
			GeocodingBaseURL:                 getEnv("GOOGLE_GEOCODING_BASE_URL", "https://maps.googleapis.com/maps/api/geocode/json"),
			MonthlyCapGeocoding:              getEnvInt("GOOGLE_GEOCODING_MONTHLY_CAP", 9500),
			DailyGeocodingBudget:             getEnvInt("GOOGLE_GEOCODING_DAILY_BUDGET", 400),
		},
		Ranking: RankingConfig{
			MinReviewCount:        getEnvInt("RANKING_MIN_REVIEW_COUNT", 30),
			ReviewCountPercentile: getEnvFloat("RANKING_REVIEW_COUNT_PERCENTILE", 70),
			BoostStep:             getEnvFloat("RANKING_BOOST_STEP", 0.25),
		},
		Discovery: DiscoveryConfig{
			RefreshAfter:         time.Duration(min(getEnvInt("GOOGLE_DISCOVERY_REFRESH_DAYS", 25), maxSnapshotTTLDays-1)) * day,
			ResultsPerQuery:      min(getEnvInt("GOOGLE_DISCOVERY_RESULTS_PER_QUERY", 10), 20),
			PrepareRequests:      getEnv("DESTINATION_REQUESTS_PREPARE", "true") == "true",
			MonthlyRequestCap:    getEnvInt("DESTINATION_REQUESTS_MONTHLY_CAP", 50),
			DailyRequestsPerUser: getEnvInt("DESTINATION_REQUESTS_PER_USER_DAILY", 5),
		},
		Auth: AuthConfig{
			GoogleClientID:     getEnv("GOOGLE_OAUTH_CLIENT_ID", ""),
			GoogleClientSecret: getEnv("GOOGLE_OAUTH_CLIENT_SECRET", ""),
			AppBaseURL:         getEnv("APP_BASE_URL", "http://localhost:3000"),
			SessionMaxAge:      time.Duration(getEnvInt("SESSION_MAX_AGE_DAYS", 30)) * day,
			AdminEmails:        getEnvList("ADMIN_EMAILS"),
			SessionRotateAfter: time.Duration(getEnvInt("SESSION_ROTATE_HOURS", 24)) * time.Hour,
			CookieSecure:       getEnv("ENV", "development") != "development",
		},
		Accommodation: AccommodationConfig{
			AgodaCID:   getEnv("AGODA_AFFILIATE_CID", ""),
			BookingAID: getEnv("BOOKING_AFFILIATE_AID", ""),
		},
		Itinerary: ItineraryConfig{
			AnthropicAPIKey:   getEnv("ANTHROPIC_API_KEY", ""),
			LLMModel:          getEnv("ITINERARY_LLM_MODEL", "claude-opus-5-5"),
			LLMEffort:         getEnv("ITINERARY_LLM_EFFORT", "low"),
			LLMMaxTokens:      getEnvInt("ITINERARY_LLM_MAX_TOKENS", 8000),
			LLMInputUsdPerMT:  getEnvFloat("ITINERARY_LLM_INPUT_USD_PER_MTOK", 4),
			LLMOutputUsdPerMT: getEnvFloat("ITINERARY_LLM_OUTPUT_USD_PER_MTOK", 20),
			GenerationTimeout: time.Duration(getEnvInt("ITINERARY_GENERATION_TIMEOUT_SECONDS", 20)) * time.Second,
			RepairRounds:      min(getEnvInt("ITINERARY_REPAIR_ROUNDS", 2), 2),
			KeepVersions:      getEnvInt("ITINERARY_KEEP_VERSIONS", 20),
			EditCookieMaxAge:  time.Duration(getEnvInt("TRIP_EDIT_COOKIE_DAYS", 90)) * day,
			CookieSecure:      getEnv("ENV", "development") != "development",
		},
		Sync: SyncConfig{
			SnapshotTTL:   time.Duration(min(getEnvInt("GOOGLE_SNAPSHOT_TTL_DAYS", maxSnapshotTTLDays), maxSnapshotTTLDays)) * day,
			RefreshBefore: time.Duration(getEnvInt("GOOGLE_SNAPSHOT_REFRESH_BEFORE_DAYS", 5)) * day,
			BatchSize:     getEnvInt("GOOGLE_SYNC_BATCH_SIZE", 200),
		},
	}
}

// InitLoggerConfig takes the config so .env is loaded before LOG_LEVEL is read (debug | info | warn | error).
func InitLoggerConfig(cfg *Config) zerolog.Logger {
	level, err := zerolog.ParseLevel(cfg.Server.LogLevel)
	if err != nil || cfg.Server.LogLevel == "" {
		level = zerolog.InfoLevel
	}
	zerolog.SetGlobalLevel(level)
	zerolog.TimeFieldFormat = zerolog.TimeFormatUnix
	// set log output to console
	consoleLogger := zerolog.ConsoleWriter{Out: os.Stdout}
	return zerolog.New(consoleLogger).With().Timestamp().Logger()
}

func getEnv(key string, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}

	return value
}

// getEnvList reads a comma-separated list, trimmed and in lower case.
func getEnvList(key string) []string {
	var out []string
	for _, v := range strings.Split(os.Getenv(key), ",") {
		if v = strings.ToLower(strings.TrimSpace(v)); v != "" {
			out = append(out, v)
		}
	}
	return out
}

func getEnvInt(key string, fallback int) int {
	value, err := strconv.Atoi(os.Getenv(key))
	if err != nil {
		return fallback
	}
	return value
}

func getEnvFloat(key string, fallback float64) float64 {
	value, err := strconv.ParseFloat(os.Getenv(key), 64)
	if err != nil {
		return fallback
	}
	return value
}
