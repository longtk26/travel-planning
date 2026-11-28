package usecases

import (
	"context"
	"net/http"
	"testing"

	"github.com/longtk26/travel-planning/backend/app/modules/itinerary/domain/entity"
	"github.com/longtk26/travel-planning/backend/app/modules/itinerary/domain/rules"
	"github.com/longtk26/travel-planning/backend/app/modules/itinerary/dto"
)

func withStays(env *testEnv) *fakeStays {
	f := &fakeStays{}
	env.uc.stays = f
	return f
}

func TestTripPageOffersTopStaysUntilOneIsChosen(t *testing.T) {
	env := newEnv(nil)
	withStays(env)
	id, token := planned(t, env)
	d, err := env.uc.GetTrip(context.Background(), id, Caller{Token: token}, "vi")
	if err != nil {
		t.Fatal(err)
	}
	if !d.Stay.Available || d.Stay.Selected != nil || len(d.Stay.Top) != 1 {
		t.Fatalf("stay info = %+v", d.Stay)
	}
}

func TestChosenStayPricesTheTripAndLocatesCheckIn(t *testing.T) {
	env := newEnv(nil)
	withStays(env)
	id, token := planned(t, env)
	ctx := context.Background()
	stay := stayHotel

	got, err := env.uc.SaveTripStay(ctx, id, Caller{Token: token}, dto.SaveStayDto{AccommodationID: &stay, RoomOption: "families"})
	if err != nil {
		t.Fatal(err)
	}
	if got.Selected == nil || got.Trip.Stay.RoomOption != "families" {
		t.Fatalf("saved = %+v", got.Trip.Stay)
	}
	if got.Trip.ItineraryVersion != 2 {
		t.Fatalf("a new stay re-times its days as a new version, got %d", got.Trip.ItineraryVersion)
	}
	d, err := env.uc.GetTrip(ctx, id, Caller{Token: token}, "vi")
	if err != nil {
		t.Fatal(err)
	}
	if line := costLine(d, rules.CostAccommodation); line.Total.Min != 850_000 || d.Cost.Rooms != 1 {
		t.Fatalf("accommodation = family room × 1 night, got %+v rooms %d", line, d.Cost.Rooms)
	}
	legToStay := false
	for _, day := range d.Days {
		for i, it := range day.Items {
			if it.Type != string(entity.ItemAccommodation) {
				continue
			}
			if it.Stay == nil || it.Stay.Name != "Hotel Fixture" || it.Location != nil {
				t.Fatalf("check-in shows the stay but never exposes its Google location: %+v", it)
			}
			if i > 0 && day.Items[i-1].TravelToNext != nil {
				legToStay = true
			}
		}
	}
	if !legToStay {
		t.Fatal("with a stay chosen, the move to check-in is a travel leg")
	}

	// Booked at a real price: the estimate follows it.
	paid := int64(1_200_000)
	if _, err := env.uc.SaveTripStay(ctx, id, Caller{Token: token}, dto.SaveStayDto{AccommodationID: &stay, Booked: true, ActualTotalVnd: &paid}); err != nil {
		t.Fatal(err)
	}
	d, _ = env.uc.GetTrip(ctx, id, Caller{Token: token}, "vi")
	if line := costLine(d, rules.CostAccommodation); line.Total.Min != paid || line.Total.Max != paid || !d.Stay.Booked {
		t.Fatalf("booked price = %+v", line)
	}

	// Regenerating with a stay places check-in at it in memory, but the stored itinerary never keeps the location.
	if _, err := env.uc.GenerateItinerary(ctx, id, Caller{Token: token}, dto.GenerateDto{}); err != nil {
		t.Fatal(err)
	}
	for _, day := range env.trips.items[id] {
		for _, it := range day.Items {
			if it.Type == entity.ItemAccommodation && it.Location != nil {
				t.Fatalf("stored check-in item carries Google coordinates: %+v", it)
			}
		}
	}
}

func TestSaveStayValidation(t *testing.T) {
	env := newEnv(nil)
	withStays(env)
	id, token := createTrip(t, env)
	ctx := context.Background()
	unknown, hotel := "30000000-0000-0000-0000-000000000099", stayHotel
	paid := int64(1)
	cases := []dto.SaveStayDto{
		{AccommodationID: &unknown},
		{AccommodationID: &hotel, RoomOption: "whole"},
		{Booked: true, ActualTotalVnd: &paid},
	}
	for i, c := range cases {
		if _, err := env.uc.SaveTripStay(ctx, id, Caller{Token: token}, c); status(err) != http.StatusBadRequest {
			t.Errorf("case %d: want 400, got %v", i, err)
		}
	}
	if _, err := env.uc.SaveTripStay(ctx, id, Caller{Token: token}, dto.SaveStayDto{}); err != nil {
		t.Fatalf("clearing the stay is allowed: %v", err)
	}
}
