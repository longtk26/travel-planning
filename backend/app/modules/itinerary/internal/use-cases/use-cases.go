package usecases

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"time"

	"github.com/google/uuid"
	stayin "github.com/longtk26/travel-planning/backend/app/modules/accommodation/ports/in"
	accountin "github.com/longtk26/travel-planning/backend/app/modules/account/ports/in"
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

// IItineraryUseCases is what the HTTP presenter needs. Every trip operation takes the Caller: the trip's edit-token
// cookie (anonymous trips) and the signed-in Google account (owned and group trips, Epic 5).
type IItineraryUseCases interface {
	CreateTrip(ctx context.Context, caller Caller, in dto.CreateTripDto) (dto.TripDetailDto, string, error)
	GetTrip(ctx context.Context, tripID string, caller Caller, lang string) (dto.TripDetailDto, error)
	ListMyTrips(ctx context.Context, tokens map[string]string, caller Caller, lang string) (dto.TripListDto, error)
	UpdateTrip(ctx context.Context, tripID string, caller Caller, in dto.UpdateTripDto) (dto.TripDetailDto, error)
	GenerateItinerary(ctx context.Context, tripID string, caller Caller, in dto.GenerateDto) (dto.TripDetailDto, error)
	SaveItinerary(ctx context.Context, tripID string, caller Caller, in dto.SaveItineraryDto) (dto.TripDetailDto, error)
	ListVersions(ctx context.Context, tripID string, caller Caller) (dto.VersionListDto, error)
	RestoreVersion(ctx context.Context, tripID string, caller Caller, version int, lang string) (dto.TripDetailDto, error)
	SuggestAlternatives(ctx context.Context, tripID string, caller Caller, itemID, lang string) (dto.SuggestionListDto, error)
	GetTripTransport(ctx context.Context, tripID string, caller Caller, lang string) (dto.TripTransportDto, error)
	SaveTripTransport(ctx context.Context, tripID string, caller Caller, in dto.SaveTransportDto) (dto.TripTransportDto, error)
	GetTripStay(ctx context.Context, tripID string, caller Caller, in dto.StayFilterDto) (dto.TripStayDto, error)
	SaveTripStay(ctx context.Context, tripID string, caller Caller, in dto.SaveStayDto) (dto.TripStayDto, error)

	// Epic 5: group trips.
	CreateGroup(ctx context.Context, tripID string, caller Caller, in dto.CreateGroupDto) (dto.GroupDto, error)
	GetGroup(ctx context.Context, tripID string, caller Caller, lang string) (dto.GroupDto, error)
	UpdateGroup(ctx context.Context, tripID string, caller Caller, in dto.UpdateGroupDto) (dto.GroupDto, error)
	InviteAction(ctx context.Context, tripID string, caller Caller, in dto.InviteActionDto) (dto.GroupDto, error)
	AddMember(ctx context.Context, tripID string, caller Caller, in dto.AddMemberDto) (dto.GroupDto, error)
	ChangeRole(ctx context.Context, tripID, memberID string, caller Caller, in dto.ChangeRoleDto) (dto.GroupDto, error)
	TransferOwnership(ctx context.Context, tripID, memberID string, caller Caller, lang string) (dto.GroupDto, error)
	RemoveMember(ctx context.Context, tripID, memberID string, caller Caller, in dto.RemoveMemberQueryDto) (dto.GroupDto, error)
	ResolveClaim(ctx context.Context, tripID, memberID string, caller Caller, approve bool, lang string) (dto.GroupDto, error)
	GetInvite(ctx context.Context, code string, caller Caller, lang string) (dto.InvitePreviewDto, error)
	JoinInvite(ctx context.Context, code string, caller Caller, in dto.JoinDto) (dto.JoinResultDto, error)
	ListCosts(ctx context.Context, tripID string, caller Caller, lang string) (dto.CostsDto, error)
	CreateCost(ctx context.Context, tripID string, caller Caller, in dto.CostNoteDto) (dto.CostsDto, error)
	UpdateCost(ctx context.Context, tripID, noteID string, caller Caller, in dto.CostNoteDto) (dto.CostsDto, error)
	DeleteCost(ctx context.Context, tripID, noteID string, caller Caller, lang string) (dto.CostsDto, error)

	// Epic 7: settle up (no SePay; the app never holds money).
	SetPayout(ctx context.Context, tripID, memberID string, caller Caller, in dto.PayoutDto) (dto.CostsDto, error)
	SetPayoutImage(ctx context.Context, tripID, memberID string, caller Caller, image []byte, lang string) (dto.CostsDto, error)
	DeletePayout(ctx context.Context, tripID, memberID string, caller Caller, lang string) (dto.CostsDto, error)
	PayoutImage(ctx context.Context, tripID, memberID string, caller Caller) ([]byte, string, error)
	RecordPayment(ctx context.Context, tripID string, caller Caller, in dto.PaymentDto) (dto.CostsDto, error)
	ConfirmPayment(ctx context.Context, tripID, paymentID string, caller Caller, lang string) (dto.CostsDto, error)
	DeletePayment(ctx context.Context, tripID, paymentID string, caller Caller, lang string) (dto.CostsDto, error)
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
	groups    domain.IGroupRepository
	templates domain.ITemplateRepository
	logs      domain.IGenerationLogRepository
	catalog   discoveryin.IPlaceCatalog
	transport transportin.ITransportCatalog
	stays     stayin.IStayCatalog
	users     accountin.IUserDirectory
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
	groups domain.IGroupRepository,
	templates domain.ITemplateRepository,
	logs domain.IGenerationLogRepository,
	catalog discoveryin.IPlaceCatalog,
	transport transportin.ITransportCatalog,
	stays stayin.IStayCatalog,
	users accountin.IUserDirectory,
	proposer itineraryout.IItineraryProposer,
	tx *database.TransactionStruct,
	m *mapper.ItineraryMapper,
	cfg *configs.Config,
	logger zerolog.Logger,
) *ItineraryUseCases {
	return &ItineraryUseCases{
		trips:     trips,
		groups:    groups,
		templates: templates,
		logs:      logs,
		catalog:   catalog,
		transport: transport,
		stays:     stays,
		users:     users,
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
