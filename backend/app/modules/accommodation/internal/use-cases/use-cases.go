package usecases

import (
	"context"
	"errors"
	"time"

	"github.com/longtk26/travel-planning/backend/app/modules/accommodation/domain"
	"github.com/longtk26/travel-planning/backend/app/modules/accommodation/domain/rules"
	"github.com/longtk26/travel-planning/backend/app/modules/accommodation/dto"
	"github.com/longtk26/travel-planning/backend/app/modules/accommodation/internal/mapper"
	stayin "github.com/longtk26/travel-planning/backend/app/modules/accommodation/ports/in"
	"github.com/longtk26/travel-planning/backend/app/modules/database"
	discoveryin "github.com/longtk26/travel-planning/backend/app/modules/discovery/ports/in"
	"github.com/longtk26/travel-planning/backend/configs"
	"github.com/longtk26/travel-planning/backend/pkg/exceptions"
	"github.com/rs/zerolog"
)

// IAccommodationUseCases is what the HTTP presenter needs (public, no account).
type IAccommodationUseCases interface {
	GetDestinationStays(ctx context.Context, destinationSlug string, q dto.StayQueryDto) (stayin.DestinationStays, error)
	// BookingRedirect records a booking-link click and returns the channel URL (E4-S4).
	BookingRedirect(ctx context.Context, stayID string, q dto.BookQueryDto) (string, error)
}

var (
	_ IAccommodationUseCases    = (*AccommodationUseCases)(nil)
	_ stayin.IStayCatalog       = (*AccommodationUseCases)(nil)
	_ stayin.IAccommodationJobs = (*AccommodationUseCases)(nil)
)

type transactor interface {
	Execute(ctx context.Context, fn func(ctx context.Context) error) error
}

type Settings struct {
	DiscoveryRefreshAfter time.Duration
	ResultsPerQuery       int
	SnapshotTTL           time.Duration
	Affiliates            rules.Affiliates
}

type AccommodationUseCases struct {
	areas    domain.IAreaRepository
	stays    domain.IStayRepository
	places   discoveryin.IPlaceCatalog
	search   discoveryin.IBusinessSearch
	tx       transactor
	mapper   *mapper.AccommodationMapper
	settings Settings
	logger   zerolog.Logger
	now      func() time.Time
}

func NewAccommodationUseCases(
	areas domain.IAreaRepository,
	stays domain.IStayRepository,
	places discoveryin.IPlaceCatalog,
	search discoveryin.IBusinessSearch,
	tx *database.TransactionStruct,
	m *mapper.AccommodationMapper,
	cfg *configs.Config,
	logger zerolog.Logger,
) *AccommodationUseCases {
	return &AccommodationUseCases{
		areas: areas, stays: stays, places: places, search: search, tx: tx, mapper: m,
		settings: Settings{
			DiscoveryRefreshAfter: cfg.Discovery.RefreshAfter,
			ResultsPerQuery:       cfg.Discovery.ResultsPerQuery,
			SnapshotTTL:           cfg.Sync.SnapshotTTL,
			Affiliates:            rules.Affiliates{AgodaCID: cfg.Accommodation.AgodaCID, BookingAID: cfg.Accommodation.BookingAID},
		},
		logger: logger,
		now:    time.Now,
	}
}

func normLang(s string) string {
	if s == "en" {
		return "en"
	}
	return "vi"
}

func (uc *AccommodationUseCases) destinationBySlug(ctx context.Context, slug string) (discoveryin.PlanningDestination, error) {
	d, err := uc.places.FindPlanningDestination(ctx, slug)
	if errors.Is(err, discoveryin.ErrDestinationNotFound) {
		return d, exceptions.ErrNotFound("Destination not found", err)
	}
	if err != nil {
		return d, exceptions.ErrInternalServerError("Failed to load destination", err)
	}
	return d, nil
}

func destinationName(d discoveryin.PlanningDestination, lang string) string {
	if lang == "en" && d.NameEn != "" {
		return d.NameEn
	}
	return d.NameVi
}
