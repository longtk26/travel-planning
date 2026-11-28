package usecases

import (
	"context"
	"fmt"
	"slices"
	"time"

	discoveryin "github.com/longtk26/travel-planning/backend/app/modules/discovery/ports/in"
	"github.com/longtk26/travel-planning/backend/app/modules/itinerary/domain"
	"github.com/longtk26/travel-planning/backend/app/modules/itinerary/domain/entity"
	"github.com/longtk26/travel-planning/backend/app/modules/itinerary/internal/mapper"
	itineraryout "github.com/longtk26/travel-planning/backend/app/modules/itinerary/ports/out"
	"github.com/longtk26/travel-planning/backend/pkg/vntime"
	"github.com/rs/zerolog"
)

// In-memory fakes for the repositories, the catalog port and the LLM port. SQL is checked against Postgres.

type fakeTx struct{}

func (fakeTx) Execute(ctx context.Context, fn func(ctx context.Context) error) error { return fn(ctx) }

type fakeTrips struct {
	trips    map[string]*entity.Trip
	items    map[string][]entity.Day
	versions map[string][]entity.ItineraryVersion
}

func newFakeTrips() *fakeTrips {
	return &fakeTrips{trips: map[string]*entity.Trip{}, items: map[string][]entity.Day{}, versions: map[string][]entity.ItineraryVersion{}}
}

func (f *fakeTrips) Create(_ context.Context, t *entity.Trip) error {
	c := *t
	f.trips[t.ID] = &c
	return nil
}

func (f *fakeTrips) FindByID(_ context.Context, id string) (*entity.Trip, error) {
	if t, ok := f.trips[id]; ok {
		c := *t
		return &c, nil
	}
	return nil, domain.ErrNotFound
}

func (f *fakeTrips) FindByIDs(ctx context.Context, ids []string) ([]entity.Trip, error) {
	var out []entity.Trip
	for _, id := range ids {
		if t, err := f.FindByID(ctx, id); err == nil {
			out = append(out, *t)
		}
	}
	return out, nil
}

func (f *fakeTrips) UpdateSettings(_ context.Context, t *entity.Trip) error {
	c := *t
	f.trips[t.ID] = &c
	return nil
}

func (f *fakeTrips) GetItinerary(_ context.Context, t *entity.Trip) (*entity.Itinerary, error) {
	it := &entity.Itinerary{TripID: t.ID, Version: t.ItineraryVersion, Days: make([]entity.Day, t.Days)}
	for d := range it.Days {
		it.Days[d] = entity.Day{Index: d, Items: []entity.Item{}}
	}
	for _, d := range f.items[t.ID] {
		it.Days[d.Index].Items = slices.Clone(d.Items)
	}
	return it, nil
}

func (f *fakeTrips) SaveItinerary(_ context.Context, in domain.SaveItineraryInput) (int, error) {
	t := f.trips[in.TripID]
	if t.ItineraryVersion != in.BaseVersion {
		return 0, domain.ErrVersionConflict
	}
	t.ItineraryVersion++
	t.Status = entity.TripPlanned
	if in.Source != nil {
		t.GeneratedSource = in.Source
	}
	if in.Notices != nil {
		t.Notices = in.Notices
	}
	f.items[in.TripID] = in.Days
	f.versions[in.TripID] = append(f.versions[in.TripID],
		entity.ItineraryVersion{TripID: in.TripID, Version: t.ItineraryVersion, Reason: in.Reason, Days: in.Days})
	return t.ItineraryVersion, nil
}

func (f *fakeTrips) ListVersions(_ context.Context, id string) ([]entity.ItineraryVersion, error) {
	out := slices.Clone(f.versions[id])
	slices.Reverse(out)
	return out, nil
}

func (f *fakeTrips) FindVersion(_ context.Context, id string, version int) (*entity.ItineraryVersion, error) {
	for _, v := range f.versions[id] {
		if v.Version == version {
			return &v, nil
		}
	}
	return nil, domain.ErrNotFound
}

type fakeTemplates struct{ list []entity.Template }

func (f *fakeTemplates) Upsert(_ context.Context, t *entity.Template) (bool, error) {
	for i := range f.list {
		if f.list[i].Slug == t.Slug {
			f.list[i] = *t
			return false, nil
		}
	}
	f.list = append(f.list, *t)
	return true, nil
}

func (f *fakeTemplates) ListPublished(_ context.Context, destinationID string, days int) ([]entity.Template, error) {
	var out []entity.Template
	for _, t := range f.list {
		if t.DestinationID == destinationID && t.Days == days && t.Status == entity.TemplatePublished {
			out = append(out, t)
		}
	}
	return out, nil
}

type fakeLogs struct{ logs []entity.GenerationLog }

func (f *fakeLogs) Save(_ context.Context, l *entity.GenerationLog) error {
	f.logs = append(f.logs, *l)
	return nil
}

type fakeCatalog struct {
	dest   discoveryin.PlanningDestination
	places []discoveryin.PlanningPlace
}

func (f *fakeCatalog) FindPlanningDestination(_ context.Context, slug string) (discoveryin.PlanningDestination, error) {
	if slug == f.dest.Slug || slug == f.dest.SlugEn {
		return f.dest, nil
	}
	return discoveryin.PlanningDestination{}, discoveryin.ErrDestinationNotFound
}

func (f *fakeCatalog) FindPlanningDestinationByID(_ context.Context, id string) (discoveryin.PlanningDestination, error) {
	if id == f.dest.ID {
		return f.dest, nil
	}
	return discoveryin.PlanningDestination{}, discoveryin.ErrDestinationNotFound
}

func (f *fakeCatalog) ListPlanningPlaces(context.Context, string) ([]discoveryin.PlanningPlace, error) {
	return f.places, nil
}

func (f *fakeCatalog) GetPlanningPlaces(_ context.Context, ids []string) (map[string]discoveryin.PlanningPlace, error) {
	out := map[string]discoveryin.PlanningPlace{}
	for _, p := range f.places {
		if slices.Contains(ids, p.ID) {
			out[p.ID] = p
		}
	}
	return out, nil
}

// fakeProposer returns scripted answers in order; disabled when answers is nil.
type fakeProposer struct {
	answers  []func(req itineraryout.ProposalRequest) ([]itineraryout.ProposedDay, error)
	requests []itineraryout.ProposalRequest
}

func (f *fakeProposer) Enabled() bool { return f.answers != nil }
func (f *fakeProposer) Model() string { return "fake-model" }
func (f *fakeProposer) Propose(_ context.Context, req itineraryout.ProposalRequest) (itineraryout.ProposalResult, error) {
	f.requests = append(f.requests, req)
	i := len(f.requests) - 1
	if i >= len(f.answers) {
		return itineraryout.ProposalResult{}, fmt.Errorf("no scripted answer %d", i)
	}
	days, err := f.answers[i](req)
	return itineraryout.ProposalResult{Days: days, Model: "fake-model", Response: "{}", InputTokens: 1000, OutputTokens: 500}, err
}

// Fixture: Đà Lạt-like places around a centre, all open 06:00–22:00 except where noted.

func hours(open, close int) []discoveryin.WeeklyInterval {
	var out []discoveryin.WeeklyInterval
	for d := range 7 {
		out = append(out, discoveryin.WeeklyInterval{Open: d*1440 + open, Close: d*1440 + close})
	}
	return out
}

func pp(id, category string, dx, dy float64, score float64) discoveryin.PlanningPlace {
	return discoveryin.PlanningPlace{
		ID: id, DestinationID: "dest-1", Name: "Place " + id, Category: category, Tags: []string{},
		Score: score, Eligible: true, Location: &discoveryin.GeoPoint{Lat: 11.94 + dy/111, Lng: 108.44 + dx/109},
		OpeningHours: hours(6*60, 22*60),
	}
}

const (
	pLake   = "00000000-0000-0000-0000-000000000001"
	pPagoda = "00000000-0000-0000-0000-000000000002"
	pView   = "00000000-0000-0000-0000-000000000003"
	pMarket = "00000000-0000-0000-0000-000000000004"
	pCafe   = "00000000-0000-0000-0000-000000000005"
	pFood1  = "00000000-0000-0000-0000-000000000011"
	pFood2  = "00000000-0000-0000-0000-000000000012"
	pFood3  = "00000000-0000-0000-0000-000000000013"
	pClosed = "00000000-0000-0000-0000-000000000020" // closed every day of the trip
)

func newCatalog() *fakeCatalog {
	closed := pp(pClosed, entity.CategoryAttraction, 1, 1, 4.9)
	closed.OpeningHours = []discoveryin.WeeklyInterval{}
	return &fakeCatalog{
		dest: discoveryin.PlanningDestination{ID: "dest-1", Slug: "da-lat", SlugEn: "dalat", NameVi: "Đà Lạt", NameEn: "Da Lat"},
		places: []discoveryin.PlanningPlace{
			pp(pLake, entity.CategoryNature, 0, 0, 4.6), pp(pPagoda, entity.CategoryAttraction, -2, -3, 4.7),
			pp(pView, entity.CategoryViewpoint, 2, 2, 4.5), pp(pMarket, entity.CategoryMarket, -0.3, 0.2, 4.4),
			pp(pCafe, entity.CategoryCafe, 0.4, 0.4, 4.3), pp(pFood1, entity.CategoryFood, 0.1, 0.1, 4.5),
			pp(pFood2, entity.CategoryFood, -0.2, 0.3, 4.4), pp(pFood3, entity.CategoryFood, 0.3, -0.2, 4.3),
			closed,
		},
	}
}

var testNow = time.Date(2026, 11, 28, 10, 0, 0, 0, vntime.Location)

type testEnv struct {
	uc        *ItineraryUseCases
	trips     *fakeTrips
	templates *fakeTemplates
	logs      *fakeLogs
	proposer  *fakeProposer
	groups    *fakeGroups
}

func newEnv(proposer *fakeProposer) *testEnv {
	if proposer == nil {
		proposer = &fakeProposer{}
	}
	env := &testEnv{trips: newFakeTrips(), templates: &fakeTemplates{}, logs: &fakeLogs{}, proposer: proposer}
	n := 0
	env.groups = newFakeGroups()
	env.uc = &ItineraryUseCases{
		trips: env.trips, groups: env.groups, templates: env.templates, logs: env.logs, catalog: newCatalog(), transport: newFakeTransport(), proposer: proposer,
		tx: fakeTx{}, mapper: mapper.NewItineraryMapper(),
		settings: Settings{GenerationTimeout: 20 * time.Second, RepairRounds: 2, KeepVersions: 20, InputUsdPerMT: 4, OutputUsdPerMT: 20},
		logger:   zerolog.Nop(),
		now:      func() time.Time { return testNow },
		newID: func() string {
			n++
			return fmt.Sprintf("10000000-0000-0000-0000-%012d", n)
		},
	}
	return env
}

func (f *fakeTrips) ClaimOwner(_ context.Context, tripID, userID string) (bool, error) {
	t, ok := f.trips[tripID]
	if !ok || t.OwnerID != nil {
		return false, nil
	}
	u := userID
	t.OwnerID = &u
	return true, nil
}

func (f *fakeTrips) SetOwner(_ context.Context, tripID, userID string) error {
	if t, ok := f.trips[tripID]; ok {
		u := userID
		t.OwnerID = &u
	}
	return nil
}

func (f *fakeTrips) TripIDsOwnedBy(_ context.Context, userID string) ([]string, error) {
	var out []string
	for id, t := range f.trips {
		if t.OwnerID != nil && *t.OwnerID == userID {
			out = append(out, id)
		}
	}
	return out, nil
}
