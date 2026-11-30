package usecases

import (
	"context"
	"errors"
	"fmt"

	"github.com/longtk26/travel-planning/backend/app/modules/discovery/domain/entity"
	"github.com/longtk26/travel-planning/backend/app/modules/discovery/domain/rules"
	"github.com/longtk26/travel-planning/backend/app/modules/discovery/dto"
	discoveryin "github.com/longtk26/travel-planning/backend/app/modules/discovery/ports/in"
	discoveryout "github.com/longtk26/travel-planning/backend/app/modules/discovery/ports/out"
)

// SyncGoogleSnapshots refreshes Google data before it expires and enforces the 30-day cache limit (E1-S4).
//   - Refreshes snapshots that are missing or expire within RefreshBefore (oldest first, batch-limited).
//   - Stops and raises an ALERT log when the daily budget or the monthly Place Details cap is reached.
//   - Auto-hides CLOSED_PERMANENTLY places and flags them for review.
//   - Deletes every snapshot past expires_at that was not refreshed; the place falls back to curated data.
//   - Recomputes scores for affected destinations.
//
// Safe to re-run: every write is an upsert or delete.
func (uc *DiscoveryUseCases) SyncGoogleSnapshots(ctx context.Context) (dto.SyncResultDto, error) {
	ctx = discoveryin.WithGooglePurpose(ctx, discoveryin.PurposeSync)
	var result dto.SyncResultDto
	now := uc.now()
	affected := map[string]struct{}{}

	if uc.google.Enabled() {
		if err := uc.refreshDueSnapshots(ctx, &result, affected); err != nil {
			return result, err
		}
	} else {
		uc.logger.Warn().Msg("GOOGLE_PLACES_API_KEY is not set: skipping refresh, only purging expired snapshots")
	}

	purged, err := uc.places.DeleteExpiredSnapshots(ctx, now)
	if err != nil {
		return result, fmt.Errorf("purge expired snapshots: %w", err)
	}
	result.Purged = int(purged)

	if purged > 0 {
		err = uc.recomputeAll(ctx)
	} else {
		for destinationID := range affected {
			if err = uc.recomputeDestination(ctx, destinationID); err != nil {
				break
			}
		}
	}
	if err != nil {
		return result, fmt.Errorf("recompute scores: %w", err)
	}

	uc.logger.Info().Interface("result", result).Msg("Google Places sync finished")
	return result, nil
}

func (uc *DiscoveryUseCases) refreshDueSnapshots(ctx context.Context, result *dto.SyncResultDto, affected map[string]struct{}) error {
	due, err := uc.places.ListDueForSync(ctx, uc.now().Add(uc.settings.RefreshBefore), uc.settings.SyncBatchSize)
	if err != nil {
		return fmt.Errorf("list places due for sync: %w", err)
	}

	for i := range due {
		if ctx.Err() != nil {
			return nil
		}
		p := &due[i]

		var details *discoveryout.PlaceDetails
		called := false
		err := uc.googleCall(ctx, discoveryout.SKUPlaceDetailsEnterprise, func(ctx context.Context) (err error) {
			called = true
			details, err = uc.google.GetPlaceDetails(ctx, *p.GooglePlaceID)
			return err
		})
		if called {
			result.Checked++
			result.GoogleCalls++
		}
		if isGoogleLimit(err) {
			result.StoppedByQuota = err.Error()
			uc.logger.Error().Err(err).Str("alert", "google_places_quota").Int("remaining_due", len(due)-i).
				Msg("ALERT: Google Places usage limit reached, sync stopped to avoid charges")
			return nil
		}
		if err != nil && !called {
			return err
		}

		switch {
		case errors.Is(err, discoveryout.ErrPlaceNotFound):
			result.NotFound++
			affected[p.DestinationID] = struct{}{}
			err = uc.tx.Execute(ctx, func(txCtx context.Context) error {
				if err := uc.places.DeleteSnapshot(txCtx, p.ID); err != nil {
					return err
				}
				return uc.places.FlagForReview(txCtx, p.ID, "Google place not found")
			})
			if err != nil {
				uc.logger.Error().Err(err).Str("placeID", p.ID).Msg("Failed to flag missing Google place")
			}
			continue
		case err != nil:
			result.Failed++
			uc.logger.Warn().Err(err).Str("placeID", p.ID).Msg("Failed to refresh Google snapshot")
			continue
		}

		if err := uc.saveRefreshedSnapshot(ctx, p, details); err != nil {
			result.Failed++
			uc.logger.Error().Err(err).Str("placeID", p.ID).Msg("Failed to save Google snapshot")
			continue
		}
		result.Refreshed++
		if isClosedPermanently(details) {
			result.Hidden++
		}
		affected[p.DestinationID] = struct{}{}
	}
	return nil
}

func (uc *DiscoveryUseCases) saveRefreshedSnapshot(ctx context.Context, p *entity.Place, details *discoveryout.PlaceDetails) error {
	snapshot := uc.snapshotFromDetails(details)
	return uc.tx.Execute(ctx, func(txCtx context.Context) error {
		if err := uc.places.SaveSnapshot(txCtx, p.ID, snapshot, rules.WeeklyIntervals(snapshot.OpeningHours)); err != nil {
			return err
		}
		if isClosedPermanently(details) {
			return uc.places.MarkHiddenForReview(txCtx, p.ID, "Google reports CLOSED_PERMANENTLY")
		}
		return nil
	})
}
