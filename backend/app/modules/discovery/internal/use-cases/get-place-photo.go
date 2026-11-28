package usecases

import (
	"context"
	"errors"

	discoveryout "github.com/longtk26/travel-planning/backend/app/modules/discovery/ports/out"
	"github.com/longtk26/travel-planning/backend/pkg/exceptions"
)

// GetPlacePhotoURL resolves a Google photo to a short-lived URL so the browser never sees our API key.
// Each call is a billable Place Photo request and counts against the daily budget and monthly photo cap.
func (uc *DiscoveryUseCases) GetPlacePhotoURL(ctx context.Context, placeID string, index, maxWidth int) (string, error) {
	p, _, err := uc.visiblePlace(ctx, placeID)
	if err != nil {
		return "", err
	}
	if p.Snapshot == nil || index < 0 || index >= len(p.Snapshot.Photos) || !uc.google.Enabled() {
		return "", exceptions.ErrNotFound("Photo not found", nil)
	}
	if maxWidth <= 0 {
		maxWidth = defaultPhotoWidth
	}

	if err := uc.reserveGoogleCall(ctx, discoveryout.SKUPlacePhoto); err != nil {
		if isQuotaReached(err) {
			uc.logger.Warn().Err(err).Msg("Google photo refused to stay within the free usage cap")
			return "", exceptions.ErrServiceUnavailable("Photo temporarily unavailable", err)
		}
		return "", exceptions.ErrInternalServerError("Failed to check Google API budget", err)
	}

	uri, err := uc.google.GetPhotoURI(ctx, p.Snapshot.Photos[index].Name, maxWidth)
	switch {
	case errors.Is(err, discoveryout.ErrPlaceNotFound):
		return "", exceptions.ErrNotFound("Photo not found", err)
	case err != nil:
		uc.logger.Warn().Err(err).Str("placeID", placeID).Msg("Failed to resolve Google photo")
		return "", exceptions.ErrServiceUnavailable("Photo temporarily unavailable", err)
	}
	return uri, nil
}
