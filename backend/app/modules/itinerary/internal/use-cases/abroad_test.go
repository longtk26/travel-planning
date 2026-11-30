package usecases

import (
	"context"
	"net/http"
	"testing"

	"github.com/longtk26/travel-planning/backend/app/modules/itinerary/domain/entity"
	"github.com/longtk26/travel-planning/backend/app/modules/itinerary/domain/rules"
	"github.com/longtk26/travel-planning/backend/app/modules/itinerary/dto"
	itineraryout "github.com/longtk26/travel-planning/backend/app/modules/itinerary/ports/out"
)

func newEnvAbroad(proposer *fakeProposer) *testEnv {
	env := newEnv(proposer)
	dest := &env.uc.catalog.(*fakeCatalog).dest
	dest.Requested, dest.Abroad, dest.CountryCode = true, true, "TH"
	return env
}

// Outside Vietnam (E1-S12) the plan is the same, without our Vietnamese prices, fares and ride apps.
func TestTripAbroadHasNoVietnamesePrices(t *testing.T) {
	env := newEnvAbroad(nil)
	id, token := planned(t, env)
	ctx := context.Background()
	d, err := env.uc.GetTrip(ctx, id, Caller{Token: token}, "vi")
	if err != nil {
		t.Fatal(err)
	}
	if !d.Trip.Destination.Abroad || d.Trip.Destination.CountryCode != "TH" || len(activityIDs(d)) == 0 {
		t.Fatalf("trip = %+v", d.Trip)
	}
	if d.Cost != nil {
		t.Fatalf("no cost estimate abroad: %+v", d.Cost)
	}
	if len(d.Transport.RideApps) != 0 || len(d.Transport.Taxis) != 0 || d.Transport.Local != nil {
		t.Fatalf("no Vietnamese ride apps abroad: %+v", d.Transport)
	}
	legs := 0
	for _, day := range d.Days {
		for _, it := range day.Items {
			if it.Cost.PerPerson != (rules.PriceRange{}) {
				t.Fatalf("%s has an estimated cost: %+v", it.ID, it.Cost)
			}
			if leg := it.TravelToNext; leg != nil {
				legs++
				if leg.CostMaxVnd != 0 || leg.Mode == string(rules.ModeMotorbike) {
					t.Fatalf("leg = %+v", leg)
				}
			}
		}
	}
	if legs == 0 {
		t.Fatal("travel times are still estimated")
	}

	if _, err := env.uc.GetTripTransport(ctx, id, Caller{Token: token}, "vi"); status(err) != http.StatusNotFound {
		t.Fatalf("no transport page abroad: %v", err)
	}
	_, err = env.uc.SaveTripTransport(ctx, id, Caller{Token: token}, dto.SaveTransportDto{LocalMode: "ride_hailing"})
	if status(err) != http.StatusNotFound {
		t.Fatalf("no transport choice abroad: %v", err)
	}
}

func TestTripAbroadKeepsTheTravellersOwnCosts(t *testing.T) {
	env := newEnvAbroad(nil)
	id, token := createTrip(t, env)
	cost := int64(500_000)
	d, err := env.uc.SaveItinerary(context.Background(), id, Caller{Token: token}, dto.SaveItineraryDto{Days: []dto.SaveDayDto{
		{Items: []dto.SaveItemDto{{Type: string(entity.ItemCustom), Title: "Cooking class", StartMin: 600, EndMin: 720, CostMinVnd: &cost}}}, {},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if got := d.Days[0].Items[0].Cost; got.PerPerson.Min != cost || !got.Exact || got.Total.Min != 4*cost {
		t.Fatalf("cost = %+v", got)
	}
}

func TestTripInVietnamStillHasItsEstimate(t *testing.T) {
	env := newEnv(nil)
	id, token := planned(t, env)
	d, err := env.uc.GetTrip(context.Background(), id, Caller{Token: token}, "vi")
	if err != nil || d.Cost == nil || d.Cost.Total.Min == 0 || d.Trip.Destination.Abroad || len(d.Transport.RideApps) == 0 {
		t.Fatalf("detail = %+v %v", d.Cost, err)
	}
}

func TestProposerIsToldTheCountry(t *testing.T) {
	proposer := &fakeProposer{answers: []func(itineraryout.ProposalRequest) ([]itineraryout.ProposedDay, error){}}
	env := newEnvAbroad(proposer)
	planned(t, env) // the proposal fails (no scripted answer) and the planner takes over
	if len(proposer.requests) == 0 || proposer.requests[0].Country != "TH" {
		t.Fatalf("requests = %+v", proposer.requests)
	}
}
