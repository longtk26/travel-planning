// Package rules decides what needs an admin's attention.
package rules

import (
	"time"

	"github.com/longtk26/travel-planning/backend/app/modules/admin/domain/entity"
)

type Level string

const (
	Critical Level = "critical"
	Warning  Level = "warning"
)

// Alert: the UI turns the code and params into a sentence.
type Alert struct {
	Level  Level          `json:"level"`
	Code   string         `json:"code"`
	Params map[string]any `json:"params"`
}

type GoogleSKU struct {
	SKU       string
	Calls     int
	Cap       int // 0 = none
	BlockedBy string
	Refused   int
}

type GoogleBudget struct {
	Family string
	Calls  int
	Budget int
}

type Input struct {
	Now           time.Time
	GoogleEnabled bool
	SKUs          []GoogleSKU
	Budgets       []GoogleBudget
	DayResetsAt   time.Time
	MonthResetsAt time.Time
	// Last 24 hours.
	GoogleFailures int
	GoogleLimited  int // refused by Google itself
	Requests       int
	ServerErrors   int
	Queue          entity.RequestQueue
	Data           entity.DataHealth
}

const (
	nearLimit          = 0.8
	manyGoogleFailures = 5
	stuckAfter         = 30 * time.Minute
	criticalErrorRate  = 0.05
	minErrorsCritical  = 10
)

func near(used, limit int) bool { return limit > 0 && float64(used) >= nearLimit*float64(limit) }

// Alerts lists what needs attention, critical first.
func Alerts(in Input) []Alert {
	critical, warning := []Alert{}, []Alert{}
	add := func(level Level, code string, params map[string]any) {
		if params == nil {
			params = map[string]any{}
		}
		a := Alert{Level: level, Code: code, Params: params}
		if level == Critical {
			critical = append(critical, a)
		} else {
			warning = append(warning, a)
		}
	}

	if !in.GoogleEnabled {
		add(Warning, "google_disabled", nil)
	}
	dailyBlocked := map[string]bool{}
	for _, s := range in.SKUs {
		switch {
		case s.BlockedBy == "monthly":
			add(Critical, "google_monthly_limit", map[string]any{"sku": s.SKU, "used": s.Calls, "cap": s.Cap, "refused": s.Refused, "reset_at": in.MonthResetsAt})
		case s.Cap == 0:
			add(Critical, "google_no_cap", map[string]any{"sku": s.SKU})
		case near(s.Calls, s.Cap):
			add(Warning, "google_near_limit", map[string]any{"sku": s.SKU, "used": s.Calls, "cap": s.Cap})
		}
	}
	for _, b := range in.Budgets {
		switch {
		case b.Budget > 0 && b.Calls >= b.Budget && !dailyBlocked[b.Family]:
			dailyBlocked[b.Family] = true
			add(Critical, "google_daily_limit", map[string]any{"family": b.Family, "used": b.Calls, "cap": b.Budget, "reset_at": in.DayResetsAt})
		case near(b.Calls, b.Budget):
			add(Warning, "google_near_daily_limit", map[string]any{"family": b.Family, "used": b.Calls, "cap": b.Budget})
		}
	}
	if in.GoogleLimited > 0 {
		add(Critical, "google_own_limit", map[string]any{"count": in.GoogleLimited})
	}
	if in.GoogleFailures >= manyGoogleFailures {
		add(Warning, "google_failures", map[string]any{"count": in.GoogleFailures})
	}

	if in.ServerErrors > 0 {
		level := Warning
		if in.ServerErrors >= minErrorsCritical && float64(in.ServerErrors) >= criticalErrorRate*float64(in.Requests) {
			level = Critical
		}
		add(level, "server_errors", map[string]any{"count": in.ServerErrors, "requests": in.Requests})
	}

	if q := in.Queue; q.OldestQueuedAt != nil && in.Now.Sub(*q.OldestQueuedAt) > stuckAfter {
		add(Critical, "queue_stuck", map[string]any{"count": q.Queued, "minutes": int(in.Now.Sub(*q.OldestQueuedAt).Minutes())})
	}
	if in.Queue.Failed > 0 {
		add(Warning, "requests_failed", map[string]any{"count": in.Queue.Failed})
	}
	if q := in.Queue; q.MonthlyCap > 0 && q.ThisMonth >= q.MonthlyCap {
		add(Critical, "request_cap", map[string]any{"used": q.ThisMonth, "cap": q.MonthlyCap})
	} else if near(q.ThisMonth, q.MonthlyCap) {
		add(Warning, "request_cap_near", map[string]any{"used": q.ThisMonth, "cap": q.MonthlyCap})
	}

	if in.Data.ExpiredSnapshots > 0 {
		// Google's terms: 30 days at most. Reads already skip expired data, but it must be deleted.
		add(Critical, "expired_snapshots", map[string]any{"count": in.Data.ExpiredSnapshots})
	}
	if in.Data.StaleCurated > 0 {
		add(Warning, "stale_destinations", map[string]any{"count": in.Data.StaleCurated, "total": in.Data.Curated})
	}
	if in.Data.NeedsReview > 0 {
		add(Warning, "needs_review", map[string]any{"count": in.Data.NeedsReview})
	}
	return append(critical, warning...)
}
