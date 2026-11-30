package usecases

import (
	"context"
	"errors"

	discoveryin "github.com/longtk26/travel-planning/backend/app/modules/discovery/ports/in"
	"github.com/longtk26/travel-planning/backend/app/modules/transport/domain/entity"
	"github.com/longtk26/travel-planning/backend/app/modules/transport/domain/rules"
	"github.com/longtk26/travel-planning/backend/app/modules/transport/dto"
	"github.com/longtk26/travel-planning/backend/pkg/exceptions"
)

// DiscoverProviders finds motorbike rental, car-with-driver and self-drive car providers on Google (E3-S3): one
// reserved Text Search per type in each destination's area, ~3 calls per destination per refresh window.
// Only businesses with a phone number are kept (the directory is for contacting them). Their Google name, phone
// and rating live in a snapshot that expires within 30 days; a run first deletes expired snapshots.
func (uc *TransportUseCases) DiscoverProviders(ctx context.Context, destinationSlug string, force bool) (dto.ProviderDiscoveryResultDto, error) {
	result := dto.ProviderDiscoveryResultDto{Enabled: true, Destinations: []dto.ProviderDiscoveryRowDto{}}
	now := uc.now()
	deleted, err := uc.providers.DeleteExpiredSnapshots(ctx, now)
	if err != nil {
		return result, exceptions.ErrInternalServerError("Failed to delete expired provider snapshots", err)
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
		row := dto.ProviderDiscoveryRowDto{Destination: d.Slug}
		if !force {
			last, err := uc.providers.LastDiscovery(ctx, d.ID)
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
		switch stop {
		case stopDisabled:
			result.Enabled = false
			return result, nil
		case stopQuota:
			result.StoppedByQuota = true
			uc.logger.Error().Str("destination", d.Slug).Msg("ALERT: Google quota reached during rental provider discovery")
			return result, nil
		}
	}
	return result, nil
}

type stopReason int

const (
	stopNone stopReason = iota
	stopDisabled
	stopQuota
)

func (uc *TransportUseCases) discoverDestination(ctx context.Context, d discoveryin.PlanningDestination, row *dto.ProviderDiscoveryRowDto) stopReason {
	type found struct {
		business discoveryin.Business
		t        entity.ProviderType
	}
	var keep []found
	seen := map[string]bool{}
	for _, q := range rules.ProviderQueries {
		results, err := uc.search.SearchBusinesses(discoveryin.WithGooglePurpose(ctx, discoveryin.PurposeProviders), d.ID, q.Query+" "+d.NameVi, uc.settings.ResultsPerQuery)
		switch {
		case errors.Is(err, discoveryin.ErrGoogleDisabled):
			row.Status = "disabled"
			return stopDisabled
		case errors.Is(err, discoveryin.ErrGoogleQuota):
			row.Status = "quota_reached"
			return stopQuota
		case err != nil:
			row.Status, row.Error = "failed", err.Error()
			uc.logger.Warn().Err(err).Str("destination", d.Slug).Msg("rental provider search failed")
			return stopNone
		}
		row.Calls++
		for _, b := range results {
			if seen[b.GooglePlaceID] || b.GooglePlaceID == "" {
				continue
			}
			seen[b.GooglePlaceID] = true
			row.Found++
			if !rules.AcceptBusiness(b.ClosedPermanent, b.Phone, b.PrimaryType) {
				row.Rejected++
				continue
			}
			keep = append(keep, found{business: b, t: q.Type})
		}
	}

	now := uc.now()
	err := uc.tx.Execute(ctx, func(txCtx context.Context) error {
		for _, f := range keep {
			b := f.business
			created, err := uc.providers.UpsertDiscovered(txCtx, d.ID, b.GooglePlaceID, f.t, entity.ProviderSnapshot{
				Name: b.Name, Address: b.FormattedAddress, Phone: b.Phone, Website: b.Website, MapsURI: b.MapsURI,
				Rating: b.Rating, UserRatingCount: b.UserRatingCount, FetchedAt: now, ExpiresAt: now.Add(uc.settings.SnapshotTTL),
			})
			if err != nil {
				return err
			}
			if created {
				row.Created++
			}
		}
		return uc.providers.MarkDiscovered(txCtx, d.ID, now)
	})
	if err != nil {
		row.Status, row.Error = "failed", err.Error()
		return stopNone
	}
	row.Status = "discovered"
	return stopNone
}
