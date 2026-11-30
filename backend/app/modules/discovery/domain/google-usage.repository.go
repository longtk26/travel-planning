package domain

import (
	"context"
	"errors"
	"time"

	"github.com/longtk26/travel-planning/backend/app/modules/discovery/domain/entity"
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
	// Refused: calls the app did not make because a limit was reached.
	MonthRefused int
	DayRefused   int
}

// GoogleDayUsage is one SKU on one billing day.
type GoogleDayUsage struct {
	Day     string // YYYY-MM-DD, Google billing timezone
	SKU     string
	Calls   int
	Refused int
}

// GoogleCallGroup summarises the logged calls of one purpose and SKU.
type GoogleCallGroup struct {
	Purpose string
	SKU     string
	Calls   int // attempts, retries included
	Failed  int // operations that ended in an error
	AvgMs   int
}

type GoogleFailure struct {
	SKU       string
	Purpose   string
	Outcome   string
	ErrorCode string
	Count     int
	LastAt    time.Time
}

// IGoogleUsageRepository counts Google API calls per billing day (Pacific Time) and SKU.
// Writes bypass the context transaction: a call made to Google counts even if the caller's write rolls back.
type IGoogleUsageRepository interface {
	// TryReserve atomically records one call for sku unless it would exceed a limit, in which case it
	// records nothing and returns an error wrapping ErrDailyBudgetReached or ErrMonthlyFreeCapReached.
	TryReserve(ctx context.Context, billingDay time.Time, sku string, limits GoogleUsageLimits) error
	// MonthUsage returns per-SKU calls for billingDay's month and for billingDay itself.
	MonthUsage(ctx context.Context, billingDay time.Time) ([]GoogleSKUUsage, error)
	// CountRefusal counts a call that was not made because a limit was reached.
	CountRefusal(ctx context.Context, billingDay time.Time, sku string) error
	// LogCall records a call that was made (kept 90 days).
	LogCall(ctx context.Context, call *entity.GoogleCall) error
	PurgeCalls(ctx context.Context, before time.Time) error
	// History returns the usage per billing day and SKU, from and to included.
	History(ctx context.Context, from, to time.Time) ([]GoogleDayUsage, error)
	CallGroups(ctx context.Context, since time.Time) ([]GoogleCallGroup, error)
	// Failures groups the failed calls by SKU, purpose and code, latest first.
	Failures(ctx context.Context, since time.Time, limit int) ([]GoogleFailure, error)
}
