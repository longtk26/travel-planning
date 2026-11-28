package usecases

import (
	"context"

	transportin "github.com/longtk26/travel-planning/backend/app/modules/transport/ports/in"
)

// Fake transport catalog (Epic 3): HCMC → Đà Lạt by sleeper bus (to the bus station) or by air (to the airport).

const (
	routeBus    = "20000000-0000-0000-0000-000000000001"
	routeFlight = "20000000-0000-0000-0000-000000000002"
)

type fakeTransport struct{ guide transportin.Guide }

func newFakeTransport() *fakeTransport {
	station := &transportin.ArrivalPoint{ID: "ap-bus", Code: "bus-station", Kind: "bus_station", Name: "Bến xe Đà Lạt",
		Transfers: []transportin.Transfer{
			{Mode: "taxi", Minutes: 20, PriceMinVnd: 60_000, PriceMaxVnd: 80_000, PriceUnit: "per_vehicle"},
			{Mode: "walk", Minutes: 40, PriceUnit: "per_person"},
		}}
	airport := &transportin.ArrivalPoint{ID: "ap-air", Code: "dli", Kind: "airport", Name: "Sân bay Liên Khương",
		Transfers: []transportin.Transfer{{Mode: "shuttle_bus", Minutes: 45, PriceMinVnd: 50_000, PriceMaxVnd: 50_000, PriceUnit: "per_person"}}}
	return &fakeTransport{guide: transportin.Guide{
		Origin: "hcm", Origins: []string{"hcm"},
		Intercity: []transportin.IntercityOption{
			{ID: routeBus, Origin: "hcm", Mode: "sleeper_bus", DurationMin: 420, PriceMinVnd: 250_000, PriceMaxVnd: 350_000,
				ArrivalPoint: station, BoardingLeadMin: 20, Providers: []transportin.Provider{{Name: "Phương Trang"}}},
			{ID: routeFlight, Origin: "hcm", Mode: "flight", DurationMin: 55, PriceMinVnd: 600_000, PriceMaxVnd: 1_800_000,
				ArrivalPoint: airport, BoardingLeadMin: 90},
		},
		RideApps: []transportin.Provider{{Name: "Grab", Type: "ride_hailing"}},
		Taxis:    []transportin.Provider{},
	}}
}

func (f *fakeTransport) Guide(_ context.Context, _, origin, _ string) (transportin.Guide, error) {
	if origin != "hcm" {
		return transportin.Guide{Origin: origin, Origins: []string{"hcm"}}, nil
	}
	return f.guide, nil
}

func (f *fakeTransport) Local(context.Context, string) (transportin.ILocalModel, error) {
	return fakeLocal{}, nil
}

// fakeLocal: rides cost 10.000 ₫/km for one car; rented vehicles cost per day only.
type fakeLocal struct{}

func (fakeLocal) LegCost(mode string, _ int, meters int) (string, transportin.PriceRange, bool) {
	switch mode {
	case "ride_hailing", "taxi":
		c := int64(meters) * 10
		return "car_4", transportin.PriceRange{Min: c, Max: c}, true
	case "motorbike_rental":
		return "motorbike", transportin.PriceRange{}, true
	case "car_with_driver":
		return "car_7", transportin.PriceRange{}, true
	}
	return "", transportin.PriceRange{}, false
}

func (fakeLocal) Recommend(in transportin.TripInput) []transportin.LocalEstimate {
	return []transportin.LocalEstimate{
		{Mode: "motorbike_rental", Vehicle: "motorbike", Vehicles: 2, Total: transportin.PriceRange{Min: 400_000, Max: 700_000}, Recommended: in.Budget == "budget"},
		{Mode: "ride_hailing", Vehicle: "car_4", Vehicles: 1, Total: transportin.PriceRange{Min: 300_000, Max: 450_000}, Recommended: in.Budget != "budget"},
		{Mode: "car_with_driver", Vehicle: "car_7", Vehicles: 1, Total: transportin.PriceRange{Min: 2_200_000, Max: 3_200_000}},
	}
}

func (fakeLocal) TransferCost(t transportin.Transfer, party int) transportin.PriceRange {
	n := int64(party)
	if t.PriceUnit == "per_vehicle" {
		n = 1
	}
	return transportin.PriceRange{Min: t.PriceMinVnd * n, Max: t.PriceMaxVnd * n}
}
