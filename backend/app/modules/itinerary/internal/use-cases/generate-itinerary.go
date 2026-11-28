package usecases

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/longtk26/travel-planning/backend/app/modules/itinerary/domain"
	"github.com/longtk26/travel-planning/backend/app/modules/itinerary/domain/entity"
	"github.com/longtk26/travel-planning/backend/app/modules/itinerary/domain/rules"
	"github.com/longtk26/travel-planning/backend/app/modules/itinerary/dto"
	"github.com/longtk26/travel-planning/backend/pkg/exceptions"
)

// planOutcome is one candidate itinerary with what the scheduler and validator found.
type planOutcome struct {
	days         []entity.Day
	dropped      []rules.Dropped
	violations   []rules.Violation
	source       entity.GenerationSource
	templateSlug *string
}

// GenerateItinerary builds the trip's plan (E2-S3): LLM proposal → scheduler → validator → repair, then a curated
// template, then the heuristic planner. Locked items are kept. With day_index only that day is rebuilt (E2-S7).
func (uc *ItineraryUseCases) GenerateItinerary(ctx context.Context, tripID string, caller Caller, in dto.GenerateDto) (dto.TripDetailDto, error) {
	a, err := uc.authorize(ctx, tripID, caller, needEdit)
	if err != nil {
		return dto.TripDetailDto{}, err
	}
	trip := a.trip
	pc, err := uc.loadPlanningContext(ctx, trip)
	if err != nil {
		return dto.TripDetailDto{}, err
	}
	current, err := uc.trips.GetItinerary(ctx, trip)
	if err != nil {
		return dto.TripDetailDto{}, exceptions.ErrInternalServerError("Failed to load itinerary", err)
	}
	if err := uc.addPlaces(ctx, pc, placeIDs(current.Days)); err != nil {
		return dto.TripDetailDto{}, err
	}
	locked := lockedItems(pc.withStay(current.Days), trip.Days)

	if in.DayIndex != nil {
		if *in.DayIndex >= trip.Days {
			return dto.TripDetailDto{}, exceptions.ErrBadRequest("day_index is outside the trip", nil)
		}
		return uc.regenerateDay(ctx, a, pc, current.Days, locked, *in.DayIndex, in.Lang)
	}

	out := uc.generate(ctx, pc, locked)
	source := out.source
	err = uc.saveItinerary(ctx, domain.SaveItineraryInput{
		TripID: trip.ID, BaseVersion: trip.ItineraryVersion, Days: out.days, Reason: entity.ReasonGenerate,
		Source: &source, Notices: mustVisitNotices(pc, out),
	})
	if err != nil {
		return dto.TripDetailDto{}, err
	}
	return uc.detailFor(ctx, a, in.Lang)
}

func (uc *ItineraryUseCases) generate(ctx context.Context, pc *planningContext, locked [][]entity.Item) planOutcome {
	reason := "llm_disabled"
	if uc.proposer.Enabled() {
		gctx, cancel := context.WithTimeout(ctx, uc.settings.GenerationTimeout)
		out, ok, why := uc.generateWithLLM(gctx, pc, locked)
		cancel()
		if ok {
			return out
		}
		reason = why
	}
	if out, ok := uc.generateFromTemplate(ctx, pc, locked, reason); ok {
		return out
	}
	return uc.generateHeuristic(ctx, pc, locked, reason)
}

// schedule times every day of a proposal and validates the result.
func (uc *ItineraryUseCases) schedule(pc *planningContext, prop rules.Proposal, pool []string, locked [][]entity.Item) planOutcome {
	used := map[string]bool{}
	for _, day := range locked {
		for _, it := range day {
			if it.PlaceID != nil {
				used[*it.PlaceID] = true
			}
		}
	}
	out := planOutcome{days: make([]entity.Day, len(pc.frames))}
	capacity := rules.DayCapacities(pc.frames, pc.trip.Pace, locked)
	for i, f := range pc.frames {
		var day rules.ProposedDay
		if i < len(prop.Days) {
			day = prop.Days[i]
		}
		items, dropped := rules.ScheduleDay(rules.ScheduleInput{
			Frame: f, Day: day, Fixed: locked[i], MealPool: pool, Places: pc.places, Used: used,
			Constraints: pc.constraints, Travel: pc.travel, NewID: uc.newID, MealNote: rules.MealNote,
			MaxActivities: capacity[i], StayLocation: pc.stayLocation(),
		})
		out.days[i] = entity.Day{Index: i, Items: items}
		out.dropped = append(out.dropped, dropped...)
	}
	out.violations = pc.validate(out.days)
	return out
}

// generatedErrors counts hard violations the generator caused (not those between the traveller's locked items).
func generatedErrors(out planOutcome) int {
	locked := map[string]bool{}
	for _, d := range out.days {
		for _, it := range d.Items {
			if it.Locked {
				locked[it.ID] = true
			}
		}
	}
	n := 0
	for _, v := range out.violations {
		if v.Severity == rules.SeverityError && !locked[v.ItemID] {
			n++
		}
	}
	return n
}

func (uc *ItineraryUseCases) generateFromTemplate(ctx context.Context, pc *planningContext, locked [][]entity.Item, reason string) (planOutcome, bool) {
	templates, err := uc.templates.ListPublished(ctx, pc.destination.ID, pc.trip.Days)
	if err != nil {
		uc.logger.Warn().Err(err).Msg("failed to load itinerary templates")
		return planOutcome{}, false
	}
	best, bestScore := -1, -1
	for i := range templates {
		if s := rules.TemplateMatch(&templates[i], pc.trip); s > bestScore {
			best, bestScore = i, s
		}
	}
	if best < 0 {
		return planOutcome{}, false
	}
	t := &templates[best]
	start := uc.now()
	prop := rules.TemplateProposal(t)
	addMissingMustVisit(&prop, pc)
	out := uc.schedule(pc, prop, mealPool(pc), locked)
	out.source, out.templateSlug = entity.SourceTemplate, &t.Slug
	ok := generatedErrors(out) == 0
	uc.saveLog(ctx, &entity.GenerationLog{
		TripID: &pc.trip.ID, Source: entity.SourceTemplate, TemplateSlug: &t.Slug, Accepted: ok, FallbackReason: &reason,
		DurationMs: int(uc.now().Sub(start).Milliseconds()), Issues: outcomeIssues(out),
	})
	return out, ok
}

func (uc *ItineraryUseCases) generateHeuristic(ctx context.Context, pc *planningContext, locked [][]entity.Item, reason string) planOutcome {
	start := uc.now()
	prop, pool := rules.HeuristicProposal(rules.PlanRequest{
		Frames: pc.frames, Places: pc.visible, Interests: pc.trip.Interests, Pace: pc.trip.Pace,
		MustVisit: pc.trip.MustVisitPlaceIDs, Fixed: locked, Note: rules.PlaceNote,
	})
	out := uc.schedule(pc, prop, pool, locked)
	out.source = entity.SourceHeuristic
	uc.saveLog(ctx, &entity.GenerationLog{
		TripID: &pc.trip.ID, Source: entity.SourceHeuristic, Accepted: true, FallbackReason: &reason,
		DurationMs: int(uc.now().Sub(start).Milliseconds()), Issues: outcomeIssues(out),
	})
	return out
}

// regenerateDay rebuilds one day with fresh places, keeping its locked items and the rest of the trip.
func (uc *ItineraryUseCases) regenerateDay(ctx context.Context, a *tripAccess, pc *planningContext, days []entity.Day, locked [][]entity.Item, d int, lang string) (dto.TripDetailDto, error) {
	exclude := map[string]bool{}
	used := map[string]bool{}
	for i, day := range days {
		for _, it := range day.Items {
			if it.PlaceID == nil {
				continue
			}
			exclude[*it.PlaceID] = true // other days' places, and this day's current picks (to get alternatives)
			if i != d {
				used[*it.PlaceID] = true
			}
		}
	}
	var mustVisit []string
	for _, id := range pc.trip.MustVisitPlaceIDs {
		if !used[id] {
			mustVisit = append(mustVisit, id)
			delete(exclude, id)
		}
	}
	frame := pc.frames[d]
	prop, pool := rules.HeuristicProposal(rules.PlanRequest{
		Frames: []rules.DayFrame{frame}, Places: pc.visible, Interests: pc.trip.Interests, Pace: pc.trip.Pace,
		MustVisit: mustVisit, Exclude: exclude, Fixed: [][]entity.Item{locked[d]}, Note: rules.PlaceNote,
	})
	items, _ := rules.ScheduleDay(rules.ScheduleInput{
		Frame: frame, Day: prop.Days[0], Fixed: locked[d], MealPool: pool, Places: pc.places, Used: used,
		Constraints: pc.constraints, Travel: pc.travel, NewID: uc.newID, MealNote: rules.MealNote,
		MaxActivities: rules.DayCapacities([]rules.DayFrame{frame}, pc.trip.Pace, [][]entity.Item{locked[d]})[0],
		StayLocation:  pc.stayLocation(),
	})
	next := slices.Clone(days)
	next[d] = entity.Day{Index: d, Items: items}
	source := entity.SourceHeuristic
	err := uc.saveItinerary(ctx, domain.SaveItineraryInput{
		TripID: pc.trip.ID, BaseVersion: pc.trip.ItineraryVersion, Days: next, Reason: entity.ReasonRegenerateDay, Source: &source,
	})
	if err != nil {
		return dto.TripDetailDto{}, err
	}
	return uc.detailFor(ctx, a, lang)
}

// lockedItems returns the traveller's locked items per day.
func lockedItems(days []entity.Day, n int) [][]entity.Item {
	out := make([][]entity.Item, n)
	for _, d := range days {
		if d.Index >= n {
			continue
		}
		for _, it := range d.Items {
			if it.Locked {
				out[d.Index] = append(out[d.Index], it)
			}
		}
	}
	return out
}

// mealPool lists eligible food places, best for the traveller first.
func mealPool(pc *planningContext) []string {
	var food []*entity.PlaceFacts
	for _, p := range pc.visible {
		if p.Category == entity.CategoryFood && p.Eligible {
			food = append(food, p)
		}
	}
	slices.SortStableFunc(food, func(a, b *entity.PlaceFacts) int {
		wa, wb := a.Score*rules.InterestFit(a, pc.trip.Interests), b.Score*rules.InterestFit(b, pc.trip.Interests)
		switch {
		case wa > wb:
			return -1
		case wa < wb:
			return 1
		}
		return 0
	})
	ids := make([]string, len(food))
	for i, p := range food {
		ids[i] = p.ID
	}
	return ids
}

// addMissingMustVisit appends must-visit places a template lacks to its lightest day.
func addMissingMustVisit(prop *rules.Proposal, pc *planningContext) {
	if len(prop.Days) == 0 {
		return
	}
	for _, id := range pc.trip.MustVisitPlaceIDs {
		present := false
		for _, d := range prop.Days {
			if slices.ContainsFunc(d.Stops, func(s rules.ProposedStop) bool { return s.PlaceID == id }) {
				present = true
			}
		}
		p := pc.places[id]
		if present || p == nil || p.Category == entity.CategoryFood {
			continue
		}
		lightest := 0
		for i, d := range prop.Days {
			if len(d.Stops) < len(prop.Days[lightest].Stops) {
				lightest = i
			}
		}
		prop.Days[lightest].Stops = append(prop.Days[lightest].Stops, rules.ProposedStop{PlaceID: id, Note: rules.PlaceNote(p)})
	}
}

// mustVisitNotices tells the traveller why a must-visit place is not in the plan (E2-S3).
func mustVisitNotices(pc *planningContext, out planOutcome) []entity.Notice {
	notices := []entity.Notice{}
	inPlan := map[string]bool{}
	for _, id := range placeIDs(out.days) {
		inPlan[id] = true
	}
	for _, id := range pc.trip.MustVisitPlaceIDs {
		if inPlan[id] {
			continue
		}
		p := pc.places[id]
		if p == nil || p.Hidden {
			notices = append(notices, entity.Notice{Code: "must_visit_unknown", PlaceID: id})
			continue
		}
		code := "must_visit_closed"
		for _, f := range pc.frames {
			if rules.OpenDuring(p.Hours, f.Date, f.Start, f.ActivityEnd()) {
				code = "must_visit_no_time"
				break
			}
		}
		notices = append(notices, entity.Notice{Code: code, PlaceID: id})
	}
	return notices
}

// outcomeIssues summarises violations and dropped stops for the generation log.
func outcomeIssues(out planOutcome) []string {
	issues := violationCodes(out.violations)
	for _, d := range out.dropped {
		issues = append(issues, fmt.Sprintf("dropped day %d %s (%s)", d.DayIndex+1, d.PlaceID, d.Reason))
	}
	return issues
}

func violationCodes(vs []rules.Violation) []string {
	out := []string{}
	for _, v := range vs {
		out = append(out, v.Code)
	}
	return out
}

func isTimeout(err error) bool {
	return errors.Is(err, context.DeadlineExceeded)
}
