package usecases

import (
	"context"
	"time"

	"github.com/longtk26/travel-planning/backend/app/modules/accommodation/domain"
	"github.com/longtk26/travel-planning/backend/app/modules/accommodation/domain/entity"
	"github.com/longtk26/travel-planning/backend/app/modules/accommodation/domain/rules"
	"github.com/longtk26/travel-planning/backend/app/modules/accommodation/internal/mapper"
	discoveryin "github.com/longtk26/travel-planning/backend/app/modules/discovery/ports/in"
	"github.com/rs/zerolog"
)

// In-memory fakes. Repository SQL is verified against Postgres.

var testNow = time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)

type fakeTx struct{}

func (fakeTx) Execute(ctx context.Context, fn func(ctx context.Context) error) error { return fn(ctx) }

type fakeAreas struct{ byDest map[string][]entity.Area }

func (f *fakeAreas) ListByDestination(_ context.Context, id string) ([]entity.Area, error) {
	return f.byDest[id], nil
}

func (f *fakeAreas) Replace(_ context.Context, id string, areas []entity.Area) (int, error) {
	removed := max(len(f.byDest[id])-len(areas), 0)
	f.byDest[id] = areas
	return removed, nil
}

type click struct {
	stay, channel string
	trip          *string
	affiliate     bool
}

type fakeStays struct {
	stays  map[string]*entity.Stay // id → stay
	runs   map[string]time.Time
	clicks []click
	n      int
}

func (f *fakeStays) visible(s *entity.Stay, now time.Time) bool {
	return !s.Hidden && (s.Source == entity.SourceCurated || (s.Snapshot != nil && s.Snapshot.ExpiresAt.After(now)))
}

func (f *fakeStays) ListVisible(_ context.Context, dest string, now time.Time) ([]entity.Stay, error) {
	var out []entity.Stay
	for i := 1; i <= f.n; i++ { // stable order
		if s, ok := f.stays[stayID(i)]; ok && s.DestinationID == dest && f.visible(s, now) {
			out = append(out, *s)
		}
	}
	return out, nil
}

func (f *fakeStays) FindVisible(_ context.Context, id string, now time.Time) (*entity.Stay, error) {
	if s, ok := f.stays[id]; ok && f.visible(s, now) {
		c := *s
		return &c, nil
	}
	return nil, domain.ErrNotFound
}

func (f *fakeStays) UpsertDiscovered(_ context.Context, dest, placeID string, t entity.StayType, s entity.StaySnapshot) (bool, error) {
	for _, st := range f.stays {
		if st.DestinationID == dest && st.GooglePlaceID != nil && *st.GooglePlaceID == placeID {
			snap := s
			st.Type, st.Snapshot = t, &snap
			return false, nil
		}
	}
	f.n++
	snap := s
	f.stays[stayID(f.n)] = &entity.Stay{ID: stayID(f.n), DestinationID: dest, Source: entity.SourceGoogle, Type: t, GooglePlaceID: &placeID, Snapshot: &snap}
	return true, nil
}

func (f *fakeStays) DeleteExpiredSnapshots(_ context.Context, now time.Time) (int64, error) {
	var n int64
	for _, s := range f.stays {
		if s.Snapshot != nil && !s.Snapshot.ExpiresAt.After(now) {
			s.Snapshot = nil
			n++
		}
	}
	return n, nil
}

func (f *fakeStays) LastDiscovery(_ context.Context, id string) (*time.Time, error) {
	if t, ok := f.runs[id]; ok {
		return &t, nil
	}
	return nil, nil
}

func (f *fakeStays) MarkDiscovered(_ context.Context, id string, at time.Time) error {
	f.runs[id] = at
	return nil
}

func (f *fakeStays) RecordClick(_ context.Context, stay, channel string, trip *string, affiliate bool) error {
	f.clicks = append(f.clicks, click{stay, channel, trip, affiliate})
	return nil
}

func stayID(i int) string { return "40000000-0000-0000-0000-" + pad(i) }

func pad(i int) string {
	s := "000000000000" + itoa(i)
	return s[len(s)-12:]
}

func itoa(i int) string {
	if i == 0 {
		return "0"
	}
	var b []byte
	for ; i > 0; i /= 10 {
		b = append([]byte{byte('0' + i%10)}, b...)
	}
	return string(b)
}

var dalat = discoveryin.PlanningDestination{ID: "dest-dalat", Slug: "da-lat", SlugEn: "dalat", NameVi: "Đà Lạt", NameEn: "Da Lat"}

type fakeDiscovery struct {
	results  map[string][]discoveryin.Business
	quotaAt  int
	disabled bool
	calls    int
}

func (f *fakeDiscovery) FindPlanningDestination(_ context.Context, slug string) (discoveryin.PlanningDestination, error) {
	if slug == dalat.Slug || slug == dalat.SlugEn {
		return dalat, nil
	}
	return discoveryin.PlanningDestination{}, discoveryin.ErrDestinationNotFound
}
func (f *fakeDiscovery) FindPlanningDestinationByID(_ context.Context, id string) (discoveryin.PlanningDestination, error) {
	if id == dalat.ID {
		return dalat, nil
	}
	return discoveryin.PlanningDestination{}, discoveryin.ErrDestinationNotFound
}
func (f *fakeDiscovery) ListPlanningPlaces(context.Context, string) ([]discoveryin.PlanningPlace, error) {
	return nil, nil
}
func (f *fakeDiscovery) GetPlanningPlaces(context.Context, []string) (map[string]discoveryin.PlanningPlace, error) {
	return nil, nil
}
func (f *fakeDiscovery) ListPlanningDestinations(context.Context) ([]discoveryin.PlanningDestination, error) {
	return []discoveryin.PlanningDestination{dalat}, nil
}
func (f *fakeDiscovery) SearchBusinesses(_ context.Context, _, query string, _ int) ([]discoveryin.Business, error) {
	if f.disabled {
		return nil, discoveryin.ErrGoogleDisabled
	}
	f.calls++
	if f.quotaAt > 0 && f.calls == f.quotaAt {
		return nil, discoveryin.ErrGoogleQuota
	}
	return f.results[query], nil
}

type testEnv struct {
	uc        *AccommodationUseCases
	areas     *fakeAreas
	stays     *fakeStays
	discovery *fakeDiscovery
}

func newEnv() *testEnv {
	env := &testEnv{
		areas:     &fakeAreas{byDest: map[string][]entity.Area{}},
		stays:     &fakeStays{stays: map[string]*entity.Stay{}, runs: map[string]time.Time{}},
		discovery: &fakeDiscovery{results: map[string][]discoveryin.Business{}},
	}
	env.uc = &AccommodationUseCases{
		areas: env.areas, stays: env.stays, places: env.discovery, search: env.discovery, tx: fakeTx{},
		mapper: mapper.NewAccommodationMapper(),
		settings: Settings{DiscoveryRefreshAfter: 25 * 24 * time.Hour, ResultsPerQuery: 10, SnapshotTTL: 30 * 24 * time.Hour,
			Affiliates: rules.Affiliates{AgodaCID: "777"}},
		logger: zerolog.Nop(), now: func() time.Time { return testNow },
	}
	return env
}
