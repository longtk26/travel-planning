package database

import (
	"fmt"
	"log"
	"os"
	"time"

	"github.com/longtk26/travel-planning/backend/configs"
	"github.com/rs/zerolog"
	"go.uber.org/fx"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

func InitDatabaseConnection(config *configs.Config, logger zerolog.Logger) (*gorm.DB, error) {
	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=%s TimeZone=UTC",
		config.Database.Host,
		config.Database.User,
		config.Database.Password,
		config.Database.Name,
		config.Database.Port,
		config.Database.SSLMode,
	)
	logger.Info().Msg("Connecting to the database...")
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		// Repositories translate ErrRecordNotFound themselves; don't log expected misses.
		Logger: gormlogger.New(log.New(os.Stdout, "\r\n", log.LstdFlags), gormlogger.Config{
			SlowThreshold:             200 * time.Millisecond,
			LogLevel:                  gormlogger.Warn,
			IgnoreRecordNotFoundError: true,
			Colorful:                  true,
		}),
	})
	if err != nil {
		logger.Error().Err(err).Msg("Failed to connect to the database")
		return nil, fmt.Errorf("connect database: %w", err)
	}
	return db, nil
}

func NewDatabaseModule() fx.Option {
	return fx.Options(
		fx.Provide(InitDatabaseConnection),
		fx.Provide(NewTransaction),
	)
}
