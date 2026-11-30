package usecases

import (
	"context"
	"errors"

	"github.com/longtk26/travel-planning/backend/app/modules/accommodation/domain/entity"
	"github.com/longtk26/travel-planning/backend/app/modules/accommodation/domain/rules"
	"github.com/longtk26/travel-planning/backend/app/modules/accommodation/dto"
	discoveryin "github.com/longtk26/travel-planning/backend/app/modules/discovery/ports/in"
	"github.com/longtk26/travel-planning/backend/pkg/exceptions"
)

// DiscoverStays finds places to stay on Google (E4-S2/S5 import): one reserved Text Search per stay type in each
// destination's area, ~6 calls per destination per refresh window. Their Google content lives in a snapshot that
// expires within 30 days; a run first deletes expired snapshots.
func (uc *AccommodationUseCases) DiscoverStays(ctx context.Context, destinationSlug string, force bool) (dto.StayDiscoveryResultDto, error) {
	result := dto.StayDiscoveryResultDto{Enabled: true, Destinations: []dto.StayDiscoveryRowDto{}}
	now := uc.now()
	deleted, err := uc.stays.DeleteExpiredSnapshots(ctx, now)
	if err != nil {
		return result, exceptions.ErrInternalServerError("Failed to delete expired stay snapshots", err)
	}
	result.ExpiredDeleted = deleted

	targets, err := uc.search.ListPlanningDestinations(ctx)
	if err != nil {
		return result, exceptions.ErrInternalServerError("Failed to list destinations", err)
	}
	if destinationSlug != "" {
		var match []discoveryin.PlanningDestination
		for _, d := range targets {
			if d.Slug == destinationSlug || d.SlugEn == destinationSlug {
				match = append(match, d)
			}
		}
		if len(match) == 0 {
			return result, exceptions.ErrNotFound("Destination not found", nil)
		}
		targets = match
	}

	for _, d := range targets {
		row := dto.StayDiscoveryRowDto{Destination: d.Slug}
		if !force {
			last, err := uc.stays.LastDiscovery(ctx, d.ID)
			if err != nil {
				return result, exceptions.ErrInternalServerError("Failed to read discovery state", err)
			}
			if last != nil && now.Sub(*last) < uc.settings.DiscoveryRefreshAfter {
				row.Status = "skipped_fresh"
				result.Destinations = append(result.Destinations, row)
				continue
			}
		}
		stop := uc.discoverDestination(ctx, d, &row)
		result.Destinations = append(result.Destinations, row)
		if stop == "disabled" {
			result.Enabled = false
			return result, nil
		}
		if stop == "quota" {
			result.StoppedByQuota = true
			uc.logger.Error().Str("destination", d.Slug).Msg("ALERT: Google quota reached during stay discovery")
			return result, nil
		}
	}
	return result, nil
}

func (uc *AccommodationUseCases) discoverDestination(ctx context.Context, d discoveryin.PlanningDestination, row *dto.StayDiscoveryRowDto) string {
	type found struct {
		b discoveryin.Business
		t entity.StayType
	}
	var keep []found
	seen := map[string]bool{}
	for _, q := range rules.StayQueries {
		results, err := uc.search.SearchBusinesses(discoveryin.WithGooglePurpose(ctx, discoveryin.PurposeStays), d.ID, q.Query+" "+d.NameVi, uc.settings.ResultsPerQuery)
		switch {
		case errors.Is(err, discoveryin.ErrGoogleDisabled):
			row.Status = "disabled"
			return "disabled"
		case errors.Is(err, discoveryin.ErrGoogleQuota):
			row.Status = "quota_reached"
			return "quota"
		case err != nil:
			row.Status, row.Error = "failed", err.Error()
			uc.logger.Warn().Err(err).Str("destination", d.Slug).Msg("stay search failed")
			return ""
		}
		row.Calls++
		for _, b := range results {
			if b.GooglePlaceID == "" || seen[b.GooglePlaceID] {
				continue
			}
			seen[b.GooglePlaceID] = true
			row.Found++
			t, ok := rules.ClassifyStay(q.Type, b.Name, b.PrimaryType, b.Types, b.ClosedPermanent)
			if !ok || b.Location == nil {
				row.Rejected++
				continue
			}
			keep = append(keep, found{b: b, t: t})
		}
	}

	now := uc.now()
	err := uc.tx.Execute(ctx, func(txCtx context.Context) error {
		for _, f := range keep {
			b := f.b
			created, err := uc.stays.UpsertDiscovered(txCtx, d.ID, b.GooglePlaceID, f.t, entity.StaySnapshot{
				Name: b.Name, Address: b.FormattedAddress, Phone: b.Phone, Website: b.Website, MapsURI: b.MapsURI,
				Location: &entity.GeoPoint{Lat: b.Location.Lat, Lng: b.Location.Lng}, Rating: b.Rating,
				UserRatingCount: b.UserRatingCount, PriceLevel: b.PriceLevel, PrimaryType: b.PrimaryType,
				FetchedAt: now, ExpiresAt: now.Add(uc.settings.SnapshotTTL),
			})
			if err != nil {
				return err
			}
			if created {
				row.Created++
			}
		}
		return uc.stays.MarkDiscovered(txCtx, d.ID, now)
	})
	if err != nil {
		row.Status, row.Error = "failed", err.Error()
		return ""
	}
	row.Status = "discovered"
	return ""
}
