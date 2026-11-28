package rules

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/longtk26/travel-planning/backend/app/modules/itinerary/domain/entity"
	"github.com/longtk26/travel-planning/backend/pkg/vntime"
)

const (
	MinPartySize = 1
	MaxPartySize = 30
	MaxDays      = 10
	MaxMustVisit = 10
)

// ValidateTrip checks wizard input (E2-S1). today is used for "start date not in the past".
func ValidateTrip(t *entity.Trip, customNights bool, now time.Time) []string {
	var errs []string
	if t.PartySize < MinPartySize || t.PartySize > MaxPartySize {
		errs = append(errs, fmt.Sprintf("party_size must be between %d and %d", MinPartySize, MaxPartySize))
	}
	if t.Days < 1 || t.Days > MaxDays {
		errs = append(errs, fmt.Sprintf("days must be between 1 and %d", MaxDays))
	}
	if customNights {
		if t.Nights < 0 || t.Nights > t.Days {
			errs = append(errs, "nights must be between 0 and days")
		}
	} else if t.Nights != t.Days-1 {
		errs = append(errs, "nights must be days - 1 (use custom_duration for other combinations)")
	}
	if t.StartDate.Before(vntime.Today(now)) {
		errs = append(errs, "start_date must not be in the past")
	}
	if !t.OriginCity.IsValid() {
		errs = append(errs, "origin_city is invalid")
	}
	if !t.BudgetLevel.IsValid() {
		errs = append(errs, "budget_level is invalid")
	}
	if !t.Pace.IsValid() {
		errs = append(errs, "pace is invalid")
	}
	for _, i := range t.Interests {
		if !slices.Contains(entity.AllInterests, i) {
			errs = append(errs, "unknown interest: "+i)
		}
	}
	if len(t.MustVisitPlaceIDs) > MaxMustVisit {
		errs = append(errs, fmt.Sprintf("at most %d must-visit places", MaxMustVisit))
	}
	if t.ArriveMin < 0 || t.ArriveMin >= MinutesPerDay || t.DepartMin <= 0 || t.DepartMin >= MinutesPerDay {
		errs = append(errs, "arrive/depart times must be within the day")
	}
	if t.Days == 1 && t.DepartMin-t.ArriveMin < 4*60 {
		errs = append(errs, "a one-day trip needs at least 4 hours between arrival and departure")
	}
	return errs
}

// ParseDate parses "YYYY-MM-DD" as a Vietnam calendar date.
func ParseDate(s string) (time.Time, error) {
	return time.ParseInLocation(time.DateOnly, s, vntime.Location)
}

// ParseHHMM parses "HH:MM" into minutes since midnight.
func ParseHHMM(s string) (int, bool) {
	h, m, ok := strings.Cut(s, ":")
	if !ok {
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
	return fmt.Sprintf("%02d:%02d", minutes/60, minutes%60)
}

// TemplateProposal turns a template's resolved items into a proposal (order and notes; times come from the scheduler).
func TemplateProposal(t *entity.Template) Proposal {
	p := Proposal{Days: make([]ProposedDay, t.Days)}
	for i := range p.Days {
		p.Days[i].Meals = map[string]*ProposedStop{}
	}
	for _, it := range t.Items {
		if it.PlaceID == nil || it.Day < 1 || it.Day > t.Days {
			continue
		}
		stop := ProposedStop{PlaceID: *it.PlaceID, Note: it.Note}
		if nb, ok := ParseHHMM(it.NotBefore); ok {
			stop.NotBefore = nb
		}
		day := &p.Days[it.Day-1]
		if it.Kind == "activity" {
			day.Stops = append(day.Stops, stop)
		} else {
			s := stop
			day.Meals[it.Kind] = &s
		}
	}
	return p
}

// TemplateMatch scores how well a published template fits a trip; -1 = unusable (other duration).
func TemplateMatch(t *entity.Template, trip *entity.Trip) int {
	if t.Status != entity.TemplatePublished || t.Days != trip.Days || t.Nights != trip.Nights {
		return -1
	}
	score := 0
	if t.Pace == trip.Pace {
		score += 2
	}
	for _, i := range trip.Interests {
		if slices.Contains(t.Interests, i) {
			score++
		}
	}
	return score
}
