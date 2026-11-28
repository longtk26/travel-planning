package usecases

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"time"

	"github.com/google/uuid"
	stayin "github.com/longtk26/travel-planning/backend/app/modules/accommodation/ports/in"
	"github.com/longtk26/travel-planning/backend/app/modules/database"
	discoveryin "github.com/longtk26/travel-planning/backend/app/modules/discovery/ports/in"
	"github.com/longtk26/travel-planning/backend/app/modules/itinerary/domain"
	"github.com/longtk26/travel-planning/backend/app/modules/itinerary/domain/entity"
	"github.com/longtk26/travel-planning/backend/app/modules/itinerary/dto"
	"github.com/longtk26/travel-planning/backend/app/modules/itinerary/internal/mapper"
	itineraryin "github.com/longtk26/travel-planning/backend/app/modules/itinerary/ports/in"
	itineraryout "github.com/longtk26/travel-planning/backend/app/modules/itinerary/ports/out"
	transportin "github.com/longtk26/travel-planning/backend/app/modules/transport/ports/in"
	"github.com/longtk26/travel-planning/backend/configs"
	"github.com/longtk26/travel-planning/backend/pkg/exceptions"
	"github.com/rs/zerolog"
)

// IItineraryUseCases is what the HTTP presenter needs. Every trip operation takes the edit token from the
// trip's cookie: until accounts exist (Epic 8) the token is the only proof of ownership.
type IItineraryUseCases interface {
	CreateTrip(ctx context.Context, in dto.CreateTripDto) (dto.TripDetailDto, string, error)
	GetTrip(ctx context.Context, tripID, token, lang string) (dto.TripDetailDto, error)
	ListMyTrips(ctx context.Context, tokens map[string]string, lang string) (dto.TripListDto, error)
	UpdateTrip(ctx context.Context, tripID, token string, in dto.UpdateTripDto) (dto.TripDetailDto, error)
	GenerateItinerary(ctx context.Context, tripID, token string, in dto.GenerateDto) (dto.TripDetailDto, error)
	SaveItinerary(ctx context.Context, tripID, token string, in dto.SaveItineraryDto) (dto.TripDetailDto, error)
	ListVersions(ctx context.Context, tripID, token string) (dto.VersionListDto, error)
	RestoreVersion(ctx context.Context, tripID, token string, version int, lang string) (dto.TripDetailDto, error)
	SuggestAlternatives(ctx context.Context, tripID, token, itemID, lang string) (dto.SuggestionListDto, error)
	GetTripTransport(ctx context.Context, tripID, token, lang string) (dto.TripTransportDto, error)
	SaveTripTransport(ctx context.Context, tripID, token string, in dto.SaveTransportDto) (dto.TripTransportDto, error)
	GetTripStay(ctx context.Context, tripID, token string, in dto.StayFilterDto) (dto.TripStayDto, error)
	SaveTripStay(ctx context.Context, tripID, token string, in dto.SaveStayDto) (dto.TripStayDto, error)
}

var (
	_ IItineraryUseCases         = (*ItineraryUseCases)(nil)
	_ itineraryin.IItineraryJobs = (*ItineraryUseCases)(nil)
)

// transactor is satisfied by *database.TransactionStruct; an interface keeps use cases testable.
type transactor interface {
	Execute(ctx context.Context, fn func(ctx context.Context) error) error
}

type Settings struct {
	GenerationTimeout time.Duration
	RepairRounds      int
	KeepVersions      int
	InputUsdPerMT     float64
	OutputUsdPerMT    float64
}

type ItineraryUseCases struct {
	trips     domain.ITripRepository
	templates domain.ITemplateRepository
	logs      domain.IGenerationLogRepository
	catalog   discoveryin.IPlaceCatalog
	transport transportin.ITransportCatalog
	stays     stayin.IStayCatalog
	proposer  itineraryout.IItineraryProposer
	tx        transactor
	mapper    *mapper.ItineraryMapper
	settings  Settings
	logger    zerolog.Logger
	now       func() time.Time
	newID     func() string
}

func NewItineraryUseCases(
	trips domain.ITripRepository,
	templates domain.ITemplateRepository,
	logs domain.IGenerationLogRepository,
	catalog discoveryin.IPlaceCatalog,
	transport transportin.ITransportCatalog,
	stays stayin.IStayCatalog,
	proposer itineraryout.IItineraryProposer,
	tx *database.TransactionStruct,
	m *mapper.ItineraryMapper,
	cfg *configs.Config,
	logger zerolog.Logger,
) *ItineraryUseCases {
	return &ItineraryUseCases{
		trips:     trips,
		templates: templates,
		logs:      logs,
		catalog:   catalog,
		transport: transport,
		stays:     stays,
		proposer:  proposer,
		tx:        tx,
		mapper:    m,
		settings: Settings{
			GenerationTimeout: cfg.Itinerary.GenerationTimeout,
			RepairRounds:      cfg.Itinerary.RepairRounds,
			KeepVersions:      cfg.Itinerary.KeepVersions,
			InputUsdPerMT:     cfg.Itinerary.LLMInputUsdPerMT,
			OutputUsdPerMT:    cfg.Itinerary.LLMOutputUsdPerMT,
		},
		logger: logger,
		now:    time.Now,
		newID:  uuid.NewString,
	}
}

// newEditToken returns a random token for the cookie and the hash stored with the trip.
func newEditToken() (token, hash string, err error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", "", err
	}
	token = base64.RawURLEncoding.EncodeToString(b)
	return token, hashToken(token), nil
}

func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

var errTripNotFound = exceptions.ErrNotFound("Trip not found", nil)

// authorizeTrip loads a trip the caller may edit. A wrong or missing token looks exactly like a missing trip.
func (uc *ItineraryUseCases) authorizeTrip(ctx context.Context, tripID, token string) (*entity.Trip, error) {
	if _, err := uuid.Parse(tripID); err != nil || token == "" {
		return nil, errTripNotFound
	}
	trip, err := uc.trips.FindByID(ctx, tripID)
	if errors.Is(err, domain.ErrNotFound) {
		return nil, errTripNotFound
	}
	if err != nil {
		return nil, exceptions.ErrInternalServerError("Failed to load trip", err)
	}
	if subtle.ConstantTimeCompare([]byte(hashToken(token)), []byte(trip.EditTokenHash)) != 1 {
		return nil, errTripNotFound
	}
	return trip, nil
}

func (uc *ItineraryUseCases) destination(ctx context.Context, id string) (discoveryin.PlanningDestination, error) {
	d, err := uc.catalog.FindPlanningDestinationByID(ctx, id)
	if errors.Is(err, discoveryin.ErrDestinationNotFound) {
		return d, exceptions.ErrNotFound("Destination not found", err)
	}
	if err != nil {
		return d, exceptions.ErrInternalServerError("Failed to load destination", err)
	}
	return d, nil
}

// saveItinerary stores a new version in a transaction, translating a stale base version into 409.
func (uc *ItineraryUseCases) saveItinerary(ctx context.Context, in domain.SaveItineraryInput) error {
	in.KeepVersions = uc.settings.KeepVersions
	in.Days = withoutStayLocation(in.Days)
	err := uc.tx.Execute(ctx, func(txCtx context.Context) error {
		_, err := uc.trips.SaveItinerary(txCtx, in)
		return err
	})
	if errors.Is(err, domain.ErrVersionConflict) {
		return exceptions.ErrConflict("The itinerary was changed elsewhere; reload and try again", err)
	}
	if err != nil {
		return exceptions.ErrInternalServerError("Failed to save itinerary", err)
	}
	return nil
}

func (uc *ItineraryUseCases) saveLog(ctx context.Context, log *entity.GenerationLog) {
	if err := uc.logs.Save(context.WithoutCancel(ctx), log); err != nil {
		uc.logger.Warn().Err(err).Msg("failed to save itinerary generation log")
	}
}

func normLang(s string) string {
	if s == "en" {
		return "en"
	}
	return "vi"
}
