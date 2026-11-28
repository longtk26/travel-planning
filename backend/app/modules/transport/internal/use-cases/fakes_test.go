package usecases

import (
	"context"
	"slices"
	"time"

	discoveryin "github.com/longtk26/travel-planning/backend/app/modules/discovery/ports/in"
	"github.com/longtk26/travel-planning/backend/app/modules/transport/domain"
	"github.com/longtk26/travel-planning/backend/app/modules/transport/domain/entity"
	"github.com/longtk26/travel-planning/backend/app/modules/transport/internal/mapper"
	"github.com/rs/zerolog"
)

// In-memory fakes. Repository SQL is verified against Postgres (see the epic's implementation notes).

var testNow = time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)

type fakeTx struct{}

func (fakeTx) Execute(ctx context.Context, fn func(ctx context.Context) error) error { return fn(ctx) }

type fakeCatalogRepo struct {
	catalogs map[string]domain.DestinationCatalog
}

func (f *fakeCatalogRepo) FindProfile(_ context.Context, id string) (*entity.Profile, error) {
	c, ok := f.catalogs[id]
	if !ok {
		return nil, domain.ErrNotFound
	}
	p := c.Profile
	return &p, nil
}

func (f *fakeCatalogRepo) ListRoutes(_ context.Context, id, origin string) ([]entity.IntercityRoute, error) {
	c := f.catalogs[id]
	var out []entity.IntercityRoute
	for i, r := range c.Routes {
		route := r.Route
		route.ID = r.Route.Slug
		for j, p := range c.ArrivalPoints {
			if p.Code == r.ArrivalPointCode {
				pid := c.ArrivalPoints[j].Code
				route.ArrivalPointID = &pid
			}
		}
		route.Position = i
		if origin == "" || route.Origin == origin {
			out = append(out, route)
		}
	}
	return out, nil
}

func (f *fakeCatalogRepo) ListArrivalPoints(_ context.Context, id string) ([]entity.ArrivalPoint, error) {
	var out []entity.ArrivalPoint
	for _, p := range f.catalogs[id].ArrivalPoints {
		p.ID = p.Code
		out = append(out, p)
	}
	return out, nil
}

func (f *fakeCatalogRepo) ListLocalOptions(_ context.Context, id string) ([]entity.LocalOption, error) {
	return f.catalogs[id].LocalOptions, nil
}

func (f *fakeCatalogRepo) ReplaceDestination(_ context.Context, in domain.DestinationCatalog) (domain.SeedCounts, error) {
	f.catalogs[in.DestinationID] = in
	return domain.SeedCounts{Routes: len(in.Routes), ArrivalPoints: len(in.ArrivalPoints), LocalOptions: len(in.LocalOptions)}, nil
}

type fakeProviders struct {
	curated    map[string]entity.Provider
	discovered map[string]entity.Provider // destination|place id
	runs       map[string]time.Time
}

func newFakeProviders() *fakeProviders {
	return &fakeProviders{curated: map[string]entity.Provider{}, discovered: map[string]entity.Provider{}, runs: map[string]time.Time{}}
}

func (f *fakeProviders) UpsertCurated(_ context.Context, p *entity.Provider) (bool, error) {
	_, existed := f.curated[p.Slug]
	c := *p
	c.ID = "prov-" + p.Slug
	f.curated[p.Slug] = c
	return !existed, nil
}

func (f *fakeProviders) FindCurated(_ context.Context, slugs []string) ([]entity.Provider, error) {
	var out []entity.Provider
	for _, s := range slugs {
		if p, ok := f.curated[s]; ok {
			out = append(out, p)
		}
	}
	return out, nil
}

func (f *fakeProviders) ListForDestination(_ context.Context, id string, now time.Time) ([]entity.Provider, error) {
	var out []entity.Provider
	for _, p := range f.discovered {
		if *p.DestinationID == id && p.Snapshot != nil && p.Snapshot.ExpiresAt.After(now) {
			out = append(out, p)
		}
	}
	return out, nil
}

func (f *fakeProviders) UpsertDiscovered(_ context.Context, destID, placeID string, t entity.ProviderType, s entity.ProviderSnapshot) (bool, error) {
	key := destID + "|" + placeID
	p, existed := f.discovered[key]
	if !existed {
		p = entity.Provider{ID: "g-" + placeID, DestinationID: &destID, Source: entity.SourceGoogle, Type: t, GooglePlaceID: &placeID}
	}
	snap := s
	p.Snapshot = &snap
	f.discovered[key] = p
	return !existed, nil
}

func (f *fakeProviders) DeleteExpiredSnapshots(_ context.Context, now time.Time) (int64, error) {
	var n int64
	for k, p := range f.discovered {
		if p.Snapshot != nil && !p.Snapshot.ExpiresAt.After(now) {
			p.Snapshot = nil
			f.discovered[k] = p
			n++
		}
	}
	return n, nil
}

func (f *fakeProviders) LastDiscovery(_ context.Context, id string) (*time.Time, error) {
	if t, ok := f.runs[id]; ok {
		return &t, nil
	}
	return nil, nil
}

func (f *fakeProviders) MarkDiscovered(_ context.Context, id string, at time.Time) error {
	f.runs[id] = at
	return nil
}

var dalat = discoveryin.PlanningDestination{ID: "dest-dalat", Slug: "da-lat", SlugEn: "dalat", NameVi: "Đà Lạt", NameEn: "Da Lat"}
var hue = discoveryin.PlanningDestination{ID: "dest-hue", Slug: "hue", SlugEn: "hue", NameVi: "Huế", NameEn: "Hue"}

type fakeDiscovery struct {
	dests    []discoveryin.PlanningDestination
	results  map[string][]discoveryin.Business // query → results
	quotaAt  int                               // the n-th call (1-based) fails with the quota error; 0 = never
	disabled bool
	calls    []string
}

func (f *fakeDiscovery) FindPlanningDestination(_ context.Context, slug string) (discoveryin.PlanningDestination, error) {
	for _, d := range f.dests {
		if d.Slug == slug || d.SlugEn == slug {
			return d, nil
		}
	}
	return discoveryin.PlanningDestination{}, discoveryin.ErrDestinationNotFound
}
func (f *fakeDiscovery) FindPlanningDestinationByID(context.Context, string) (discoveryin.PlanningDestination, error) {
	return discoveryin.PlanningDestination{}, discoveryin.ErrDestinationNotFound
}
func (f *fakeDiscovery) ListPlanningPlaces(context.Context, string) ([]discoveryin.PlanningPlace, error) {
	return nil, nil
}
func (f *fakeDiscovery) GetPlanningPlaces(context.Context, []string) (map[string]discoveryin.PlanningPlace, error) {
	return nil, nil
}
func (f *fakeDiscovery) ListPlanningDestinations(context.Context) ([]discoveryin.PlanningDestination, error) {
	return f.dests, nil
}
func (f *fakeDiscovery) SearchBusinesses(_ context.Context, destID, query string, _ int) ([]discoveryin.Business, error) {
	if f.disabled {
		return nil, discoveryin.ErrGoogleDisabled
	}
	f.calls = append(f.calls, destID+"|"+query)
	if f.quotaAt > 0 && len(f.calls) == f.quotaAt {
		return nil, discoveryin.ErrGoogleQuota
	}
	return f.results[query], nil
}

type testEnv struct {
	uc        *TransportUseCases
	catalog   *fakeCatalogRepo
	providers *fakeProviders
	discovery *fakeDiscovery
}

func newEnv() *testEnv {
	env := &testEnv{
		catalog:   &fakeCatalogRepo{catalogs: map[string]domain.DestinationCatalog{}},
		providers: newFakeProviders(),
		discovery: &fakeDiscovery{dests: []discoveryin.PlanningDestination{dalat, hue}, results: map[string][]discoveryin.Business{}},
	}
	env.uc = &TransportUseCases{
		catalog: env.catalog, providers: env.providers, places: env.discovery, search: env.discovery, tx: fakeTx{},
		mapper:   mapper.NewTransportMapper(),
		settings: Settings{DiscoveryRefreshAfter: 25 * 24 * time.Hour, ResultsPerQuery: 10, SnapshotTTL: 30 * 24 * time.Hour},
		logger:   zerolog.Nop(), now: func() time.Time { return testNow },
	}
	return env
}

func contains[T comparable](s []T, v T) bool { return slices.Contains(s, v) }
