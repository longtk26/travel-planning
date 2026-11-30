package usecases

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/longtk26/travel-planning/backend/app/modules/discovery/domain"
	"github.com/longtk26/travel-planning/backend/app/modules/discovery/domain/entity"
	"github.com/longtk26/travel-planning/backend/app/modules/discovery/domain/rules"
	"github.com/longtk26/travel-planning/backend/app/modules/discovery/dto"
	discoveryin "github.com/longtk26/travel-planning/backend/app/modules/discovery/ports/in"
	discoveryout "github.com/longtk26/travel-planning/backend/app/modules/discovery/ports/out"
	"github.com/longtk26/travel-planning/backend/pkg/textnorm"
	"github.com/longtk26/travel-planning/backend/pkg/timezone"
)

// DiscoverPlaces fills destinations with places found on Google (E1-S3): one Text Search per category
// inside the destination's area, mapped to our categories with default tags and durations.
//   - Runs from the CLI/worker only, never on a visitor request (fast pages, bounded cost).
//   - Destinations discovered within the refresh window are skipped unless force is set.
//   - Curated (CSV) places keep their editorial fields; only their Google snapshot is refreshed.
//   - Discovered places get their Google name/address refreshed on every run (30-day cache rule).
//   - Stops cleanly when the Text Search monthly cap or daily budget is reached.
func (uc *DiscoveryUseCases) DiscoverPlaces(ctx context.Context, destinationSlug string, force bool) (dto.DiscoveryResultDto, error) {
	ctx = discoveryin.WithGooglePurpose(ctx, discoveryin.PurposeDiscovery)
	result := dto.DiscoveryResultDto{Destinations: []dto.DestinationDiscoveryDto{}}
	if !uc.google.Enabled() {
		return result, discoveryout.ErrNotConfigured
	}
	targets, err := uc.discoveryTargets(ctx, destinationSlug)
	if err != nil {
		return result, err
	}

	now := uc.now()
	for i := range targets {
		d := &targets[i]
		row := dto.DestinationDiscoveryDto{Slug: d.Slug}
		if !force && d.PlacesDiscoveredAt != nil && now.Sub(*d.PlacesDiscoveredAt) < uc.settings.DiscoveryRefreshAfter {
			row.Skipped = "fresh"
			result.Destinations = append(result.Destinations, row)
			continue
		}
		stopped, err := uc.discoverDestination(ctx, d, &row, &result)
		result.Destinations = append(result.Destinations, row)
		if err != nil {
			return result, fmt.Errorf("destination %s: %w", d.Slug, err)
		}
		if stopped {
			break
		}
	}
	uc.logger.Info().Interface("result", result).Msg("Place discovery finished")
	return result, nil
}

func (uc *DiscoveryUseCases) discoveryTargets(ctx context.Context, slug string) ([]entity.Destination, error) {
	if slug == "" {
		// Scheduled runs refresh curated destinations; requested ones are refreshed on use (PrepareDestinations).
		return uc.destinations.List(ctx, domain.DestinationFilter{
			Statuses: []entity.DestinationStatus{entity.DestinationPublished}, Origins: []entity.DestinationOrigin{entity.OriginCurated},
		})
	}
	d, err := uc.destinations.FindBySlug(ctx, slug)
	if errors.Is(err, domain.ErrNotFound) {
		return nil, fmt.Errorf("destination %q not found (run seed-destinations first)", slug)
	}
	if err != nil {
		return nil, err
	}
	return []entity.Destination{*d}, nil
}

// discoverDestination returns stopped = true when a Google quota stopped the run. A stopped destination
// is not marked as discovered, so the next run retries it.
func (uc *DiscoveryUseCases) discoverDestination(ctx context.Context, d *entity.Destination, row *dto.DestinationDiscoveryDto, result *dto.DiscoveryResultDto) (bool, error) {
	seen := map[string]bool{}
	zones := map[string]int{}
	for _, q := range rules.DiscoveryQueries {
		var found []discoveryout.PlaceDetails
		called := false
		err := uc.googleCall(ctx, discoveryout.SKUTextSearchEnterprise, func(ctx context.Context) (err error) {
			called = true
			found, err = uc.google.SearchText(ctx, q.Text(d), searchArea(d), uc.settings.DiscoveryResultsPerQuery)
			return err
		})
		if called {
			result.GoogleCalls++
		}
		if isGoogleLimit(err) {
			result.StoppedByQuota = err.Error()
			uc.logger.Error().Err(err).Str("alert", "google_places_quota").Str("destination", d.Slug).
				Msg("ALERT: Google Places usage limit reached, discovery stopped to avoid charges")
			return true, nil
		}
		if err != nil && !called {
			return false, err
		}
		if err != nil {
			uc.logger.Warn().Err(err).Str("destination", d.Slug).Str("query", q.Query).Msg("Discovery search failed")
			continue
		}
		for i := range found {
			details := &found[i]
			if details.PlaceID == "" || details.DisplayName == "" || seen[details.PlaceID] || isClosedPermanently(details) {
				continue
			}
			seen[details.PlaceID] = true
			category, skip := rules.ClassifyPlace(details.PrimaryType, details.Types, q.Category)
			if skip {
				continue
			}
			created, err := uc.saveDiscoveredPlace(ctx, d, details, category)
			if err != nil {
				uc.logger.Error().Err(err).Str("googlePlaceID", details.PlaceID).Msg("Failed to save discovered place")
				continue
			}
			if timezone.Valid(details.TimeZone) {
				zones[details.TimeZone]++
			}
			row.Found++
			if created {
				row.Created++
			} else {
				row.Updated++
			}
		}
	}

	if err := uc.saveGoogleTimeZone(ctx, d, zones); err != nil {
		return false, err
	}
	if err := uc.destinations.MarkPlacesDiscovered(ctx, d.ID, uc.now()); err != nil {
		return false, err
	}
	uc.logger.Info().Str("destination", d.Slug).Int("found", row.Found).Int("created", row.Created).
		Int("updated", row.Updated).Msg("Discovered places")
	return false, uc.recomputeDestination(ctx, d.ID)
}

// saveGoogleTimeZone keeps the zone most of the places are in. Vietnam has one zone: nothing to ask Google about.
func (uc *DiscoveryUseCases) saveGoogleTimeZone(ctx context.Context, d *entity.Destination, zones map[string]int) error {
	if d.InVietnam() || len(zones) == 0 {
		return nil
	}
	best := ""
	for zone, n := range zones {
		if n > zones[best] || (n == zones[best] && zone < best) {
			best = zone
		}
	}
	now := uc.now()
	return uc.destinations.SetGoogleTimeZone(ctx, d.ID, best, now, now.Add(uc.settings.SnapshotTTL))
}

func searchArea(d *entity.Destination) discoveryout.SearchArea {
	return discoveryout.SearchArea{Bounds: d.Bounds, Region: d.CountryCode}
}

func (uc *DiscoveryUseCases) saveDiscoveredPlace(ctx context.Context, d *entity.Destination, details *discoveryout.PlaceDetails, category entity.PlaceCategory) (bool, error) {
	existing, err := uc.places.FindByGooglePlaceID(ctx, details.PlaceID)
	if err != nil && !errors.Is(err, domain.ErrNotFound) {
		return false, err
	}

	var place *entity.Place // nil: curated place, leave its editorial fields alone
	placeID := ""
	switch {
	case existing == nil:
		googleID := details.PlaceID
		duration := rules.DefaultDurationMin(category)
		place = &entity.Place{
			ID:                   uuid.NewString(),
			DestinationID:        d.ID,
			Source:               entity.SourceGoogle,
			GooglePlaceID:        &googleID,
			Category:             category,
			Tags:                 rules.DefaultTags(category, details.Types),
			SuggestedDurationMin: &duration,
		}
		placeID = place.ID
	case existing.Source == entity.SourceGoogle:
		place = existing
		placeID = existing.ID
	default:
		placeID = existing.ID
	}

	if place != nil {
		place.Name = details.DisplayName
		place.SearchKey = textnorm.SearchKey(place.Name)
		if details.FormattedAddress != "" {
			address := details.FormattedAddress
			place.Address = &address
		}
	}

	snapshot := uc.snapshotFromDetails(details)
	err = uc.tx.Execute(ctx, func(txCtx context.Context) error {
		if place != nil {
			if err := uc.places.Save(txCtx, place); err != nil {
				return err
			}
		}
		return uc.places.SaveSnapshot(txCtx, placeID, snapshot, rules.WeeklyIntervals(snapshot.OpeningHours))
	})
	return existing == nil, err
}
