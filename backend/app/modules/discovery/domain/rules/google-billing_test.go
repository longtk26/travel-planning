package rules

import (
	"testing"
	"time"

	"github.com/longtk26/travel-planning/backend/pkg/vntime"
)

func TestGoogleBillingDayUsesPacificTime(t *testing.T) {
	// 1 Dec 05:00 in Vietnam is still 30 Nov in California: the call belongs to November's free cap.
	vnMorning := time.Date(2026, 12, 1, 5, 0, 0, 0, vntime.Location)
	if got := GoogleBillingDay(vnMorning).Format("2006-01-02"); got != "2026-11-30" {
		t.Fatalf("billing day = %s, want 2026-11-30", got)
	}

	vnEvening := time.Date(2026, 12, 1, 18, 0, 0, 0, vntime.Location)
	if got := GoogleBillingDay(vnEvening).Format("2006-01-02"); got != "2026-12-01" {
		t.Fatalf("billing day = %s, want 2026-12-01", got)
	}
}
