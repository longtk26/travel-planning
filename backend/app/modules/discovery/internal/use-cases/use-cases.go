package usecases

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/longtk26/travel-planning/backend/app/modules/database"
	"github.com/longtk26/travel-planning/backend/app/modules/discovery/domain"
	"github.com/longtk26/travel-planning/backend/app/modules/discovery/domain/entity"
	"github.com/longtk26/travel-planning/backend/app/modules/discovery/domain/rules"
	"github.com/longtk26/travel-planning/backend/app/modules/discovery/dto"
	"github.com/longtk26/travel-planning/backend/app/modules/discovery/internal/mapper"
	discoveryin "github.com/longtk26/travel-planning/backend/app/modules/discovery/ports/in"
	discoveryout "github.com/longtk26/travel-planning/backend/app/modules/discovery/ports/out"
	"github.com/longtk26/travel-planning/backend/configs"
	"github.com/longtk26/travel-planning/backend/pkg/exceptions"
	"github.com/longtk26/travel-planning/backend/pkg/geo"
	"github.com/rs/zerolog"
)

const (
	defaultPageSize   = 20
	topPlacesLimit    = 10
	defaultPhotoWidth = 800
)

// IDiscoveryUseCases is what the HTTP presenter needs (traveller-facing reads).
type IDiscoveryUseCases interface {
	ListDestinations(ctx context.Context, query dto.ListDestinationsQueryDto) (dto.DestinationListResponseDto, error)
	GetDestinationOverview(ctx context.Context, slug, lang string) (dto.DestinationOverviewDto, error)
	ListPlaces(ctx context.Context, destinationSlug string, query dto.ListPlacesQueryDto) (dto.PlacePageDto, error)
	GetPlaceDetail(ctx context.Context, placeID, lang string) (dto.PlaceDetailDto, error)
	GetPlacePhotoURL(ctx context.Context, placeID string, index, maxWidth int) (string, error)
	// Destinations on request.
	LookupDestination(ctx context.Context, q, lang string) (dto.DestinationLookupDto, error)
	RequestDestination(ctx context.Context, userID string, in dto.RequestDestinationDto) (dto.RequestDestinationResultDto, error)
	// The signed-in traveller's own list of requested destinations.
	ListMyDestinations(ctx context.Context, userID, lang string) (dto.MyDestinationsDto, error)
	OpenMyDestination(ctx context.Context, userID, slug string) error
	ForgetMyDestination(ctx context.Context, userID, slug string) error
}

var (
	_ IDiscoveryUseCases         = (*DiscoveryUseCases)(nil)
	_ discoveryin.IDiscoveryJobs = (*DiscoveryUseCases)(nil)
)

// transactor is satisfied by *database.TransactionStruct; an interface keeps use cases testable.
type transactor interface {
	Execute(ctx context.Context, fn func(ctx context.Context) error) error
}

type Settings struct {
	Ranking         rules.RankingParams
	SnapshotTTL     time.Duration
	RefreshBefore   time.Duration
	SyncBatchSize   int
	DailyCallBudget int
	MonthlyCaps     map[discoveryout.SKU]int // 0 or missing = no cap
	// Geocoding has its own daily budget (10,000 free calls/month, apart from the Places SKUs).
	DailyGeocodingBudget int
	// Destinations on request.
	MonthlyRequestCap    int
	DailyRequestsPerUser int

	DiscoveryRefreshAfter    time.Duration
	DiscoveryResultsPerQuery int
}

type DiscoveryUseCases struct {
	destinations domain.IDestinationRepository
	places       domain.IPlaceRepository
	usage        domain.IGoogleUsageRepository
	google       discoveryout.IGooglePlacesProvider
	geocoder     discoveryout.IGeocoder
	tx           transactor
	mapper       *mapper.DiscoveryMapper
	settings     Settings
	logger       zerolog.Logger
	now          func() time.Time
}

func NewDiscoveryUseCases(
	destinations domain.IDestinationRepository,
	places domain.IPlaceRepository,
	usage domain.IGoogleUsageRepository,
	google discoveryout.IGooglePlacesProvider,
	geocoder discoveryout.IGeocoder,
	tx *database.TransactionStruct,
	m *mapper.DiscoveryMapper,
	cfg *configs.Config,
	logger zerolog.Logger,
) *DiscoveryUseCases {
	return &DiscoveryUseCases{
		destinations: destinations,
		places:       places,
		usage:        usage,
		google:       google,
		geocoder:     geocoder,
		tx:           tx,
		mapper:       m,
		settings: Settings{
			Ranking: rules.RankingParams{
				MinReviewCount:        cfg.Ranking.MinReviewCount,
				ReviewCountPercentile: cfg.Ranking.ReviewCountPercentile,
				BoostStep:             cfg.Ranking.BoostStep,
			},
			SnapshotTTL:     cfg.Sync.SnapshotTTL,
			RefreshBefore:   cfg.Sync.RefreshBefore,
			SyncBatchSize:   cfg.Sync.BatchSize,
			DailyCallBudget: cfg.GooglePlaces.DailyCallBudget,
			MonthlyCaps: map[discoveryout.SKU]int{
				discoveryout.SKUTextSearchEnterprise:   cfg.GooglePlaces.MonthlyCapTextSearchEnterprise,
				discoveryout.SKUPlaceDetailsEnterprise: cfg.GooglePlaces.MonthlyCapPlaceDetailsEnterprise,
				discoveryout.SKUPlacePhoto:             cfg.GooglePlaces.MonthlyCapPlacePhotos,
				discoveryout.SKUGeocoding:              cfg.GooglePlaces.MonthlyCapGeocoding,
			},
			DailyGeocodingBudget:     cfg.GooglePlaces.DailyGeocodingBudget,
			MonthlyRequestCap:        cfg.Discovery.MonthlyRequestCap,
			DailyRequestsPerUser:     cfg.Discovery.DailyRequestsPerUser,
			DiscoveryRefreshAfter:    cfg.Discovery.RefreshAfter,
			DiscoveryResultsPerQuery: cfg.Discovery.ResultsPerQuery,
		},
		logger: logger,
		now:    time.Now,
	}
}

// publishedDestination loads a destination that travellers may see; drafts and "coming soon" are 404.
func (uc *DiscoveryUseCases) publishedDestination(ctx context.Context, slug string) (*entity.Destination, error) {
	d, err := uc.destinations.FindBySlug(ctx, slug)
	if errors.Is(err, domain.ErrNotFound) {
		return nil, exceptions.ErrNotFound("Destination not found", err)
	}
	if err != nil {
		return nil, exceptions.ErrInternalServerError("Failed to load destination", err)
	}
	if d.Status != entity.DestinationPublished {
		return nil, exceptions.ErrNotFound("Destination not found", nil)
	}
	return d, nil
}

// visiblePlace loads a non-hidden place of a published destination.
func (uc *DiscoveryUseCases) visiblePlace(ctx context.Context, placeID string) (*entity.Place, *entity.Destination, error) {
	if _, err := uuid.Parse(placeID); err != nil {
		return nil, nil, exceptions.ErrNotFound("Place not found", err)
	}
	p, err := uc.places.FindVisibleByID(ctx, placeID, uc.now())
	if errors.Is(err, domain.ErrNotFound) {
		return nil, nil, exceptions.ErrNotFound("Place not found", err)
	}
	if err != nil {
		return nil, nil, exceptions.ErrInternalServerError("Failed to load place", err)
	}
	d, err := uc.destinations.FindByID(ctx, p.DestinationID)
	if err != nil {
		return nil, nil, exceptions.ErrInternalServerError("Failed to load destination", err)
	}
	if d.Status != entity.DestinationPublished {
		return nil, nil, exceptions.ErrNotFound("Place not found", nil)
	}
	return p, d, nil
}

func (uc *DiscoveryUseCases) placeCards(d *entity.Destination, places []entity.Place, now time.Time, near *entity.GeoPoint) []dto.PlaceCardDto {
	cards := make([]dto.PlaceCardDto, 0, len(places))
	loc := rules.Location(d, now)
	for i := range places {
		p := &places[i]
		var openNow *bool
		var distance *float64
		if p.Snapshot != nil {
			openNow = rules.IsOpenNow(p.Snapshot.OpeningHours, now, loc)
			if near != nil && p.Snapshot.Location != nil {
				d := geo.HaversineMeters(near.Lat, near.Lng, p.Snapshot.Location.Lat, p.Snapshot.Location.Lng)
				distance = &d
			}
		}
		cards = append(cards, uc.mapper.PlaceToCard(p, openNow, distance))
	}
	return cards
}

// reserveGoogleCall must succeed before every Google call. It counts the call up front, so a failed
// call still counts (conservative), and refuses once the daily budget or the SKU's monthly cap is hit.
func (uc *DiscoveryUseCases) reserveGoogleCall(ctx context.Context, sku discoveryout.SKU) error {
	daily := uc.settings.DailyCallBudget
	if sku == discoveryout.SKUGeocoding {
		daily = uc.settings.DailyGeocodingBudget
	}
	return uc.usage.TryReserve(ctx, rules.GoogleBillingDay(uc.now()), string(sku), domain.GoogleUsageLimits{
		DailyCallBudget: daily,
		MonthlyCap:      uc.settings.MonthlyCaps[sku],
	})
}

func isQuotaReached(err error) bool {
	return errors.Is(err, domain.ErrDailyBudgetReached) || errors.Is(err, domain.ErrMonthlyFreeCapReached)
}

func (uc *DiscoveryUseCases) snapshotFromDetails(d *discoveryout.PlaceDetails) *entity.GoogleSnapshot {
	now := uc.now()
	return &entity.GoogleSnapshot{
		Rating:          d.Rating,
		UserRatingCount: d.UserRatingCount,
		PriceLevel:      d.PriceLevel,
		BusinessStatus:  d.BusinessStatus,
		OpeningHours:    d.OpeningHours,
		Location:        d.Location,
		Photos:          d.Photos,
		FetchedAt:       now,
		ExpiresAt:       now.Add(uc.settings.SnapshotTTL),
	}
}

func isClosedPermanently(d *discoveryout.PlaceDetails) bool {
	return d.BusinessStatus != nil && *d.BusinessStatus == entity.BusinessStatusClosedPermanently
}
