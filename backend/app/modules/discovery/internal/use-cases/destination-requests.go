package usecases

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"time"

	"github.com/longtk26/travel-planning/backend/app/modules/discovery/domain"
	"github.com/longtk26/travel-planning/backend/app/modules/discovery/domain/entity"
	"github.com/longtk26/travel-planning/backend/app/modules/discovery/domain/rules"
	"github.com/longtk26/travel-planning/backend/app/modules/discovery/dto"
	discoveryin "github.com/longtk26/travel-planning/backend/app/modules/discovery/ports/in"
	discoveryout "github.com/longtk26/travel-planning/backend/app/modules/discovery/ports/out"
	"github.com/longtk26/travel-planning/backend/pkg/exceptions"
	"github.com/longtk26/travel-planning/backend/pkg/textnorm"
	"github.com/longtk26/travel-planning/backend/pkg/timezone"
)

// Destinations on request. A traveller types where they want to go; known destinations match by name, anything else
// is looked up on Google Geocoding (one reserved call, cached ≤ 30 days). A place that is not in the notebook can be
// requested: it becomes a destination with places only, prepared in the background by PrepareDestinations (never
// inside a request), within a monthly cap because each preparation costs 7 Text Search calls.

const (
	lookupMaxResults    = 5
	viewedTouchInterval = 12 * time.Hour
	recentlyViewed      = 7 * 24 * time.Hour
	requestedSortOrder  = 1000
)

var (
	errRequestCapReached = exceptions.NewException(http.StatusTooManyRequests, "REQUEST_CAP",
		"New destinations for this month are used up. Try again next month.", nil)
	errUserRequestLimit = exceptions.NewException(http.StatusTooManyRequests, "REQUEST_LIMIT",
		"You have asked for several new destinations today. Try again tomorrow.", nil)
)

func publishedStatuses() []entity.DestinationStatus {
	return []entity.DestinationStatus{entity.DestinationPublished}
}

// LookupDestination answers the homepage search: matching destinations, or a place on the map not in the notebook.
func (uc *DiscoveryUseCases) LookupDestination(ctx context.Context, q, lang string) (dto.DestinationLookupDto, error) {
	l := entity.ParseLang(lang)
	key, err := rules.LookupKey(q)
	if err != nil {
		return dto.DestinationLookupDto{}, exceptions.ErrBadRequest(err.Error(), nil)
	}
	out := dto.DestinationLookupDto{Destinations: []dto.DestinationCardDto{}, MapSearch: uc.geocoder.Enabled()}

	known, err := uc.destinationsNamed(ctx, key)
	if err != nil {
		return out, exceptions.ErrInternalServerError("Failed to search destinations", err)
	}
	if len(known) > 0 {
		for i := range known[:min(len(known), lookupMaxResults)] {
			out.Destinations = append(out.Destinations, uc.mapper.DestinationToCard(&known[i], l))
		}
		return out, nil
	}
	if !uc.geocoder.Enabled() {
		return out, nil
	}

	area, err := uc.geocode(ctx, key, q)
	switch {
	case isGoogleLimit(err):
		uc.logger.Warn().Err(err).Msg("Search refused: Google Maps limit reached")
		return out, uc.googleLimitError(err)
	case err != nil:
		uc.logger.Warn().Err(err).Msg("Geocoding failed")
		out.MapSearch = false
		return out, nil
	case area == nil || !area.Found:
		return out, nil
	case rules.AreaAcceptable(area) != nil:
		out.TooBroad = true
		return out, nil
	}

	// Already in the notebook: requested before, or inside a destination we have (a landmark of Hà Nội…).
	if d, err := uc.destinationForArea(ctx, area); err != nil {
		return out, exceptions.ErrInternalServerError("Failed to match destinations", err)
	} else if d != nil {
		out.Destinations = append(out.Destinations, uc.mapper.DestinationToCard(d, l))
		return out, nil
	}
	out.Area = &dto.LookupAreaDto{
		PlaceID: area.GooglePlaceID, Name: area.Name, Province: area.Province, CountryCode: area.CountryCode,
		Center: dto.GeoPointDto{Lat: area.Center.Lat, Lng: area.Center.Lng}, RadiusKm: rules.AreaRadiusKm(area.Viewport), Bounds: area.Viewport,
	}
	return out, nil
}

// destinationsNamed lists the published destinations a search names, without Google.
func (uc *DiscoveryUseCases) destinationsNamed(ctx context.Context, key string) ([]entity.Destination, error) {
	if !rules.MatchesNames(key) {
		return nil, nil
	}
	found, err := uc.destinations.List(ctx, domain.DestinationFilter{SearchKey: key, Statuses: publishedStatuses()})
	if err != nil {
		return nil, err
	}
	return slices.DeleteFunc(found, func(d entity.Destination) bool { return !rules.NameMatches(&d, key) }), nil
}

// geocode returns the cached result for the query, or calls Google once (reserved) and caches it ≤ 30 days.
func (uc *DiscoveryUseCases) geocode(ctx context.Context, key, query string) (*entity.GeocodedArea, error) {
	now := uc.now()
	cached, err := uc.destinations.FindGeocode(ctx, key, now)
	if err == nil {
		return cached, nil
	}
	if !errors.Is(err, domain.ErrNotFound) {
		return nil, err
	}
	var res *discoveryout.GeocodeResult
	err = uc.googleCall(discoveryin.WithGooglePurpose(ctx, discoveryin.PurposeLookup), discoveryout.SKUGeocoding, func(ctx context.Context) (err error) {
		res, err = uc.geocoder.Geocode(ctx, query)
		return err
	})
	if err != nil {
		return nil, err
	}
	area := &entity.GeocodedArea{QueryKey: key, Found: res != nil, FetchedAt: now, ExpiresAt: now.Add(rules.GeoTTL)}
	if res != nil {
		area.GooglePlaceID, area.Name, area.Province, area.Types = res.PlaceID, res.Name, res.Province, res.Types
		area.CountryCode = res.CountryCode
		area.Center, area.Viewport = res.Center, res.Viewport
	}
	if err := uc.destinations.SaveGeocode(ctx, area); err != nil {
		uc.logger.Warn().Err(err).Msg("Failed to cache a geocoding result")
	}
	return area, nil
}

// destinationForArea finds the destination already covering a geocoded area, if any.
func (uc *DiscoveryUseCases) destinationForArea(ctx context.Context, area *entity.GeocodedArea) (*entity.Destination, error) {
	req, err := uc.destinations.FindRequestByPlace(ctx, area.GooglePlaceID)
	if err == nil {
		return uc.destinations.FindByID(ctx, req.DestinationID)
	}
	if !errors.Is(err, domain.ErrNotFound) {
		return nil, err
	}
	all, err := uc.destinations.List(ctx, domain.DestinationFilter{Statuses: publishedStatuses()})
	if err != nil {
		return nil, err
	}
	return rules.ContainingDestination(all, area.Center, area.CountryCode), nil
}

// RequestDestination turns a place found by LookupDestination into a destination and queues its preparation.
// Signed-in travellers only; asking again for a failed one queues it again.
func (uc *DiscoveryUseCases) RequestDestination(ctx context.Context, userID string, in dto.RequestDestinationDto) (dto.RequestDestinationResultDto, error) {
	now := uc.now()
	// Asked for before (e.g. retrying after a failure): no need for a fresh lookup.
	if existing, err := uc.destinations.FindRequestByPlace(ctx, in.PlaceID); err == nil {
		d, err := uc.destinations.FindByID(ctx, existing.DestinationID)
		if err != nil {
			return dto.RequestDestinationResultDto{}, exceptions.ErrInternalServerError("Failed to load the destination", err)
		}
		return uc.requestResult(ctx, userID, d, true)
	} else if !errors.Is(err, domain.ErrNotFound) {
		return dto.RequestDestinationResultDto{}, exceptions.ErrInternalServerError("Failed to load the request", err)
	}
	area, err := uc.destinations.FindGeocodeByPlace(ctx, in.PlaceID, now)
	if errors.Is(err, domain.ErrNotFound) {
		return dto.RequestDestinationResultDto{}, exceptions.ErrNotFound("Search for the place again", nil)
	}
	if err != nil {
		return dto.RequestDestinationResultDto{}, exceptions.ErrInternalServerError("Failed to load the place", err)
	}
	if err := rules.AreaAcceptable(area); err != nil {
		return dto.RequestDestinationResultDto{}, exceptions.ErrBadRequest(err.Error(), nil)
	}

	if d, err := uc.destinationForArea(ctx, area); err != nil {
		return dto.RequestDestinationResultDto{}, exceptions.ErrInternalServerError("Failed to match destinations", err)
	} else if d != nil {
		return uc.requestResult(ctx, userID, d, true)
	}

	if n, err := uc.destinations.CountRequestsSince(ctx, monthStart(now)); err != nil {
		return dto.RequestDestinationResultDto{}, exceptions.ErrInternalServerError("Failed to count requests", err)
	} else if uc.settings.MonthlyRequestCap > 0 && n >= int64(uc.settings.MonthlyRequestCap) {
		return dto.RequestDestinationResultDto{}, errRequestCapReached
	}
	if n, err := uc.destinations.CountUserRequestsSince(ctx, userID, now.Add(-24*time.Hour)); err != nil {
		return dto.RequestDestinationResultDto{}, exceptions.ErrInternalServerError("Failed to count requests", err)
	} else if uc.settings.DailyRequestsPerUser > 0 && n >= int64(uc.settings.DailyRequestsPerUser) {
		return dto.RequestDestinationResultDto{}, errUserRequestLimit
	}

	// Preparing needs Text Search calls: refuse now rather than create a destination that cannot be filled.
	if err := uc.requireGoogleRoom(ctx, discoveryout.SKUTextSearchEnterprise, len(rules.DiscoveryQueries)); err != nil {
		return dto.RequestDestinationResultDto{}, err
	}

	d, err := uc.newRequestedDestination(ctx, area)
	if err != nil {
		return dto.RequestDestinationResultDto{}, err
	}
	req := &entity.DestinationRequest{
		GooglePlaceID: area.GooglePlaceID, PrepState: entity.PrepQueued,
		GeoFetchedAt: area.FetchedAt, GeoExpiresAt: area.ExpiresAt, RequestedBy: &userID,
	}
	if err := uc.tx.Execute(ctx, func(txCtx context.Context) error { return uc.destinations.CreateRequested(txCtx, d, req) }); err != nil {
		// Two travellers asking at the same moment: the other request won the unique place id.
		if existing, findErr := uc.destinations.FindRequestByPlace(ctx, area.GooglePlaceID); findErr == nil {
			if d, findErr := uc.destinations.FindByID(ctx, existing.DestinationID); findErr == nil {
				return uc.requestResult(ctx, userID, d, false)
			}
		}
		return dto.RequestDestinationResultDto{}, exceptions.ErrInternalServerError("Failed to create the destination", err)
	}
	uc.logger.Info().Str("destination", d.Slug).Str("user", userID).Msg("Destination requested")
	uc.rememberRequested(ctx, userID, d)
	return dto.RequestDestinationResultDto{Slug: d.Slug, SlugEn: d.SlugEn, PrepState: string(entity.PrepQueued)}, nil
}

func (uc *DiscoveryUseCases) newRequestedDestination(ctx context.Context, area *entity.GeocodedArea) (*entity.Destination, error) {
	radius := rules.AreaRadiusKm(area.Viewport)
	slug := rules.UniqueSlug(textnorm.Slug(area.Name), func(s string) bool {
		_, err := uc.destinations.FindBySlug(ctx, s)
		return err == nil
	})
	d := &entity.Destination{
		Slug: slug, SlugEn: slug, Name: entity.LocalizedText{Vi: area.Name, En: area.Name}, Province: area.Province,
		Center: area.Center, RadiusKm: radius, Bounds: rules.BoundsAround(area.Center, radius),
		BestMonths: []int{}, TypicalWeather: []entity.MonthlyWeather{}, TopAreas: []entity.DestinationArea{},
		Status: entity.DestinationPublished, Origin: entity.OriginRequested, SortOrder: requestedSortOrder,
		CountryCode: area.CountryCode, TimeZone: timezone.Nearest(area.CountryCode, area.Center.Lat, area.Center.Lng),
	}
	d.SearchKey = rules.DestinationSearchKey(d)
	if err := rules.ValidateDestination(d); err != nil {
		return nil, exceptions.ErrBadRequest(err.Error(), err)
	}
	return d, nil
}

// requestResult reports an existing destination; a failed requested one is queued again when asked for.
func (uc *DiscoveryUseCases) requestResult(ctx context.Context, userID string, d *entity.Destination, requeue bool) (dto.RequestDestinationResultDto, error) {
	out := dto.RequestDestinationResultDto{Slug: d.Slug, SlugEn: d.SlugEn, PrepState: string(entity.PrepReady)}
	if !d.IsRequested() {
		return out, nil
	}
	req, err := uc.destinations.FindRequest(ctx, d.ID)
	if err != nil {
		return out, exceptions.ErrInternalServerError("Failed to load the request", err)
	}
	if requeue && req.PrepState == entity.PrepFailed {
		if err := uc.requireGoogleRoom(ctx, discoveryout.SKUTextSearchEnterprise, len(rules.DiscoveryQueries)); err != nil {
			return out, err
		}
		req.PrepState, req.PrepError = entity.PrepQueued, ""
		if err := uc.destinations.UpdateRequest(ctx, req); err != nil {
			return out, exceptions.ErrInternalServerError("Failed to queue the destination", err)
		}
	}
	uc.rememberRequested(ctx, userID, d)
	out.PrepState = string(req.PrepState)
	return out, nil
}

// PrepareDestinations is one pass of the background preparer: refresh Google coordinates that are about to expire,
// then prepare (or refresh) at most one destination. Returns whether a destination was worked on.
func (uc *DiscoveryUseCases) PrepareDestinations(ctx context.Context) (bool, error) {
	now := uc.now()
	uc.refreshGeometry(ctx, now)
	if err := uc.destinations.PurgeGeocodes(ctx, now); err != nil {
		uc.logger.Warn().Err(err).Msg("Failed to purge expired geocoding results")
	}
	if err := uc.destinations.PurgeGoogleTimeZones(ctx, now); err != nil {
		uc.logger.Warn().Err(err).Msg("Failed to purge expired time zones")
	}
	if !uc.google.Enabled() {
		return false, nil
	}

	req, err := uc.destinations.ClaimRequest(ctx, now, now.Add(-uc.settings.DiscoveryRefreshAfter), now.Add(-recentlyViewed))
	if err != nil || req == nil {
		return false, err
	}
	d, err := uc.destinations.FindByID(ctx, req.DestinationID)
	if err != nil {
		return false, err
	}
	refresh := req.PrepState == entity.PrepReady // a ready destination being re-discovered stays usable meanwhile
	row, result := dto.DestinationDiscoveryDto{Slug: d.Slug}, dto.DiscoveryResultDto{}
	stopped, err := uc.discoverDestination(discoveryin.WithGooglePurpose(ctx, discoveryin.PurposeRequested), d, &row, &result)
	switch {
	case refresh:
		// Keep it ready whatever happens; the next pass retries a quota stop.
	case err != nil:
		req.PrepState, req.PrepError = entity.PrepFailed, "error"
	case stopped:
		req.PrepState, req.PrepError = entity.PrepFailed, "quota"
	case row.Found == 0:
		req.PrepState, req.PrepError = entity.PrepFailed, "no_places"
	default:
		req.PrepState, req.PrepError = entity.PrepReady, ""
	}
	if uerr := uc.destinations.UpdateRequest(ctx, req); uerr != nil {
		return true, uerr
	}
	uc.logger.Info().Str("destination", d.Slug).Str("state", string(req.PrepState)).Int("places", row.Found).
		Bool("refresh", refresh).Msg("Prepared requested destination")
	return true, err
}

// refreshGeometry re-geocodes requested destinations by place id before their Google coordinates expire (≤ 30 days).
func (uc *DiscoveryUseCases) refreshGeometry(ctx context.Context, now time.Time) {
	if !uc.geocoder.Enabled() {
		return
	}
	due, err := uc.destinations.GeoDue(ctx, now.Add(rules.GeoRefreshLead), 5)
	if err != nil {
		uc.logger.Warn().Err(err).Msg("Failed to list destinations to re-geocode")
		return
	}
	for i := range due {
		req := &due[i]
		var res *discoveryout.GeocodeResult
		err := uc.googleCall(discoveryin.WithGooglePurpose(ctx, discoveryin.PurposeGeometry), discoveryout.SKUGeocoding, func(ctx context.Context) (err error) {
			res, err = uc.geocoder.GeocodePlace(ctx, req.GooglePlaceID)
			return err
		})
		if isGoogleLimit(err) {
			uc.logger.Warn().Err(err).Msg("Geocoding limit reached: coordinates refresh postponed")
			return
		}
		if err != nil || res == nil {
			uc.logger.Warn().Err(err).Str("destination", req.DestinationID).Msg("Failed to refresh coordinates")
			continue
		}
		radius := rules.AreaRadiusKm(res.Viewport)
		err = uc.destinations.UpdateGeometry(ctx, req.DestinationID, res.Center, rules.BoundsAround(res.Center, radius), radius, now, now.Add(rules.GeoTTL))
		if err != nil {
			uc.logger.Warn().Err(err).Msg("Failed to save refreshed coordinates")
		}
	}
}

func monthStart(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, t.Location())
}
