package usecases

import (
	"context"

	stayin "github.com/longtk26/travel-planning/backend/app/modules/accommodation/ports/in"
)

// Fake stay catalog (Epic 4): one hotel near the fixture places, priced 500k a double room per night.

const stayHotel = "30000000-0000-0000-0000-000000000001"

type fakeStays struct{ recommendCalls int }

func (f *fakeStays) hotel(q stayin.TripQuery) stayin.Stay {
	nights := int64(max(q.Nights, 1))
	rooms := int64((q.PartySize + 1) / 2)
	return stayin.Stay{
		ID: stayHotel, Type: "hotel", Name: "Hotel Fixture", PricePerNight: stayin.PriceRange{Min: 500_000, Max: 500_000},
		Location: &stayin.GeoPoint{Lat: 11.945, Lng: 108.445},
		RoomOptions: []stayin.RoomOption{
			{Code: "doubles", Units: int(rooms), Total: stayin.PriceRange{Min: 500_000 * rooms * nights, Max: 500_000 * rooms * nights}, Recommended: true},
			{Code: "families", Units: 1, Total: stayin.PriceRange{Min: 850_000 * nights, Max: 850_000 * nights}},
		},
		CheckIn: "14:00", CheckOut: "12:00",
	}
}

func (f *fakeStays) Recommend(_ context.Context, _ string, q stayin.TripQuery) (stayin.Recommendation, error) {
	f.recommendCalls++
	s := f.hotel(q)
	s.Recommended = true
	return stayin.Recommendation{Stays: []stayin.Stay{s}, Total: 1, Nights: q.Nights, PartySize: q.PartySize}, nil
}

func (f *fakeStays) Find(_ context.Context, _, id string, q stayin.TripQuery) (stayin.Stay, error) {
	if id != stayHotel {
		return stayin.Stay{}, stayin.ErrStayNotFound
	}
	return f.hotel(q), nil
}
