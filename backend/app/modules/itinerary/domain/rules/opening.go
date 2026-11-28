package rules

import (
	"slices"
	"time"

	"github.com/longtk26/travel-planning/backend/app/modules/itinerary/domain/entity"
)

const minutesPerWeek = 7 * MinutesPerDay

// mergeIntervals sorts and joins touching or overlapping intervals (Google splits some days into periods).
func mergeIntervals(in []entity.WeeklyInterval) []entity.WeeklyInterval {
	if len(in) == 0 {
		return nil
	}
	ivs := slices.Clone(in)
	slices.SortFunc(ivs, func(a, b entity.WeeklyInterval) int { return a.Open - b.Open })
	out := []entity.WeeklyInterval{ivs[0]}
	for _, iv := range ivs[1:] {
		last := &out[len(out)-1]
		if iv.Open <= last.Close {
			last.Close = max(last.Close, iv.Close)
			continue
		}
		out = append(out, iv)
	}
	return out
}

func weekBase(date time.Time) int {
	return int(date.Weekday()) * MinutesPerDay
}

// IsOpenFor reports whether the place is open for the whole block [start, end) on date.
// Unknown hours (nil) count as open.
func IsOpenFor(hours []entity.WeeklyInterval, date time.Time, start, end int) bool {
	if hours == nil {
		return true
	}
	s, e := weekBase(date)+start, weekBase(date)+end
	for _, iv := range mergeIntervals(hours) {
		if iv.Open <= s && e <= iv.Close {
			return true
		}
	}
	// A block that runs past Saturday midnight continues at Sunday 00:00 in Google's split encoding.
	if e > minutesPerWeek {
		return IsOpenFor(hours, date, start, minutesPerWeek-weekBase(date)) &&
			IsOpenFor(hours, date.AddDate(0, 0, 1), 0, end-(minutesPerWeek-weekBase(date)))
	}
	return false
}

// EarliestStart returns the earliest minute ≥ from (and ≤ from+maxWait) at which a block of duration fits
// inside an opening interval on date.
func EarliestStart(hours []entity.WeeklyInterval, date time.Time, from, duration, maxWait int) (int, bool) {
	if IsOpenFor(hours, date, from, from+duration) {
		return from, true
	}
	base := weekBase(date)
	for _, iv := range mergeIntervals(hours) {
		start := iv.Open - base
		if start > from && start <= from+maxWait && start+duration <= iv.Close-base {
			return start, true
		}
	}
	return 0, false
}

// OpenDuring reports whether the place is open at any time inside [start, end) on date (unknown = true).
func OpenDuring(hours []entity.WeeklyInterval, date time.Time, start, end int) bool {
	if hours == nil {
		return true
	}
	s, e := weekBase(date)+start, weekBase(date)+end
	for _, iv := range hours {
		if iv.Open < e && s < iv.Close {
			return true
		}
	}
	return false
}
