package usecases

import (
	"context"
	"errors"
	"time"

	"github.com/longtk26/travel-planning/backend/app/modules/database"
	discoveryin "github.com/longtk26/travel-planning/backend/app/modules/discovery/ports/in"
	"github.com/longtk26/travel-planning/backend/app/modules/transport/domain"
	"github.com/longtk26/travel-planning/backend/app/modules/transport/internal/mapper"
	transportin "github.com/longtk26/travel-planning/backend/app/modules/transport/ports/in"
	"github.com/longtk26/travel-planning/backend/configs"
	"github.com/longtk26/travel-planning/backend/pkg/exceptions"
	"github.com/rs/zerolog"
)

// ITransportUseCases is what the HTTP presenter needs (public, no account).
type ITransportUseCases interface {
	GetGuide(ctx context.Context, destinationSlug, origin, lang string) (transportin.DestinationGuide, error)
}

var (
	_ ITransportUseCases            = (*TransportUseCases)(nil)
	_ transportin.ITransportCatalog = (*TransportUseCases)(nil)
	_ transportin.ITransportJobs    = (*TransportUseCases)(nil)
)

// transactor is satisfied by *database.TransactionStruct; an interface keeps use cases testable.
type transactor interface {
	Execute(ctx context.Context, fn func(ctx context.Context) error) error
}

type Settings struct {
	DiscoveryRefreshAfter time.Duration // re-discover rental providers after this long (< 30 days)
	ResultsPerQuery       int
	SnapshotTTL           time.Duration // ≤ 30 days (Google terms)
}

type TransportUseCases struct {
	catalog   domain.ICatalogRepository
	providers domain.IProviderRepository
	places    discoveryin.IPlaceCatalog
	search    discoveryin.IBusinessSearch
	tx        transactor
	mapper    *mapper.TransportMapper
	settings  Settings
	logger    zerolog.Logger
	now       func() time.Time
}

func NewTransportUseCases(
	catalog domain.ICatalogRepository,
	providers domain.IProviderRepository,
	places discoveryin.IPlaceCatalog,
	search discoveryin.IBusinessSearch,
	tx *database.TransactionStruct,
	m *mapper.TransportMapper,
	cfg *configs.Config,
	logger zerolog.Logger,
) *TransportUseCases {
	return &TransportUseCases{
		catalog:   catalog,
		providers: providers,
		places:    places,
		search:    search,
		tx:        tx,
		mapper:    m,
		settings: Settings{
			DiscoveryRefreshAfter: cfg.Discovery.RefreshAfter,
			ResultsPerQuery:       cfg.Discovery.ResultsPerQuery,
			SnapshotTTL:           cfg.Sync.SnapshotTTL,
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

// destinationBySlug resolves a published destination (vi or en slug).
func (uc *TransportUseCases) destinationBySlug(ctx context.Context, slug string) (discoveryin.PlanningDestination, error) {
	d, err := uc.places.FindPlanningDestination(ctx, slug)
	if errors.Is(err, discoveryin.ErrDestinationNotFound) {
		return d, exceptions.ErrNotFound("Destination not found", err)
	}
	if err != nil {
		return d, exceptions.ErrInternalServerError("Failed to load destination", err)
	}
	return d, nil
}
