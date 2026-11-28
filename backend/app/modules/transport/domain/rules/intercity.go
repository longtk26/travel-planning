// Package rules holds the pure transport logic of Epic 3: departure/arrival times, verification age, local
// transport recommendation and fares, and the rental-provider discovery filter. No I/O; everything is unit-tested.
package rules

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/longtk26/travel-planning/backend/app/modules/transport/domain/entity"
)

const (
	MinutesPerDay = 24 * 60
	// ReviewAfter: curated options not verified for this long are flagged for review (E3-S1).
	ReviewAfter = 90 * 24 * time.Hour
)

// ParseHHMM parses "HH:MM" into minutes since midnight.
func ParseHHMM(s string) (int, bool) {
	h, m, ok := strings.Cut(strings.TrimSpace(s), ":")
	if !ok || len(m) != 2 {
		return 0, false
	}
	hh, err1 := strconv.Atoi(h)
	mm, err2 := strconv.Atoi(m)
	if err1 != nil || err2 != nil || hh < 0 || hh > 23 || mm < 0 || mm > 59 {
		return 0, false
	}
	return hh*60 + mm, true
}

func FormatHHMM(minutes int) string {
	minutes = ((minutes % MinutesPerDay) + MinutesPerDay) % MinutesPerDay
	return fmt.Sprintf("%02d:%02d", minutes/60, minutes%60)
}

// Arrival returns when a departure arrives: minute of day and how many days later (1 = overnight).
func Arrival(departMin, durationMin int) (arriveMin, dayOffset int) {
	total := departMin + max(durationMin, 0)
	return total % MinutesPerDay, total / MinutesPerDay
}

// BoardingLeadMin is how early travellers must be at the departure point before the scheduled time.
func BoardingLeadMin(mode entity.IntercityMode) int {
	switch mode {
	case entity.ModeFlight:
		return 90
	case entity.ModeTrain, entity.ModeFerry:
		return 30
	case entity.ModeCombo:
		return 60
	default: // buses and limousines
		return 20
	}
}

// NeedsReview reports whether curated data was never verified or was verified more than 90 days ago.
func NeedsReview(v entity.Verification, now time.Time) bool {
	return v.VerifiedAt == nil || now.Sub(*v.VerifiedAt) > ReviewAfter
}

// TransferVehicles is how many vehicles a per-vehicle transfer needs for the party.
func TransferVehicles(mode entity.TransferMode, partySize int) int {
	seats := 4
	if mode == entity.TransferHotelPickup || mode == entity.TransferShuttleBus || mode == entity.TransferOperatorShuttle {
		seats = 7
	} else if partySize > 4 {
		seats = 7 // 7-seat taxi / GrabCar 7
	}
	return (max(partySize, 1) + seats - 1) / seats
}

// TransferCost is the group cost of one transfer.
func TransferCost(t entity.Transfer, partySize int) PriceRange {
	n := int64(max(partySize, 1))
	if t.PriceUnit == entity.PerVehicle {
		n = int64(TransferVehicles(t.Mode, partySize))
	}
	return PriceRange{Min: t.PriceMinVnd * n, Max: t.PriceMaxVnd * n}
}
