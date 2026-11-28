package domain

import (
	"context"
	"errors"
	"time"
)

var (
	ErrDailyBudgetReached    = errors.New("google API daily call budget reached")
	ErrMonthlyFreeCapReached = errors.New("google API monthly free usage cap reached")
)

// GoogleUsageLimits caps Google calls; 0 means no limit.
type GoogleUsageLimits struct {
	DailyCallBudget int // all SKUs, per billing day
	MonthlyCap      int // this SKU, per billing month (keep at or below Google's free cap to never pay)
}

type GoogleSKUUsage struct {
	SKU        string
	MonthCalls int
	DayCalls   int
}

// IGoogleUsageRepository counts Google API calls per billing day (Pacific Time) and SKU.
// Writes bypass the context transaction: a call made to Google counts even if the caller's write rolls back.
type IGoogleUsageRepository interface {
	// TryReserve atomically records one call for sku unless it would exceed a limit, in which case it
	// records nothing and returns an error wrapping ErrDailyBudgetReached or ErrMonthlyFreeCapReached.
	TryReserve(ctx context.Context, billingDay time.Time, sku string, limits GoogleUsageLimits) error
	// MonthUsage returns per-SKU calls for billingDay's month and for billingDay itself.
	MonthUsage(ctx context.Context, billingDay time.Time) ([]GoogleSKUUsage, error)
}
