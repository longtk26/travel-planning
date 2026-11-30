package usecases

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/longtk26/travel-planning/backend/app/modules/discovery/domain"
	"github.com/longtk26/travel-planning/backend/app/modules/discovery/domain/entity"
	"github.com/longtk26/travel-planning/backend/app/modules/discovery/domain/rules"
	"github.com/longtk26/travel-planning/backend/app/modules/discovery/internal/mapper"
	discoveryout "github.com/longtk26/travel-planning/backend/app/modules/discovery/ports/out"
	"github.com/longtk26/travel-planning/backend/pkg/vntime"
	"github.com/rs/zerolog"
)

// In-memory fakes for the repository and Google ports. SQL is covered separately against Postgres.

type fakeTx struct{}

func (fakeTx) Execute(ctx context.Context, fn func(ctx context.Context) error) error { return fn(ctx) }

type fakeDestinations struct {
	byID     map[string]*entity.Destination
	requests map[string]*entity.DestinationRequest // destination id → request
	geocodes map[string]*entity.GeocodedArea       // query key → result
	opened   map[[2]string]time.Time               // user id, destination id → last opened
	openErr  error                                 // returned by MarkOpened
}

func (f *fakeDestinations) List(_ context.Context, filter domain.DestinationFilter) ([]entity.Destination, error) {
	var out []entity.Destination
	for _, d := range f.byID {
		if len(filter.Statuses) > 0 && !slices.Contains(filter.Statuses, d.Status) {
			continue
		}
		if filter.SearchKey != "" && !strings.Contains(d.SearchKey, filter.SearchKey) {
			continue
		}
		origin := d.Origin
		if origin == "" {
			origin = entity.OriginCurated
		}
		if len(filter.Origins) > 0 && !slices.Contains(filter.Origins, origin) {
			continue
		}
		if r := f.requests[d.ID]; filter.ReadyOnly && r != nil && r.PrepState != entity.PrepReady {
			continue
		}
		out = append(out, *d)
	}
	return out, nil
}

func (f *fakeDestinations) FindBySlug(_ context.Context, slug string) (*entity.Destination, error) {
	for _, d := range f.byID {
		if d.Slug == slug || d.SlugEn == slug {
			c := *d
			return &c, nil
		}
	}
	return nil, domain.ErrNotFound
}

func (f *fakeDestinations) FindByID(_ context.Context, id string) (*entity.Destination, error) {
	if d, ok := f.byID[id]; ok {
		c := *d
		return &c, nil
	}
	return nil, domain.ErrNotFound
}

func (f *fakeDestinations) MarkPlacesDiscovered(_ context.Context, id string, at time.Time) error {
	f.byID[id].PlacesDiscoveredAt = &at
	return nil
}

func (f *fakeDestinations) SetGoogleTimeZone(_ context.Context, id, zone string, _, expires time.Time) error {
	f.byID[id].GoogleTimeZone, f.byID[id].GoogleTimeZoneExpiresAt = zone, &expires
	return nil
}

func (f *fakeDestinations) PurgeGoogleTimeZones(_ context.Context, now time.Time) error {
	for _, d := range f.byID {
		if d.GoogleTimeZoneExpiresAt != nil && !d.GoogleTimeZoneExpiresAt.After(now) {
			d.GoogleTimeZone, d.GoogleTimeZoneExpiresAt = "", nil
		}
	}
	return nil
}

func (f *fakeDestinations) Upsert(ctx context.Context, d *entity.Destination) (bool, error) {
	existing, err := f.FindBySlug(ctx, d.Slug)
	if err == nil {
		d.ID = existing.ID
	} else {
		d.ID = "dest-" + d.Slug
	}
	c := *d
	f.byID[d.ID] = &c
	return err != nil, nil
}

type fakePlaces struct {
	places     map[string]*entity.Place
	snapshots  map[string]*entity.GoogleSnapshot
	intervals  map[string][]entity.WeeklyInterval
	scores     map[string]entity.PlaceScore
	lastFilter domain.PlaceListFilter
}

func newFakePlaces() *fakePlaces {
	return &fakePlaces{
		places:    map[string]*entity.Place{},
		snapshots: map[string]*entity.GoogleSnapshot{},
		intervals: map[string][]entity.WeeklyInterval{},
		scores:    map[string]entity.PlaceScore{},
	}
}

func (f *fakePlaces) withLiveSnapshot(p entity.Place, now time.Time) entity.Place {
	p.Snapshot = nil
	if s, ok := f.snapshots[p.ID]; ok && s.ExpiresAt.After(now) {
		c := *s
		p.Snapshot = &c
	}
	if s, ok := f.scores[p.ID]; ok {
		c := s
		p.Score = &c
	}
	return p
}

func (f *fakePlaces) List(_ context.Context, filter domain.PlaceListFilter) ([]entity.Place, int64, error) {
	f.lastFilter = filter
	var out []entity.Place
	for _, p := range f.places {
		if p.DestinationID != filter.DestinationID || p.Hidden {
			continue
		}
		if filter.EligibleOnly && !f.scores[p.ID].Eligible {
			continue
		}
		out = append(out, f.withLiveSnapshot(*p, filter.Now))
	}
	slices.SortFunc(out, func(a, b entity.Place) int {
		as, bs := f.scores[a.ID], f.scores[b.ID]
		if as.Eligible != bs.Eligible {
			return map[bool]int{true: -1, false: 1}[as.Eligible]
		}
		if as.Final != bs.Final {
			return map[bool]int{true: -1, false: 1}[as.Final > bs.Final]
		}
		return strings.Compare(a.ID, b.ID)
	})
	total := int64(len(out))
	if filter.Limit > 0 && len(out) > filter.Limit {
		out = out[:filter.Limit]
	}
	return out, total, nil
}

func (f *fakePlaces) FindVisibleByID(_ context.Context, id string, now time.Time) (*entity.Place, error) {
	p, ok := f.places[id]
	if !ok || p.Hidden {
		return nil, domain.ErrNotFound
	}
	c := f.withLiveSnapshot(*p, now)
	return &c, nil
}

func (f *fakePlaces) FindByGooglePlaceID(_ context.Context, gid string) (*entity.Place, error) {
	for _, p := range f.places {
		if p.GooglePlaceID != nil && *p.GooglePlaceID == gid {
			c := *p
			return &c, nil
		}
	}
	return nil, domain.ErrNotFound
}

func (f *fakePlaces) FindByDestinationAndSearchKey(_ context.Context, destinationID, key string) ([]entity.Place, error) {
	var out []entity.Place
	for _, p := range f.places {
		if p.DestinationID == destinationID && p.SearchKey == key {
			out = append(out, *p)
		}
	}
	return out, nil
}

func (f *fakePlaces) Save(_ context.Context, p *entity.Place) error {
	c := *p
	if existing, ok := f.places[p.ID]; ok { // keep flags the import must not touch
		c.Hidden, c.NeedsReview, c.ReviewReason = existing.Hidden, existing.NeedsReview, existing.ReviewReason
	}
	c.Snapshot, c.Score = nil, nil
	f.places[p.ID] = &c
	return nil
}

func (f *fakePlaces) ListForScoring(_ context.Context, destinationID string, now time.Time) ([]entity.Place, error) {
	var out []entity.Place
	for _, p := range f.places {
		if p.DestinationID == destinationID {
			out = append(out, f.withLiveSnapshot(*p, now))
		}
	}
	return out, nil
}

func (f *fakePlaces) FindByIDs(_ context.Context, ids []string, now time.Time) ([]entity.Place, error) {
	var out []entity.Place
	for _, id := range ids {
		if p, ok := f.places[id]; ok {
			out = append(out, f.withLiveSnapshot(*p, now))
		}
	}
	return out, nil
}

func (f *fakePlaces) SaveScores(_ context.Context, scores map[string]entity.PlaceScore) error {
	for id, s := range scores {
		f.scores[id] = s
	}
	return nil
}

func (f *fakePlaces) ListDueForSync(_ context.Context, refreshBefore time.Time, limit int) ([]entity.Place, error) {
	var out []entity.Place
	for _, p := range f.places {
		if p.GooglePlaceID == nil || p.Hidden || p.NeedsReview {
			continue
		}
		if s, ok := f.snapshots[p.ID]; ok && !s.ExpiresAt.Before(refreshBefore) {
			continue
		}
		out = append(out, *p)
	}
	slices.SortFunc(out, func(a, b entity.Place) int { return strings.Compare(a.ID, b.ID) })
	if len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}

func (f *fakePlaces) SaveSnapshot(_ context.Context, placeID string, s *entity.GoogleSnapshot, intervals []entity.WeeklyInterval) error {
	c := *s
	f.snapshots[placeID] = &c
	f.intervals[placeID] = intervals
	return nil
}

func (f *fakePlaces) DeleteSnapshot(_ context.Context, placeID string) error {
	delete(f.snapshots, placeID)
	delete(f.intervals, placeID)
	return nil
}

func (f *fakePlaces) DeleteExpiredSnapshots(_ context.Context, now time.Time) (int64, error) {
	var n int64
	for id, s := range f.snapshots {
		if !s.ExpiresAt.After(now) {
			delete(f.snapshots, id)
			delete(f.intervals, id)
			n++
		}
	}
	return n, nil
}

func (f *fakePlaces) MarkHiddenForReview(_ context.Context, placeID, reason string) error {
	p := f.places[placeID]
	p.Hidden, p.NeedsReview, p.ReviewReason = true, true, &reason
	return nil
}

func (f *fakePlaces) FlagForReview(_ context.Context, placeID, reason string) error {
	p := f.places[placeID]
	p.NeedsReview, p.ReviewReason = true, &reason
	return nil
}

type fakeUsage struct {
	calls   map[string]int // "YYYY-MM-DD|sku" → calls
	refused map[string]int // same key
	log     []entity.GoogleCall
}

func (f *fakeUsage) CountRefusal(_ context.Context, day time.Time, sku string) error {
	if f.refused == nil {
		f.refused = map[string]int{}
	}
	f.refused[day.Format("2006-01-02")+"|"+sku]++
	return nil
}

func (f *fakeUsage) LogCall(_ context.Context, c *entity.GoogleCall) error {
	f.log = append(f.log, *c)
	return nil
}

func (f *fakeUsage) PurgeCalls(context.Context, time.Time) error { return nil }

func (f *fakeUsage) History(context.Context, time.Time, time.Time) ([]domain.GoogleDayUsage, error) {
	return nil, nil
}

func (f *fakeUsage) CallGroups(context.Context, time.Time) ([]domain.GoogleCallGroup, error) {
	return nil, nil
}

func (f *fakeUsage) Failures(context.Context, time.Time, int) ([]domain.GoogleFailure, error) {
	return nil, nil
}

func (f *fakeUsage) TryReserve(ctx context.Context, day time.Time, sku string, limits domain.GoogleUsageLimits) error {
	usage, _ := f.MonthUsage(ctx, day)
	monthCalls, dayCalls := 0, 0
	for _, u := range usage {
		if u.SKU == sku {
			monthCalls = u.MonthCalls
		}
		if strings.SplitN(u.SKU, ".", 2)[0] == strings.SplitN(sku, ".", 2)[0] { // daily budget per SKU family
			dayCalls += u.DayCalls
		}
	}
	if limits.MonthlyCap > 0 && monthCalls >= limits.MonthlyCap {
		return fmt.Errorf("%w: %s", domain.ErrMonthlyFreeCapReached, sku)
	}
	if limits.DailyCallBudget > 0 && dayCalls >= limits.DailyCallBudget {
		return domain.ErrDailyBudgetReached
	}
	f.calls[day.Format("2006-01-02")+"|"+sku]++
	return nil
}

func (f *fakeUsage) MonthUsage(_ context.Context, day time.Time) ([]domain.GoogleSKUUsage, error) {
	bySKU := map[string]*domain.GoogleSKUUsage{}
	for key, n := range f.calls {
		date, sku, _ := strings.Cut(key, "|")
		if date[:7] != day.Format("2006-01") || date > day.Format("2006-01-02") {
			continue
		}
		u := bySKU[sku]
		if u == nil {
			u = &domain.GoogleSKUUsage{SKU: sku}
			bySKU[sku] = u
		}
		u.MonthCalls += n
		if date == day.Format("2006-01-02") {
			u.DayCalls += n
		}
	}
	var out []domain.GoogleSKUUsage
	for _, u := range bySKU {
		out = append(out, *u)
	}
	return out, nil
}

func (f *fakeUsage) count(sku discoveryout.SKU) int {
	return f.calls[rules.GoogleBillingDay(testNow).Format("2006-01-02")+"|"+string(sku)]
}

type fakeGoogle struct {
	enabled    bool
	details    map[string]*discoveryout.PlaceDetails // google place id → details
	search     map[string][]discoveryout.PlaceDetails
	businesses map[string][]discoveryout.BusinessDetails
	areas      []discoveryout.SearchArea // of the Text Searches, in order
	calls      int
	err        error
}

func (f *fakeGoogle) Enabled() bool { return f.enabled }

func (f *fakeGoogle) SearchText(_ context.Context, query string, area discoveryout.SearchArea, _ int) ([]discoveryout.PlaceDetails, error) {
	f.calls++
	f.areas = append(f.areas, area)
	return f.search[query], f.err
}

func (f *fakeGoogle) SearchBusinesses(_ context.Context, query string, _ discoveryout.SearchArea, _ int) ([]discoveryout.BusinessDetails, error) {
	f.calls++
	return f.businesses[query], nil
}

func (f *fakeGoogle) GetPlaceDetails(_ context.Context, id string) (*discoveryout.PlaceDetails, error) {
	f.calls++
	if d, ok := f.details[id]; ok {
		return d, nil
	}
	return nil, discoveryout.ErrPlaceNotFound
}

func (f *fakeGoogle) GetPhotoURI(_ context.Context, name string, _ int) (string, error) {
	f.calls++
	return "https://photos.example/" + name, f.err
}

// Destinations on request.

func (f *fakeDestinations) CreateRequested(_ context.Context, d *entity.Destination, r *entity.DestinationRequest) error {
	for _, req := range f.requests {
		if req.GooglePlaceID == r.GooglePlaceID {
			return fmt.Errorf("duplicate google place id")
		}
	}
	d.ID = "dest-" + d.Slug
	c := *d
	f.byID[d.ID] = &c
	r.DestinationID, r.CreatedAt = d.ID, testNow
	rc := *r
	f.requests[d.ID] = &rc
	return nil
}

func (f *fakeDestinations) FindRequest(_ context.Context, id string) (*entity.DestinationRequest, error) {
	if r, ok := f.requests[id]; ok {
		c := *r
		return &c, nil
	}
	return nil, domain.ErrNotFound
}

func (f *fakeDestinations) FindRequestByPlace(_ context.Context, placeID string) (*entity.DestinationRequest, error) {
	for _, r := range f.requests {
		if r.GooglePlaceID == placeID {
			c := *r
			return &c, nil
		}
	}
	return nil, domain.ErrNotFound
}

func (f *fakeDestinations) UpdateRequest(_ context.Context, r *entity.DestinationRequest) error {
	cur := f.requests[r.DestinationID]
	cur.PrepState, cur.PrepError, cur.PrepStartedAt = r.PrepState, r.PrepError, r.PrepStartedAt
	return nil
}

func (f *fakeDestinations) TouchRequestViewed(_ context.Context, id string, at time.Time) error {
	f.requests[id].LastViewedAt = &at
	return nil
}

func (f *fakeDestinations) MarkOpened(_ context.Context, userID, destinationID string, at time.Time) error {
	if f.openErr == nil {
		f.opened[[2]string{userID, destinationID}] = at
	}
	return f.openErr
}

func (f *fakeDestinations) ForgetOpened(_ context.Context, userID, destinationID string) error {
	delete(f.opened, [2]string{userID, destinationID})
	return nil
}

func (f *fakeDestinations) ListOpened(_ context.Context, userID string, limit int) ([]entity.OpenedDestination, error) {
	var ids []string
	for k := range f.opened {
		if d := f.byID[k[1]]; k[0] == userID && d.IsRequested() && d.Status == entity.DestinationPublished {
			ids = append(ids, k[1])
		}
	}
	slices.SortFunc(ids, func(a, b string) int {
		return f.opened[[2]string{userID, b}].Compare(f.opened[[2]string{userID, a}])
	})
	var out []entity.OpenedDestination
	for _, id := range ids[:min(len(ids), limit)] {
		out = append(out, entity.OpenedDestination{Destination: *f.byID[id], PrepState: f.requests[id].PrepState})
	}
	return out, nil
}

func (f *fakeDestinations) UpdateGeometry(_ context.Context, id string, center entity.GeoPoint, b entity.GeoBounds, radius float64, fetched, expires time.Time) error {
	d := f.byID[id]
	d.Center, d.Bounds, d.RadiusKm = center, b, radius
	f.requests[id].GeoFetchedAt, f.requests[id].GeoExpiresAt = fetched, expires
	return nil
}

func (f *fakeDestinations) ClaimRequest(_ context.Context, now, staleBefore, viewedAfter time.Time) (*entity.DestinationRequest, error) {
	for _, state := range []entity.PrepState{entity.PrepQueued, entity.PrepRunning, entity.PrepReady} {
		for id, r := range f.requests {
			d := f.byID[id]
			ok := false
			switch state {
			case entity.PrepQueued:
				ok = r.PrepState == entity.PrepQueued
			case entity.PrepRunning:
				ok = r.PrepState == entity.PrepRunning && r.PrepStartedAt != nil && r.PrepStartedAt.Before(now.Add(-10*time.Minute))
			case entity.PrepReady:
				ok = r.PrepState == entity.PrepReady && d.PlacesDiscoveredAt != nil && d.PlacesDiscoveredAt.Before(staleBefore) &&
					r.LastViewedAt != nil && r.LastViewedAt.After(viewedAfter) && (r.PrepStartedAt == nil || r.PrepStartedAt.Before(now.Add(-time.Hour)))
			}
			if !ok {
				continue
			}
			t := now
			r.PrepStartedAt = &t
			if r.PrepState != entity.PrepReady {
				r.PrepState = entity.PrepRunning
			}
			c := *r
			return &c, nil
		}
	}
	return nil, nil
}

func (f *fakeDestinations) GeoDue(_ context.Context, before time.Time, _ int) ([]entity.DestinationRequest, error) {
	var out []entity.DestinationRequest
	for _, r := range f.requests {
		if r.GeoExpiresAt.Before(before) {
			out = append(out, *r)
		}
	}
	return out, nil
}

func (f *fakeDestinations) CountRequestsSince(_ context.Context, since time.Time) (int64, error) {
	var n int64
	for _, r := range f.requests {
		if !r.CreatedAt.Before(since) {
			n++
		}
	}
	return n, nil
}

func (f *fakeDestinations) CountUserRequestsSince(_ context.Context, user string, since time.Time) (int64, error) {
	var n int64
	for _, r := range f.requests {
		if r.RequestedBy != nil && *r.RequestedBy == user && !r.CreatedAt.Before(since) {
			n++
		}
	}
	return n, nil
}

func (f *fakeDestinations) FindGeocode(_ context.Context, key string, now time.Time) (*entity.GeocodedArea, error) {
	if a, ok := f.geocodes[key]; ok && a.ExpiresAt.After(now) {
		c := *a
		return &c, nil
	}
	return nil, domain.ErrNotFound
}

func (f *fakeDestinations) FindGeocodeByPlace(_ context.Context, placeID string, now time.Time) (*entity.GeocodedArea, error) {
	for _, a := range f.geocodes {
		if a.Found && a.GooglePlaceID == placeID && a.ExpiresAt.After(now) {
			c := *a
			return &c, nil
		}
	}
	return nil, domain.ErrNotFound
}

func (f *fakeDestinations) SaveGeocode(_ context.Context, a *entity.GeocodedArea) error {
	c := *a
	f.geocodes[a.QueryKey] = &c
	return nil
}

func (f *fakeDestinations) PurgeGeocodes(_ context.Context, now time.Time) error {
	for k, a := range f.geocodes {
		if !a.ExpiresAt.After(now) {
			delete(f.geocodes, k)
		}
	}
	return nil
}

type fakeGeocoder struct {
	enabled bool
	byQuery map[string]*discoveryout.GeocodeResult
	byPlace map[string]*discoveryout.GeocodeResult
	calls   int
	err     error
	retries int // how often an adapter would retry: each one asks the gate
}

func (g *fakeGeocoder) Enabled() bool { return g.enabled }

func (g *fakeGeocoder) Geocode(ctx context.Context, q string) (*discoveryout.GeocodeResult, error) {
	g.calls++
	for range g.retries {
		if err := discoveryout.AllowRetry(ctx); err != nil {
			return nil, fmt.Errorf("not retried: %w", err)
		}
		g.calls++
	}
	return g.byQuery[q], g.err
}

func (g *fakeGeocoder) GeocodePlace(_ context.Context, id string) (*discoveryout.GeocodeResult, error) {
	g.calls++
	return g.byPlace[id], nil
}

// ---------- fixture ----------

var testNow = time.Date(2026, 11, 30, 9, 0, 0, 0, vntime.Location) // Monday 09:00 in Vietnam

type fixture struct {
	uc           *DiscoveryUseCases
	destinations *fakeDestinations
	places       *fakePlaces
	usage        *fakeUsage
	google       *fakeGoogle
	geocoder     *fakeGeocoder
}

func newFixture() *fixture {
	f := &fixture{
		destinations: &fakeDestinations{byID: map[string]*entity.Destination{
			"dest-da-lat": {
				ID: "dest-da-lat", Slug: "da-lat", SlugEn: "dalat", Status: entity.DestinationPublished,
				Name:      entity.LocalizedText{Vi: "Đà Lạt", En: "Da Lat"},
				SearchKey: "dalat|dalat|dalat", CountryCode: "VN", TimeZone: "Asia/Ho_Chi_Minh",
				Center: entity.GeoPoint{Lat: 11.94, Lng: 108.44}, RadiusKm: 15,
				Bounds: entity.GeoBounds{Low: entity.GeoPoint{Lat: 11.85, Lng: 108.33}, High: entity.GeoPoint{Lat: 12.08, Lng: 108.58}},
			},
			"dest-hoi-an": {ID: "dest-hoi-an", Slug: "hoi-an", SlugEn: "hoian", Status: entity.DestinationComingSoon, SearchKey: "hoian|hoian|hoian"},
			"dest-draft":  {ID: "dest-draft", Slug: "draft-city", SlugEn: "draft-city", Status: entity.DestinationDraft, SearchKey: "draftcity"},
		}, requests: map[string]*entity.DestinationRequest{}, geocodes: map[string]*entity.GeocodedArea{}, opened: map[[2]string]time.Time{}},
		places:   newFakePlaces(),
		usage:    &fakeUsage{calls: map[string]int{}},
		google:   &fakeGoogle{enabled: true, details: map[string]*discoveryout.PlaceDetails{}, search: map[string][]discoveryout.PlaceDetails{}},
		geocoder: &fakeGeocoder{enabled: true, byQuery: map[string]*discoveryout.GeocodeResult{}, byPlace: map[string]*discoveryout.GeocodeResult{}},
	}
	f.uc = &DiscoveryUseCases{
		destinations: f.destinations,
		places:       f.places,
		usage:        f.usage,
		google:       f.google,
		geocoder:     f.geocoder,
		tx:           fakeTx{},
		mapper:       mapper.NewDiscoveryMapper(),
		settings: Settings{
			Ranking:                  rules.DefaultRankingParams(),
			SnapshotTTL:              30 * 24 * time.Hour,
			RefreshBefore:            5 * 24 * time.Hour,
			SyncBatchSize:            100,
			DailyCallBudget:          100,
			DiscoveryRefreshAfter:    25 * 24 * time.Hour,
			DiscoveryResultsPerQuery: 10,
			MonthlyCaps: map[discoveryout.SKU]int{
				discoveryout.SKUTextSearchEnterprise:   950,
				discoveryout.SKUPlaceDetailsEnterprise: 950,
				discoveryout.SKUPlacePhoto:             950,
				discoveryout.SKUGeocoding:              9500,
			},
			DailyGeocodingBudget: 400,
			MonthlyRequestCap:    50,
			DailyRequestsPerUser: 5,
		},
		logger: zerolog.Nop(),
		now:    func() time.Time { return testNow },
	}
	return f
}

func (f *fixture) addPlace(id, googleID string, category entity.PlaceCategory) *entity.Place {
	p := &entity.Place{ID: id, DestinationID: "dest-da-lat", Source: entity.SourceCurated, Name: id, SearchKey: id, Category: category, Tags: []string{"tag"}}
	if googleID != "" {
		p.GooglePlaceID = &googleID
	}
	f.places.places[id] = p
	return p
}

func ptr[T any](v T) *T { return &v }
