package rules

import (
	"time"

	"github.com/longtk26/travel-planning/backend/app/modules/discovery/domain/entity"
	"github.com/longtk26/travel-planning/backend/pkg/vntime"
)

const (
	minutesPerDay  = 24 * 60
	MinutesPerWeek = 7 * minutesPerDay
)

// WeeklyIntervals converts Google opening periods into non-wrapping minute-of-week intervals,
// splitting periods that cross Saturday → Sunday midnight.
func WeeklyIntervals(oh *entity.OpeningHours) []entity.WeeklyInterval {
	if oh == nil {
		return nil
	}
	var out []entity.WeeklyInterval
	for _, p := range oh.Periods {
		open := dayTimeMinute(p.Open)
		if p.Close == nil {
			if open == 0 { // Google's encoding for "open 24 hours, every day"
				return []entity.WeeklyInterval{{OpenMinute: 0, CloseMinute: MinutesPerWeek}}
			}
			continue
		}
		closeAt := dayTimeMinute(*p.Close)
		if closeAt > open {
			out = append(out, entity.WeeklyInterval{OpenMinute: open, CloseMinute: closeAt})
			continue
		}
		out = append(out, entity.WeeklyInterval{OpenMinute: open, CloseMinute: MinutesPerWeek})
		if closeAt > 0 {
			out = append(out, entity.WeeklyInterval{OpenMinute: 0, CloseMinute: closeAt})
		}
	}
	return out
}

// MinuteOfWeek returns minutes since Sunday 00:00 in Vietnam time.
func MinuteOfWeek(t time.Time) int {
	local := t.In(vntime.Location)
	return int(local.Weekday())*minutesPerDay + local.Hour()*60 + local.Minute()
}

func IsOpenAt(intervals []entity.WeeklyInterval, minuteOfWeek int) bool {
	for _, iv := range intervals {
		if minuteOfWeek >= iv.OpenMinute && minuteOfWeek < iv.CloseMinute {
			return true
		}
	}
	return false
}

// IsOpenNow returns nil when opening hours are unknown.
func IsOpenNow(oh *entity.OpeningHours, now time.Time) *bool {
	if oh == nil || len(oh.Periods) == 0 {
		return nil
	}
	open := IsOpenAt(WeeklyIntervals(oh), MinuteOfWeek(now))
	return &open
}

func dayTimeMinute(dt entity.DayTime) int {
	day := ((dt.Day % 7) + 7) % 7
	hour := min(max(dt.Hour, 0), 24)
	minute := min(max(dt.Minute, 0), 59)
	return min(day*minutesPerDay+hour*60+minute, MinutesPerWeek)
}
