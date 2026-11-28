package rules

import (
	"testing"
	"time"

	"github.com/longtk26/travel-planning/backend/app/modules/transport/domain/entity"
)

func TestArrivalOvernight(t *testing.T) {
	if a, d := Arrival(22*60, 7*60); a != 5*60 || d != 1 {
		t.Fatalf("22:00 + 7h = %s (+%d), want 05:00 (+1)", FormatHHMM(a), d)
	}
	if a, d := Arrival(8*60, 55); a != 8*60+55 || d != 0 {
		t.Fatalf("08:00 + 55m = %s (+%d)", FormatHHMM(a), d)
	}
}

func TestParseHHMM(t *testing.T) {
	for _, bad := range []string{"", "7", "24:00", "07:5", "aa:bb"} {
		if _, ok := ParseHHMM(bad); ok {
			t.Errorf("%q parsed", bad)
		}
	}
	if m, ok := ParseHHMM("07:05"); !ok || m != 425 {
		t.Fatalf("07:05 = %d", m)
	}
}

func TestNeedsReviewAfter90Days(t *testing.T) {
	now := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	recent, old := now.AddDate(0, 0, -30), now.AddDate(0, 0, -91)
	if !NeedsReview(entity.Verification{}, now) {
		t.Error("never verified must need review")
	}
	if NeedsReview(entity.Verification{VerifiedAt: &recent}, now) {
		t.Error("verified 30 days ago is fine")
	}
	if !NeedsReview(entity.Verification{VerifiedAt: &old}, now) {
		t.Error("verified 91 days ago must need review")
	}
}

func TestTransferCost(t *testing.T) {
	shuttle := entity.Transfer{Mode: entity.TransferShuttleBus, PriceMinVnd: 50_000, PriceMaxVnd: 60_000, PriceUnit: entity.PerPerson}
	if c := TransferCost(shuttle, 3); c.Min != 150_000 || c.Max != 180_000 {
		t.Fatalf("shuttle for 3 = %+v", c)
	}
	taxi := entity.Transfer{Mode: entity.TransferTaxi, PriceMinVnd: 250_000, PriceMaxVnd: 300_000, PriceUnit: entity.PerVehicle}
	if c := TransferCost(taxi, 4); c.Min != 250_000 {
		t.Fatalf("one taxi for 4, got %+v", c)
	}
	if c := TransferCost(taxi, 9); c.Min != 500_000 {
		t.Fatalf("two 7-seat taxis for 9, got %+v", c)
	}
}
