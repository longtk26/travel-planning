package usecases

import (
	"context"

	"github.com/longtk26/travel-planning/backend/app/modules/transport/domain/entity"
	"github.com/longtk26/travel-planning/backend/app/modules/transport/domain/rules"
	transportin "github.com/longtk26/travel-planning/backend/app/modules/transport/ports/in"
)

// Local implements ITransportCatalog: the destination's local transport model for the itinerary module.
func (uc *TransportUseCases) Local(ctx context.Context, destinationID string) (transportin.ILocalModel, error) {
	data, err := uc.loadDestination(ctx, destinationID, false)
	if err != nil {
		return nil, err
	}
	return localModel{m: data.model()}, nil
}

// localModel adapts rules.LocalModel to the port's plain types.
type localModel struct{ m rules.LocalModel }

func (l localModel) LegCost(mode string, partySize, meters int) (string, transportin.PriceRange, bool) {
	f, cost, ok := l.m.LegCost(entity.LocalMode(mode), partySize, meters)
	return string(f.Option.Vehicle), transportin.PriceRange{Min: cost.Min, Max: cost.Max}, ok
}

func (l localModel) Recommend(in transportin.TripInput) []transportin.LocalEstimate {
	es := l.m.Recommend(rules.TripInput{
		PartySize: in.PartySize, Budget: in.Budget, Pace: in.Pace, Days: in.Days, Months: in.Months, DayLegsM: in.DayLegsM,
	})
	out := make([]transportin.LocalEstimate, 0, len(es))
	for _, e := range es {
		v := transportin.LocalEstimate{
			Mode: string(e.Mode), Vehicle: string(e.Fleet.Option.Vehicle), Vehicles: e.Fleet.Count,
			Total: transportin.PriceRange(e.Total), PerPerson: transportin.PriceRange(e.PerPerson),
			KmPerDay: e.KmPerDay, Rides: e.Rides, Estimated: e.Estimated, Recommended: e.Recommended,
			Reasons: nonNil(e.Reasons), Warnings: nonNil(e.Warnings), Requirements: nonNil(e.Requirements),
		}
		if e.PerDay != nil {
			pd := transportin.PriceRange(*e.PerDay)
			v.PerDay = &pd
		}
		out = append(out, v)
	}
	return out
}

func (l localModel) TransferCost(t transportin.Transfer, partySize int) transportin.PriceRange {
	c := rules.TransferCost(entity.Transfer{
		Mode: entity.TransferMode(t.Mode), PriceMinVnd: t.PriceMinVnd, PriceMaxVnd: t.PriceMaxVnd, PriceUnit: entity.PriceUnit(t.PriceUnit),
	}, partySize)
	return transportin.PriceRange(c)
}
