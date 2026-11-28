package usecases

import (
	"context"
	"net/http"
	"testing"

	"github.com/longtk26/travel-planning/backend/app/modules/itinerary/domain/entity"
	"github.com/longtk26/travel-planning/backend/app/modules/itinerary/domain/rules"
	"github.com/longtk26/travel-planning/backend/app/modules/itinerary/dto"
)

func planned(t *testing.T, env *testEnv) (string, string) {
	t.Helper()
	id, token := createTrip(t, env)
	if _, err := env.uc.GenerateItinerary(context.Background(), id, Caller{Token: token}, dto.GenerateDto{}); err != nil {
		t.Fatal(err)
	}
	return id, token
}

func transportItem(d dto.TripDetailDto, day int, kind string) *dto.ItemDto {
	for i := range d.Days[day].Items {
		if it := &d.Days[day].Items[i]; it.Type == string(entity.ItemTransport) && it.Kind == kind {
			return it
		}
	}
	return nil
}

func costLine(d dto.TripDetailDto, c rules.CostCategory) rules.CostLine {
	for _, l := range d.Cost.Lines {
		if l.Category == c {
			return l
		}
	}
	return rules.CostLine{}
}

func TestSaveTransportRetimesPlanAndPricesIntercity(t *testing.T) {
	env := newEnv(nil)
	id, token := planned(t, env)
	ctx := context.Background()

	got, err := env.uc.SaveTripTransport(ctx, id, Caller{Token: token}, dto.SaveTransportDto{
		Outbound: &dto.RouteChoiceDto{RouteID: routeBus, DepartTime: "22:00"},
		Return:   &dto.RouteChoiceDto{RouteID: routeFlight, DepartTime: "17:00"},
	})
	if err != nil {
		t.Fatal(err)
	}
	// Overnight bus 22:00 + 7 h → 05:00 on day 1; default transfer (taxi, 20 min) keeps the 30-min arrival block.
	// Return flight 17:00: 90 min boarding + 45 min airport shuttle (taxi is not offered there).
	tr := got.Trip
	if tr.ArriveTime != "05:00" || tr.DepartTime != "17:00" || tr.Transport.ArriveBlockMin != 30 || tr.Transport.DepartBlockMin != 135 {
		t.Fatalf("trip times = %s/%s blocks %d/%d", tr.ArriveTime, tr.DepartTime, tr.Transport.ArriveBlockMin, tr.Transport.DepartBlockMin)
	}
	if tr.ItineraryVersion != 2 {
		t.Fatalf("re-timing the plan must save a new version, got %d", tr.ItineraryVersion)
	}

	detail, err := env.uc.GetTrip(ctx, id, Caller{Token: token}, "vi")
	if err != nil {
		t.Fatal(err)
	}
	arrive := transportItem(detail, 0, entity.KindArrive)
	if arrive == nil || arrive.StartMin != 5*60 || arrive.Transport == nil || arrive.Transport.DayOffset != 1 ||
		arrive.Transport.DepartTime != "22:00" || arrive.Transport.Transfer == nil || arrive.Transport.Transfer.Mode != "taxi" {
		t.Fatalf("arrival item = %+v", arrive)
	}
	depart := transportItem(detail, 1, entity.KindDepart)
	if depart == nil || depart.EndMin != 17*60 || depart.StartMin != 17*60-135 {
		t.Fatalf("departure item = %+v", depart)
	}
	intercity := costLine(detail, rules.CostIntercity)
	if !intercity.Included || intercity.Total.Min != (250_000+600_000)*4 || intercity.Total.Max != (350_000+1_800_000)*4 {
		t.Fatalf("intercity line = %+v", intercity)
	}
	for _, n := range detail.Cost.Notes {
		if n == "intercity_not_included" {
			t.Fatal("intercity is chosen: the 'not included' note must go")
		}
	}
	// Transfers: one taxi (60–80k) on arrival, 4 × 50k shuttle to the airport.
	if local := costLine(detail, rules.CostLocal); local.Total.Min < 60_000+200_000 {
		t.Fatalf("local line should include both transfers, got %+v", local)
	}
}

func TestSaveTransportRejectsUnknownChoices(t *testing.T) {
	env := newEnv(nil)
	id, token := createTrip(t, env)
	ctx := context.Background()
	cases := []dto.SaveTransportDto{
		{Outbound: &dto.RouteChoiceDto{RouteID: "20000000-0000-0000-0000-000000000099", DepartTime: "08:00"}},
		{Outbound: &dto.RouteChoiceDto{RouteID: routeFlight, DepartTime: "08:00"}, ArrivalTransfer: "walk"},
		{ArrivalTransfer: "taxi"},
	}
	for i, c := range cases {
		if _, err := env.uc.SaveTripTransport(ctx, id, Caller{Token: token}, c); status(err) != http.StatusBadRequest {
			t.Errorf("case %d: want 400, got %v", i, err)
		}
	}
}

func TestRentedScootersArePaidPerDayNotPerLeg(t *testing.T) {
	env := newEnv(nil)
	id, token := planned(t, env)
	ctx := context.Background()
	if _, err := env.uc.SaveTripTransport(ctx, id, Caller{Token: token}, dto.SaveTransportDto{LocalMode: "motorbike_rental"}); err != nil {
		t.Fatal(err)
	}
	detail, err := env.uc.GetTrip(ctx, id, Caller{Token: token}, "vi")
	if err != nil {
		t.Fatal(err)
	}
	if detail.Transport.LocalMode != "motorbike_rental" || !detail.Transport.LocalChosen {
		t.Fatalf("transport info = %+v", detail.Transport)
	}
	rides := 0
	for _, day := range detail.Days {
		for _, it := range day.Items {
			if leg := it.TravelToNext; leg != nil && leg.Mode != "walk" {
				rides++
				if leg.Mode != "motorbike" || leg.CostMaxVnd != 0 {
					t.Fatalf("a rented scooter leg costs nothing per ride: %+v", leg)
				}
			}
		}
	}
	if rides == 0 {
		t.Fatal("fixture should have ridden legs")
	}
	if local := costLine(detail, rules.CostLocal); local.Total.Min != 400_000 || local.Total.Max != 700_000 {
		t.Fatalf("local line = rental total, got %+v", local)
	}
	if detail.Trip.ItineraryVersion != 1 {
		t.Fatal("changing only the local mode must not re-time the plan")
	}
}

func TestChangingOriginOrTimeClearsStaleRoutes(t *testing.T) {
	env := newEnv(nil)
	id, token := createTrip(t, env)
	ctx := context.Background()
	if _, err := env.uc.SaveTripTransport(ctx, id, Caller{Token: token}, dto.SaveTransportDto{
		Outbound: &dto.RouteChoiceDto{RouteID: routeFlight, DepartTime: "08:00"},
		Return:   &dto.RouteChoiceDto{RouteID: routeBus, DepartTime: "21:00"},
	}); err != nil {
		t.Fatal(err)
	}
	depart := "16:00"
	d, err := env.uc.UpdateTrip(ctx, id, Caller{Token: token}, dto.UpdateTripDto{DepartTime: &depart})
	if err != nil {
		t.Fatal(err)
	}
	if d.Trip.Transport.ReturnRouteID != nil || d.Trip.Transport.OutboundRouteID == nil || d.Trip.Transport.DepartBlockMin != 30 {
		t.Fatalf("a hand-set departure drops only the return route: %+v", d.Trip.Transport)
	}
	origin := "hanoi"
	d, err = env.uc.UpdateTrip(ctx, id, Caller{Token: token}, dto.UpdateTripDto{OriginCity: &origin})
	if err != nil {
		t.Fatal(err)
	}
	if d.Trip.Transport.OutboundRouteID != nil || d.Trip.Transport.ArriveBlockMin != 30 {
		t.Fatalf("another departure city drops the routes: %+v", d.Trip.Transport)
	}
}
