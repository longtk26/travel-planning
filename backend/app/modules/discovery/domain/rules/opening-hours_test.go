package rules

import (
	"reflect"
	"testing"
	"time"

	"github.com/longtk26/travel-planning/backend/app/modules/discovery/domain/entity"
	"github.com/longtk26/travel-planning/backend/pkg/vntime"
)

func period(openDay, openHour, closeDay, closeHour int) entity.OpeningPeriod {
	return entity.OpeningPeriod{
		Open:  entity.DayTime{Day: openDay, Hour: openHour},
		Close: &entity.DayTime{Day: closeDay, Hour: closeHour},
	}
}

func TestWeeklyIntervals(t *testing.T) {
	tests := []struct {
		name    string
		periods []entity.OpeningPeriod
		want    []entity.WeeklyInterval
	}{
		{
			name:    "same day",
			periods: []entity.OpeningPeriod{period(1, 8, 1, 17)}, // Monday 08:00–17:00
			want:    []entity.WeeklyInterval{{OpenMinute: 1440 + 480, CloseMinute: 1440 + 1020}},
		},
		{
			name:    "overnight",
			periods: []entity.OpeningPeriod{period(5, 18, 6, 2)}, // Friday 18:00 – Saturday 02:00
			want:    []entity.WeeklyInterval{{OpenMinute: 5*1440 + 1080, CloseMinute: 6*1440 + 120}},
		},
		{
			name:    "saturday night into sunday wraps the week",
			periods: []entity.OpeningPeriod{period(6, 20, 0, 1)},
			want: []entity.WeeklyInterval{
				{OpenMinute: 6*1440 + 1200, CloseMinute: MinutesPerWeek},
				{OpenMinute: 0, CloseMinute: 60},
			},
		},
		{
			name:    "open 24/7",
			periods: []entity.OpeningPeriod{{Open: entity.DayTime{Day: 0}}},
			want:    []entity.WeeklyInterval{{OpenMinute: 0, CloseMinute: MinutesPerWeek}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := WeeklyIntervals(&entity.OpeningHours{Periods: tt.periods})
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("got %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestIsOpenNowUsesVietnamTime(t *testing.T) {
	oh := &entity.OpeningHours{Periods: []entity.OpeningPeriod{period(1, 8, 1, 17)}}

	// Monday 09:00 in Vietnam is Monday 02:00 UTC.
	mondayMorningVN := time.Date(2026, 11, 30, 9, 0, 0, 0, vntime.Location).UTC()
	if open := IsOpenNow(oh, mondayMorningVN); open == nil || !*open {
		t.Fatal("expected open on Monday 09:00 Vietnam time")
	}

	mondayEveningVN := time.Date(2026, 11, 30, 18, 0, 0, 0, vntime.Location)
	if open := IsOpenNow(oh, mondayEveningVN); open == nil || *open {
		t.Fatal("expected closed on Monday 18:00 Vietnam time")
	}

	if IsOpenNow(nil, mondayMorningVN) != nil {
		t.Fatal("unknown opening hours must return nil")
	}
}
