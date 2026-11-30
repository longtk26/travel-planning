package rules

import (
	"slices"
	"testing"
	"time"

	"github.com/longtk26/travel-planning/backend/app/modules/admin/domain/entity"
)

var now = time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)

func healthy() Input {
	return Input{Now: now, GoogleEnabled: true, Requests: 1000,
		SKUs:    []GoogleSKU{{SKU: "places.photo", Calls: 10, Cap: 950}},
		Budgets: []GoogleBudget{{Family: "places", Calls: 10, Budget: 500}},
		Queue:   entity.RequestQueue{Ready: 5, ThisMonth: 3, MonthlyCap: 50}, Data: entity.DataHealth{Curated: 16}}
}

func codes(alerts []Alert) []string {
	out := []string{}
	for _, a := range alerts {
		out = append(out, string(a.Level)+":"+a.Code)
	}
	return out
}

func TestAlerts(t *testing.T) {
	ago := func(d time.Duration) *time.Time { at := now.Add(-d); return &at }
	cases := map[string]struct {
		change func(*Input)
		want   []string
	}{
		"healthy":                  {func(*Input) {}, []string{}},
		"no key":                   {func(i *Input) { i.GoogleEnabled = false }, []string{"warning:google_disabled"}},
		"just under 80 %":          {func(i *Input) { i.SKUs[0].Calls = 759 }, []string{}},
		"80 %":                     {func(i *Input) { i.SKUs[0].Calls = 760 }, []string{"warning:google_near_limit"}},
		"monthly cap":              {func(i *Input) { i.SKUs[0].Calls, i.SKUs[0].BlockedBy = 950, "monthly" }, []string{"critical:google_monthly_limit"}},
		"no cap means paying":      {func(i *Input) { i.SKUs[0].Cap = 0 }, []string{"critical:google_no_cap"}},
		"daily budget":             {func(i *Input) { i.Budgets[0].Calls, i.SKUs[0].BlockedBy = 500, "daily" }, []string{"critical:google_daily_limit"}},
		"daily budget at 80 %":     {func(i *Input) { i.Budgets[0].Calls = 400 }, []string{"warning:google_near_daily_limit"}},
		"unlimited daily budget":   {func(i *Input) { i.Budgets[0].Calls, i.Budgets[0].Budget = 9999, 0 }, []string{}},
		"Google's own limit":       {func(i *Input) { i.GoogleLimited = 1 }, []string{"critical:google_own_limit"}},
		"a few failures":           {func(i *Input) { i.GoogleFailures = 4 }, []string{}},
		"many failures":            {func(i *Input) { i.GoogleFailures = 5 }, []string{"warning:google_failures"}},
		"one server error":         {func(i *Input) { i.ServerErrors = 1 }, []string{"warning:server_errors"}},
		"one error, one request":   {func(i *Input) { i.ServerErrors, i.Requests = 1, 1 }, []string{"warning:server_errors"}},
		"many server errors":       {func(i *Input) { i.ServerErrors = 50 }, []string{"critical:server_errors"}},
		"queued a moment ago":      {func(i *Input) { i.Queue.OldestQueuedAt = ago(29 * time.Minute) }, []string{}},
		"stuck":                    {func(i *Input) { i.Queue.OldestQueuedAt = ago(31 * time.Minute) }, []string{"critical:queue_stuck"}},
		"request cap near":         {func(i *Input) { i.Queue.ThisMonth = 40 }, []string{"warning:request_cap_near"}},
		"request cap":              {func(i *Input) { i.Queue.ThisMonth = 50 }, []string{"critical:request_cap"}},
		"no request cap":           {func(i *Input) { i.Queue.ThisMonth, i.Queue.MonthlyCap = 500, 0 }, []string{}},
		"expired Google data":      {func(i *Input) { i.Data.ExpiredSnapshots = 1 }, []string{"critical:expired_snapshots"}},
		"critical ones come first": {func(i *Input) { i.Data.StaleCurated, i.Queue.Failed, i.Data.NeedsReview, i.GoogleLimited = 2, 1, 3, 1 }, []string{"critical:google_own_limit", "warning:requests_failed", "warning:stale_destinations", "warning:needs_review"}},
	}
	for name, c := range cases {
		in := healthy()
		c.change(&in)
		if got := codes(Alerts(in)); !slices.Equal(got, c.want) {
			t.Errorf("%s: %v, want %v", name, got, c.want)
		}
	}
}
