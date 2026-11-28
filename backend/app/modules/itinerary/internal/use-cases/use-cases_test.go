package usecases

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"testing"

	"github.com/longtk26/travel-planning/backend/app/modules/itinerary/domain/entity"
	"github.com/longtk26/travel-planning/backend/app/modules/itinerary/dto"
	itineraryout "github.com/longtk26/travel-planning/backend/app/modules/itinerary/ports/out"
	"github.com/longtk26/travel-planning/backend/pkg/exceptions"
)

func createTrip(t *testing.T, env *testEnv, mustVisit ...string) (string, string) {
	t.Helper()
	detail, token, err := env.uc.CreateTrip(context.Background(), Caller{}, dto.CreateTripDto{
		Destination: "dalat", StartDate: "2026-12-05", Days: 2, OriginCity: "hcm", PartySize: 4,
		BudgetLevel: "mid", Pace: "balanced", Interests: []string{"nature"}, MustVisitPlaceIDs: mustVisit,
	})
	if err != nil {
		t.Fatalf("create trip: %v", err)
	}
	return detail.Trip.ID, token
}

func status(err error) int {
	var appErr *exceptions.AppError
	if errors.As(err, &appErr) {
		return appErr.Status
	}
	return 0
}

func activityIDs(d dto.TripDetailDto) []string {
	var ids []string
	for _, day := range d.Days {
		for _, it := range day.Items {
			if it.Type == string(entity.ItemActivity) && it.Place != nil {
				ids = append(ids, it.Place.ID)
			}
		}
	}
	return ids
}

func TestTokenIsRequired(t *testing.T) {
	env := newEnv(nil)
	id, token := createTrip(t, env)
	ctx := context.Background()
	if _, err := env.uc.GetTrip(ctx, id, Caller{}, "vi"); status(err) != http.StatusNotFound {
		t.Fatalf("no token must look like a missing trip, got %v", err)
	}
	if _, err := env.uc.GetTrip(ctx, id, Caller{Token: token + "x"}, "vi"); status(err) != http.StatusNotFound {
		t.Fatalf("a wrong token must look like a missing trip, got %v", err)
	}
	if _, err := env.uc.GetTrip(ctx, id, Caller{Token: token}, "vi"); err != nil {
		t.Fatalf("the right token opens the trip, got %v", err)
	}
	if env.trips.trips[id].EditTokenHash == token {
		t.Fatal("only the token's hash may be stored")
	}
}

func TestWithoutLLMFallsBackToHeuristicAndLogs(t *testing.T) {
	env := newEnv(nil)
	id, token := createTrip(t, env)
	detail, err := env.uc.GenerateItinerary(context.Background(), id, Caller{Token: token}, dto.GenerateDto{})
	if err != nil {
		t.Fatal(err)
	}
	if detail.Trip.GeneratedSource == nil || *detail.Trip.GeneratedSource != "heuristic" || detail.Trip.ItineraryVersion != 1 {
		t.Fatalf("want a heuristic plan as version 1, got %+v", detail.Trip)
	}
	for _, v := range detail.Violations {
		if v.Severity == "error" {
			t.Fatalf("a generated plan has no hard violations, got %+v", detail.Violations)
		}
	}
	if len(env.logs.logs) != 1 || *env.logs.logs[0].FallbackReason != "llm_disabled" {
		t.Fatalf("want one heuristic log with fallback reason, got %+v", env.logs.logs)
	}
}

func TestTemplateIsPreferredOverHeuristic(t *testing.T) {
	env := newEnv(nil)
	lake, view := pLake, pView
	env.templates.list = []entity.Template{{
		Slug: "classic", DestinationID: "dest-1", Days: 2, Nights: 1, Pace: entity.PaceBalanced, Status: entity.TemplatePublished,
		Items: []entity.TemplateItem{{Day: 1, Kind: "activity", PlaceID: &lake}, {Day: 2, Kind: "activity", PlaceID: &view}},
	}}
	id, token := createTrip(t, env)
	detail, err := env.uc.GenerateItinerary(context.Background(), id, Caller{Token: token}, dto.GenerateDto{})
	if err != nil {
		t.Fatal(err)
	}
	if *detail.Trip.GeneratedSource != "template" || !slices.Equal(activityIDs(detail), []string{pLake, pView}) {
		t.Fatalf("want the template's places, got %s %v", *detail.Trip.GeneratedSource, activityIDs(detail))
	}
}

// answer builds an LLM answer from refs, resolving place ids through the request's candidate list.
func answer(perDay ...[]string) func(req itineraryout.ProposalRequest) ([]itineraryout.ProposedDay, error) {
	return func(req itineraryout.ProposalRequest) ([]itineraryout.ProposedDay, error) {
		refOf := map[string]string{}
		for _, c := range append(req.Activities, req.Restaurants...) {
			refOf["Place "+c.Name[len("Place "):]] = c.Ref
		}
		var days []itineraryout.ProposedDay
		for i, ids := range perDay {
			d := itineraryout.ProposedDay{Day: i + 1}
			for _, id := range ids {
				ref := refOf["Place "+id]
				if ref == "" {
					ref = "zz9" // unknown on purpose
				}
				d.Stops = append(d.Stops, itineraryout.ProposedStop{Ref: ref, WhyVi: "vì", WhyEn: "because"})
			}
			days = append(days, d)
		}
		return days, nil
	}
}

func TestLLMPlanIsAcceptedAndCosted(t *testing.T) {
	env := newEnv(&fakeProposer{answers: []func(itineraryout.ProposalRequest) ([]itineraryout.ProposedDay, error){
		answer([]string{pPagoda, pLake}, []string{pView, pCafe}),
	}})
	id, token := createTrip(t, env)
	detail, err := env.uc.GenerateItinerary(context.Background(), id, Caller{Token: token}, dto.GenerateDto{Lang: "en"})
	if err != nil {
		t.Fatal(err)
	}
	if *detail.Trip.GeneratedSource != "llm" || !slices.Equal(activityIDs(detail), []string{pPagoda, pLake, pView, pCafe}) {
		t.Fatalf("want the LLM plan in its order, got %s %v", *detail.Trip.GeneratedSource, activityIDs(detail))
	}
	req := env.proposer.requests[0]
	if len(req.Days) != 2 || req.Days[0].MaxStops == 0 || len(req.Restaurants) != 3 {
		t.Fatalf("the prompt needs day frames, stop budgets and restaurants, got %+v", req)
	}
	for _, c := range req.Activities {
		if c.Category == entity.CategoryFood {
			t.Fatalf("food places are offered as restaurants only: %+v", c)
		}
	}
	log := env.logs.logs[0]
	if !log.Accepted || log.CostUsd != 1000*4/1e6+500*20/1e6 {
		t.Fatalf("want an accepted log with token cost, got %+v", log)
	}
}

func TestLLMRepairRoundFixesMissingMustVisit(t *testing.T) {
	env := newEnv(&fakeProposer{answers: []func(itineraryout.ProposalRequest) ([]itineraryout.ProposedDay, error){
		answer([]string{pLake}, []string{pView}),          // forgets the must-visit pagoda
		answer([]string{pLake, pPagoda}, []string{pView}), // repaired
	}})
	id, token := createTrip(t, env, pPagoda)
	detail, err := env.uc.GenerateItinerary(context.Background(), id, Caller{Token: token}, dto.GenerateDto{})
	if err != nil {
		t.Fatal(err)
	}
	if len(env.proposer.requests) != 2 || len(env.proposer.requests[1].Feedback) == 0 || env.proposer.requests[1].PreviousAnswer == "" {
		t.Fatalf("want one repair round with feedback, got %d requests", len(env.proposer.requests))
	}
	if !slices.Contains(activityIDs(detail), pPagoda) || len(detail.Trip.Notices) != 0 {
		t.Fatalf("the repaired plan includes the must-visit place, got %v %+v", activityIDs(detail), detail.Trip.Notices)
	}
}

func TestLLMErrorFallsBack(t *testing.T) {
	env := newEnv(&fakeProposer{answers: []func(itineraryout.ProposalRequest) ([]itineraryout.ProposedDay, error){
		func(itineraryout.ProposalRequest) ([]itineraryout.ProposedDay, error) { return nil, errors.New("boom") },
	}})
	id, token := createTrip(t, env)
	detail, err := env.uc.GenerateItinerary(context.Background(), id, Caller{Token: token}, dto.GenerateDto{})
	if err != nil {
		t.Fatal(err)
	}
	if *detail.Trip.GeneratedSource != "heuristic" || len(env.logs.logs) != 2 || env.logs.logs[0].Accepted {
		t.Fatalf("want a failed LLM log then the heuristic, got %s %+v", *detail.Trip.GeneratedSource, env.logs.logs)
	}
}

func TestMustVisitClosedIsExplained(t *testing.T) {
	env := newEnv(nil)
	id, token := createTrip(t, env, pClosed)
	detail, err := env.uc.GenerateItinerary(context.Background(), id, Caller{Token: token}, dto.GenerateDto{})
	if err != nil {
		t.Fatal(err)
	}
	if len(detail.Trip.Notices) != 1 || detail.Trip.Notices[0].Code != "must_visit_closed" || detail.Trip.Notices[0].PlaceName == "" {
		t.Fatalf("want a must_visit_closed notice with the place name, got %+v", detail.Trip.Notices)
	}
}

func TestEditVersionsAndUndo(t *testing.T) {
	env := newEnv(nil)
	ctx := context.Background()
	id, token := createTrip(t, env)
	gen, _ := env.uc.GenerateItinerary(ctx, id, Caller{Token: token}, dto.GenerateDto{})

	// Remove every item of day 2 and add a custom item.
	save := dto.SaveItineraryDto{BaseVersion: gen.Trip.ItineraryVersion, Days: make([]dto.SaveDayDto, 2)}
	for _, it := range gen.Days[0].Items {
		s := dto.SaveItemDto{ID: it.ID, Type: it.Type, Kind: it.Kind, StartMin: it.StartMin, EndMin: it.EndMin, NoteVi: it.NoteVi}
		if it.Place != nil {
			s.PlaceID = &it.Place.ID
		}
		save.Days[0].Items = append(save.Days[0].Items, s)
	}
	save.Days[1].Items = []dto.SaveItemDto{{Type: "custom", Title: "Free day", StartMin: 9 * 60, EndMin: 17 * 60}}
	edited, err := env.uc.SaveItinerary(ctx, id, Caller{Token: token}, save)
	if err != nil {
		t.Fatal(err)
	}
	if edited.Trip.ItineraryVersion != 2 || len(edited.Days[1].Items) != 1 || edited.Days[1].Items[0].ID == "" {
		t.Fatalf("want version 2 with the custom item, got %+v", edited.Days[1])
	}
	if _, err := env.uc.SaveItinerary(ctx, id, Caller{Token: token}, save); status(err) != http.StatusConflict {
		t.Fatalf("a stale base version must conflict, got %v", err)
	}

	undone, err := env.uc.RestoreVersion(ctx, id, Caller{Token: token}, 1, "vi")
	if err != nil {
		t.Fatal(err)
	}
	if undone.Trip.ItineraryVersion != 3 || len(undone.Days[1].Items) != len(gen.Days[1].Items) {
		t.Fatalf("undo restores version 1 as version 3, got v%d with %d items", undone.Trip.ItineraryVersion, len(undone.Days[1].Items))
	}
	versions, _ := env.uc.ListVersions(ctx, id, Caller{Token: token})
	if len(versions.Items) != 3 || !versions.Items[0].Current || versions.Items[0].Reason != "restore" {
		t.Fatalf("want 3 versions, newest current, got %+v", versions.Items)
	}
}

func TestSaveRejectsPlacesOfOtherDestinations(t *testing.T) {
	env := newEnv(nil)
	id, token := createTrip(t, env)
	other := "99999999-0000-0000-0000-000000000001"
	_, err := env.uc.SaveItinerary(context.Background(), id, Caller{Token: token}, dto.SaveItineraryDto{
		Days: []dto.SaveDayDto{{Items: []dto.SaveItemDto{{Type: "activity", PlaceID: &other, StartMin: 600, EndMin: 660}}}, {}},
	})
	if status(err) != http.StatusBadRequest {
		t.Fatalf("an unknown place must be rejected, got %v", err)
	}
}
