package configs

import (
	"os"
	"strconv"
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
			Port: getEnv("PORT", "8080"),
			Env:  getEnv("ENV", "development"),
		},
		Database: DatabaseConfig{
			Host:     getEnv("DB_HOST", "localhost"),
			Port:     getEnv("DB_PORT", "5432"),
			User:     getEnv("DB_USER", "postgres"),
			Password: getEnv("DB_PASSWORD", "postgres"),
			Name:     getEnv("DB_NAME", "travel_planning"),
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
		},
		Ranking: RankingConfig{
			MinReviewCount:        getEnvInt("RANKING_MIN_REVIEW_COUNT", 30),
			ReviewCountPercentile: getEnvFloat("RANKING_REVIEW_COUNT_PERCENTILE", 70),
			BoostStep:             getEnvFloat("RANKING_BOOST_STEP", 0.25),
		},
		Sync: SyncConfig{
			SnapshotTTL:   time.Duration(min(getEnvInt("GOOGLE_SNAPSHOT_TTL_DAYS", maxSnapshotTTLDays), maxSnapshotTTLDays)) * day,
			RefreshBefore: time.Duration(getEnvInt("GOOGLE_SNAPSHOT_REFRESH_BEFORE_DAYS", 5)) * day,
			BatchSize:     getEnvInt("GOOGLE_SYNC_BATCH_SIZE", 200),
		},
	}
}

func InitLoggerConfig() zerolog.Logger {
	zerolog.SetGlobalLevel(zerolog.DebugLevel)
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
