package usecases

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/longtk26/travel-planning/backend/app/modules/discovery/domain"
	"github.com/longtk26/travel-planning/backend/app/modules/discovery/domain/entity"
	"github.com/longtk26/travel-planning/backend/app/modules/discovery/domain/rules"
	discoveryin "github.com/longtk26/travel-planning/backend/app/modules/discovery/ports/in"
	discoveryout "github.com/longtk26/travel-planning/backend/app/modules/discovery/ports/out"
	"github.com/longtk26/travel-planning/backend/pkg/exceptions"
)

// googleCall is the only way to call Google. It reserves the call first (and every retry the adapter makes), refuses
// it once the daily budget or the SKU's monthly cap is reached, and logs what was called for the admin's usage page.
// A reserved call counts even if it fails (conservative). A refusal satisfies isQuotaReached.
func (uc *DiscoveryUseCases) googleCall(ctx context.Context, sku discoveryout.SKU, call func(ctx context.Context) error) error {
	if err := uc.reserveGoogleCall(ctx, sku); err != nil {
		return err
	}
	attempts, started := 1, uc.now()
	err := call(discoveryout.WithRetryGate(ctx, func() error {
		if err := uc.reserveGoogleCall(ctx, sku); err != nil {
			return err
		}
		attempts++
		return nil
	}))

	outcome, code := googleOutcome(err)
	logErr := uc.usage.LogCall(context.WithoutCancel(ctx), &entity.GoogleCall{ // the caller may be gone by now
		CalledAt: started, SKU: string(sku), Purpose: string(discoveryin.GooglePurposeOf(ctx)), Outcome: outcome, ErrorCode: code,
		Attempts: attempts, Duration: uc.now().Sub(started), UserID: discoveryin.GoogleUserOf(ctx),
	})
	if logErr != nil {
		uc.logger.Warn().Err(logErr).Msg("Failed to log a Google call")
	}
	return err
}

func googleOutcome(err error) (entity.GoogleCallOutcome, string) {
	var ge *discoveryout.GoogleError
	switch {
	case err == nil:
		return entity.GoogleCallOK, ""
	case errors.Is(err, discoveryout.ErrPlaceNotFound):
		return entity.GoogleCallNotFound, ""
	case isQuotaReached(err):
		return entity.GoogleCallError, "RETRY_REFUSED" // failed, and our limit did not allow a retry
	case errors.As(err, &ge) && ge.Limited:
		return entity.GoogleCallLimited, ge.Code
	case errors.As(err, &ge):
		return entity.GoogleCallError, ge.Code
	default:
		return entity.GoogleCallError, "OTHER"
	}
}

func (uc *DiscoveryUseCases) googleLimits(sku discoveryout.SKU) domain.GoogleUsageLimits {
	daily := uc.settings.DailyCallBudget
	if sku == discoveryout.SKUGeocoding {
		daily = uc.settings.DailyGeocodingBudget
	}
	return domain.GoogleUsageLimits{DailyCallBudget: daily, MonthlyCap: uc.settings.MonthlyCaps[sku]}
}

// reserveGoogleCall counts the call up front and refuses once the daily budget or the SKU's monthly cap is hit.
// Only googleCall uses it.
func (uc *DiscoveryUseCases) reserveGoogleCall(ctx context.Context, sku discoveryout.SKU) error {
	day := rules.GoogleBillingDay(uc.now())
	err := uc.usage.TryReserve(ctx, day, string(sku), uc.googleLimits(sku))
	if isQuotaReached(err) {
		if countErr := uc.usage.CountRefusal(context.WithoutCancel(ctx), day, string(sku)); countErr != nil {
			uc.logger.Warn().Err(countErr).Msg("Failed to count a refused Google call")
		}
	}
	return err
}

func isQuotaReached(err error) bool {
	return errors.Is(err, domain.ErrDailyBudgetReached) || errors.Is(err, domain.ErrMonthlyFreeCapReached)
}

// isGoogleLimit: our limit, or Google's own.
func isGoogleLimit(err error) bool {
	var ge *discoveryout.GoogleError
	return isQuotaReached(err) || (errors.As(err, &ge) && ge.Limited)
}

// googleLimitError is what travellers get when a limit is reached: 429 with the reason and, when we know it, the time
// the limit resets.
func (uc *DiscoveryUseCases) googleLimitError(err error) error {
	const message = "The Google Maps limit has been reached."
	now := uc.now()
	code, resets := "GOOGLE_LIMIT", time.Time{} // Google's own limit: it does not say until when
	switch {
	case errors.Is(err, domain.ErrMonthlyFreeCapReached):
		code, resets = "GOOGLE_MONTHLY_LIMIT", rules.NextGoogleBillingMonth(now)
	case errors.Is(err, domain.ErrDailyBudgetReached):
		code, resets = "GOOGLE_DAILY_LIMIT", rules.NextGoogleBillingDay(now)
	}
	out := exceptions.NewException(http.StatusTooManyRequests, code, message, err)
	if !resets.IsZero() {
		out.Details = map[string]any{"reset_at": resets.UTC().Format(time.RFC3339)}
	}
	return out
}

// requireGoogleRoom refuses work that needs n calls when fewer are left, so nothing is started that cannot finish.
func (uc *DiscoveryUseCases) requireGoogleRoom(ctx context.Context, sku discoveryout.SKU, n int) error {
	day := rules.GoogleBillingDay(uc.now())
	usage, err := uc.usage.MonthUsage(ctx, day)
	if err != nil {
		return exceptions.ErrInternalServerError("Failed to check the Google API limits", err)
	}
	month, today := 0, 0
	for _, u := range usage {
		if u.SKU == string(sku) {
			month = u.MonthCalls
		}
		if skuFamily(u.SKU) == skuFamily(string(sku)) {
			today += u.DayCalls
		}
	}
	limits := uc.googleLimits(sku)
	var reached error
	switch {
	case limits.MonthlyCap > 0 && month+n > limits.MonthlyCap:
		reached = domain.ErrMonthlyFreeCapReached
	case limits.DailyCallBudget > 0 && today+n > limits.DailyCallBudget:
		reached = domain.ErrDailyBudgetReached
	default:
		return nil
	}
	if err := uc.usage.CountRefusal(context.WithoutCancel(ctx), day, string(sku)); err != nil {
		uc.logger.Warn().Err(err).Msg("Failed to count a refused Google call")
	}
	return uc.googleLimitError(reached)
}

// skuFamily groups the SKUs that share a daily budget ("places", "geocoding").
func skuFamily(sku string) string {
	family, _, _ := strings.Cut(sku, ".")
	return family
}
