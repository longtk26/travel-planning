package usecases

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/longtk26/travel-planning/backend/app/modules/itinerary/domain/entity"
	"github.com/longtk26/travel-planning/backend/app/modules/itinerary/domain/rules"
	itineraryout "github.com/longtk26/travel-planning/backend/app/modules/itinerary/ports/out"
)

const (
	maxLLMActivities  = 40
	maxLLMRestaurants = 20
	// Don't start a repair round with less time left than a typical proposal takes.
	minRepairBudget = 8 * time.Second
)

// llmRefs maps prompt refs ("a3", "r1") to place ids and back.
type llmRefs struct {
	toPlace map[string]string
	toRef   map[string]string
}

// generateWithLLM runs the LLM proposal with up to N repair rounds. It returns ok=false with a reason when the
// pipeline should fall back to a template or the heuristic planner.
func (uc *ItineraryUseCases) generateWithLLM(ctx context.Context, pc *planningContext, locked [][]entity.Item) (planOutcome, bool, string) {
	req, refs := buildProposalRequest(pc, locked)
	pool := mealPool(pc)
	capacity := rules.DayCapacities(pc.frames, pc.trip.Pace, locked)

	for round := 0; round <= uc.settings.RepairRounds; round++ {
		start := uc.now()
		res, err := uc.proposer.Propose(ctx, req)
		log := &entity.GenerationLog{
			TripID: &pc.trip.ID, Source: entity.SourceLLM, RepairRounds: round,
			InputTokens: res.InputTokens, OutputTokens: res.OutputTokens,
			CostUsd: float64(res.InputTokens)*uc.settings.InputUsdPerMT/1e6 +
				float64(res.OutputTokens)*uc.settings.OutputUsdPerMT/1e6,
			DurationMs: int(uc.now().Sub(start).Milliseconds()),
		}
		if res.Model != "" {
			log.Model = &res.Model
		}
		if res.Prompt != "" {
			log.Prompt = &res.Prompt
		}
		if res.Response != "" {
			log.Response = &res.Response
		}
		if err != nil {
			reason := "llm_error: " + err.Error()
			if isTimeout(err) || ctx.Err() != nil {
				reason = "llm_timeout"
			}
			log.FallbackReason = &reason
			uc.saveLog(ctx, log)
			uc.logger.Warn().Err(err).Int("round", round).Msg("itinerary LLM proposal failed, falling back")
			return planOutcome{}, false, reason
		}

		prop, unknown := toProposal(res.Days, refs, len(pc.frames))
		out := uc.schedule(pc, prop, pool, locked)
		out.source = entity.SourceLLM
		issues, needsRepair := llmIssues(pc, out, unknown, refs, capacity)
		log.Issues = issues

		hardErrors := generatedErrors(out) > 0
		deadline, hasDeadline := ctx.Deadline()
		outOfTime := round == uc.settings.RepairRounds || (hasDeadline && time.Until(deadline) < minRepairBudget)
		if !needsRepair || (outOfTime && !hardErrors) {
			log.Accepted = true
			uc.saveLog(ctx, log)
			return out, true, ""
		}
		if outOfTime {
			reason := "llm_invalid_after_repair"
			log.FallbackReason = &reason
			uc.saveLog(ctx, log)
			return planOutcome{}, false, reason
		}
		uc.saveLog(ctx, log)
		req.PreviousAnswer = res.Response
		req.Feedback = issues
	}
	return planOutcome{}, false, "llm_invalid_after_repair"
}

func buildProposalRequest(pc *planningContext, locked [][]entity.Item) (itineraryout.ProposalRequest, llmRefs) {
	refs := llmRefs{toPlace: map[string]string{}, toRef: map[string]string{}}
	trip := pc.trip
	lockedPlaces := map[string]bool{}
	for _, day := range locked {
		for _, it := range day {
			if it.PlaceID != nil {
				lockedPlaces[*it.PlaceID] = true
			}
		}
	}

	type weighted struct {
		p *entity.PlaceFacts
		w float64
	}
	var acts, food []weighted
	for _, p := range pc.visible {
		must := slices.Contains(trip.MustVisitPlaceIDs, p.ID)
		w := p.Score * rules.InterestFit(p, trip.Interests)
		if must || lockedPlaces[p.ID] {
			w += 100
		}
		switch {
		case p.Category == entity.CategoryFood && !must:
			if p.Eligible {
				food = append(food, weighted{p, w})
			}
		case must || lockedPlaces[p.ID] || (p.Eligible && p.Location != nil):
			acts = append(acts, weighted{p, w})
		}
	}
	byWeight := func(a, b weighted) int {
		switch {
		case a.w > b.w:
			return -1
		case a.w < b.w:
			return 1
		}
		return compare(a.p.ID, b.p.ID)
	}
	slices.SortFunc(acts, byWeight)
	slices.SortFunc(food, byWeight)

	candidate := func(prefix string, i int, p *entity.PlaceFacts) itineraryout.ProposalCandidate {
		ref := fmt.Sprintf("%s%d", prefix, i+1)
		refs.toPlace[ref] = p.ID
		refs.toRef[p.ID] = ref
		return itineraryout.ProposalCandidate{
			Ref: ref, Name: p.Name, Category: p.Category, Tags: p.Tags, DurationMin: p.DurationMin,
			BestTime: p.BestTimeOfDay, Area: p.Area, MustVisit: slices.Contains(trip.MustVisitPlaceIDs, p.ID),
		}
	}
	req := itineraryout.ProposalRequest{
		Destination: pc.destination.NameVi,
		Country:     pc.destination.CountryCode,
		PartySize:   trip.PartySize,
		Budget:      string(trip.BudgetLevel),
		Pace:        string(trip.Pace),
		Interests:   trip.Interests,
	}
	if pc.destination.NameEn != "" && pc.destination.NameEn != pc.destination.NameVi {
		req.Destination += " (" + pc.destination.NameEn + ")"
	}
	for i, a := range acts {
		if i >= maxLLMActivities && a.w < 100 {
			break
		}
		req.Activities = append(req.Activities, candidate("a", i, a.p))
	}
	for i, f := range food {
		if i >= maxLLMRestaurants {
			break
		}
		req.Restaurants = append(req.Restaurants, candidate("r", i, f.p))
	}

	capacity := rules.DayCapacities(pc.frames, trip.Pace, locked)
	for i, f := range pc.frames {
		day := itineraryout.ProposalDay{
			Day: i + 1, Date: f.Date.Format("2006-01-02"), Weekday: f.Date.Weekday().String(),
			Start: rules.FormatHHMM(f.Start), End: rules.FormatHHMM(f.ActivityEnd()),
			Arrive: f.Arrive, Depart: f.Depart, MaxStops: capacity[i],
		}
		for _, m := range pc.constraints.Meals {
			if rules.MealRequired(m, f) {
				day.Meals = append(day.Meals, m.Kind)
			}
		}
		for _, it := range locked[i] {
			if it.PlaceID != nil {
				if ref, ok := refs.toRef[*it.PlaceID]; ok {
					day.Locked = append(day.Locked, ref)
				}
			}
		}
		req.Days = append(req.Days, day)
	}
	return req, refs
}

// toProposal maps the LLM answer back to place ids; unknown refs are counted and ignored.
func toProposal(days []itineraryout.ProposedDay, refs llmRefs, n int) (rules.Proposal, []string) {
	prop := rules.Proposal{Days: make([]rules.ProposedDay, n)}
	for i := range prop.Days {
		prop.Days[i].Meals = map[string]*rules.ProposedStop{}
	}
	var unknown []string
	stop := func(s itineraryout.ProposedStop) (rules.ProposedStop, bool) {
		id, ok := refs.toPlace[s.Ref]
		if !ok {
			unknown = append(unknown, s.Ref)
			return rules.ProposedStop{}, false
		}
		return rules.ProposedStop{PlaceID: id, Note: entity.LocalizedText{Vi: s.WhyVi, En: s.WhyEn}}, true
	}
	for _, d := range days {
		if d.Day < 1 || d.Day > n {
			continue
		}
		pd := &prop.Days[d.Day-1]
		for _, s := range d.Stops {
			if ps, ok := stop(s); ok {
				pd.Stops = append(pd.Stops, ps)
			}
		}
		for kind, m := range map[string]*itineraryout.ProposedStop{
			entity.KindBreakfast: d.Breakfast, entity.KindLunch: d.Lunch, entity.KindDinner: d.Dinner,
		} {
			if m == nil {
				continue
			}
			if ps, ok := stop(*m); ok {
				pd.Meals[kind] = &ps
			}
		}
	}
	return prop, unknown
}

// llmIssues lists problems to feed back to the LLM and whether they are worth a repair round.
func llmIssues(pc *planningContext, out planOutcome, unknown []string, refs llmRefs, capacity []int) ([]string, bool) {
	var issues []string
	repair := false
	if len(unknown) > 0 {
		issues = append(issues, fmt.Sprintf("refs %v are not in the lists; use only listed refs", unknown))
		repair = repair || len(unknown) > 2
	}
	inPlan := map[string]bool{}
	for _, id := range placeIDs(out.days) {
		inPlan[id] = true
	}
	for _, n := range mustVisitNotices(pc, out) {
		if n.Code == "must_visit_no_time" {
			issues = append(issues, fmt.Sprintf("MUST place %s is missing; put it on a day with room", refs.toRef[n.PlaceID]))
			repair = true
		}
	}
	for i, d := range out.days {
		activities := 0
		for _, it := range d.Items {
			if it.Type == entity.ItemActivity {
				activities++
			}
		}
		if activities == 0 && i < len(capacity) && capacity[i] > 0 {
			issues = append(issues, fmt.Sprintf("day %d has no activities; add up to %d", i+1, capacity[i]))
			repair = true
		}
	}
	for _, dr := range out.dropped {
		ref := refs.toRef[dr.PlaceID]
		if ref == "" || inPlan[dr.PlaceID] {
			continue
		}
		switch dr.Reason {
		case rules.DropClosed:
			issues = append(issues, fmt.Sprintf("%s is closed on day %d; move it to another day or drop it", ref, dr.DayIndex+1))
		case rules.DropNoTime:
			issues = append(issues, fmt.Sprintf("%s did not fit on day %d (too many stops or too far); move or drop it", ref, dr.DayIndex+1))
		}
	}
	if n := generatedErrors(out); n > 0 {
		issues = append(issues, fmt.Sprintf("%d hard constraint violations: %v", n, violationCodes(out.violations)))
		repair = true
	}
	return issues, repair
}

func compare(a, b string) int {
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	}
	return 0
}
