package usecases

import (
	"context"
	"slices"

	"github.com/longtk26/travel-planning/backend/app/modules/itinerary/domain/entity"
	"github.com/longtk26/travel-planning/backend/app/modules/itinerary/domain/rules"
	"github.com/longtk26/travel-planning/backend/app/modules/itinerary/dto"
	transportin "github.com/longtk26/travel-planning/backend/app/modules/transport/ports/in"
)

const maxBlockMin = 360

// resolvedTransport is the trip's choice looked up in the guide of its origin. A route that no longer exists (or
// belongs to another origin) resolves to nil and is treated as not chosen.
type resolvedTransport struct {
	outbound, ret         *transportin.IntercityOption
	outDepart, retDepart  int
	outPoint, retPoint    *transportin.ArrivalPoint
	outTransfer, retTrans *transportin.Transfer
}

func resolveTransport(choice entity.TransportChoice, g *transportin.Guide) resolvedTransport {
	var rt resolvedTransport
	if g == nil {
		return rt
	}
	if choice.OutboundRouteID != nil && choice.OutboundDepartMin != nil {
		if o, ok := g.Route(*choice.OutboundRouteID); ok {
			rt.outbound, rt.outDepart, rt.outPoint = &o, *choice.OutboundDepartMin, o.ArrivalPoint
			rt.outTransfer = pickTransfer(o.ArrivalPoint, choice.ArrivalTransfer)
		}
	}
	if choice.ReturnRouteID != nil && choice.ReturnDepartMin != nil {
		if r, ok := g.Route(*choice.ReturnRouteID); ok {
			rt.ret, rt.retDepart, rt.retPoint = &r, *choice.ReturnDepartMin, r.ArrivalPoint
			mode := choice.ArrivalTransfer
			if rt.outTransfer != nil {
				mode = rt.outTransfer.Mode
			}
			rt.retTrans = pickTransfer(r.ArrivalPoint, mode)
		}
	}
	return rt
}

// pickTransfer returns the transfer of that mode at the point, else the point's default (first).
func pickTransfer(p *transportin.ArrivalPoint, mode string) *transportin.Transfer {
	if p == nil || len(p.Transfers) == 0 {
		return nil
	}
	i := slices.IndexFunc(p.Transfers, func(t transportin.Transfer) bool { return t.Mode == mode })
	t := p.Transfers[max(i, 0)]
	return &t
}

// blocks: the arrival item covers the transfer to town; the departure item the transfer back plus boarding.
func (rt resolvedTransport) blocks() (arrive, depart int) {
	arrive, depart = rules.ArriveBlockMin, rules.DepartBlockMin
	if rt.outTransfer != nil {
		arrive = min(max(arrive, rt.outTransfer.Minutes), maxBlockMin)
	}
	if rt.ret != nil {
		need := rt.ret.BoardingLeadMin
		if rt.retTrans != nil {
			need += rt.retTrans.Minutes
		}
		depart = min(max(depart, need), maxBlockMin)
	}
	return arrive, depart
}

// intercityCost is the group total of the chosen intercity trips (nil when none is chosen).
func (rt resolvedTransport) intercityCost(party int) *rules.PriceRange {
	if rt.outbound == nil && rt.ret == nil {
		return nil
	}
	n := int64(max(party, 1))
	var total rules.PriceRange
	for _, o := range []*transportin.IntercityOption{rt.outbound, rt.ret} {
		if o != nil {
			total.Min += o.PriceMinVnd * n
			total.Max += o.PriceMaxVnd * n
		}
	}
	return &total
}

func (rt resolvedTransport) transferCost(local transportin.ILocalModel, party int) rules.PriceRange {
	var total rules.PriceRange
	if local == nil {
		return total
	}
	for _, t := range []*transportin.Transfer{rt.outTransfer, rt.retTrans} {
		if t != nil {
			c := local.TransferCost(*t, party)
			total.Min += c.Min
			total.Max += c.Max
		}
	}
	return total
}

// itemTransport details an arrival/departure item.
func (rt resolvedTransport) itemTransport(kind string) *dto.ItemTransportDto {
	var o *transportin.IntercityOption
	var depart int
	var point *transportin.ArrivalPoint
	var transfer *transportin.Transfer
	switch kind {
	case entity.KindArrive:
		o, depart, point, transfer = rt.outbound, rt.outDepart, rt.outPoint, rt.outTransfer
	case entity.KindDepart:
		o, depart, point, transfer = rt.ret, rt.retDepart, rt.retPoint, rt.retTrans
	}
	if o == nil {
		return nil
	}
	arrive, offset := (depart+o.DurationMin)%rules.MinutesPerDay, (depart+o.DurationMin)/rules.MinutesPerDay
	out := &dto.ItemTransportDto{
		Mode: o.Mode, Title: o.Title, Providers: []string{}, DepartTime: rules.FormatHHMM(depart),
		ArriveTime: rules.FormatHHMM(arrive), DayOffset: offset, Transfer: transfer, BoardingLeadMin: o.BoardingLeadMin,
	}
	for _, p := range o.Providers {
		out.Providers = append(out.Providers, p.Name)
	}
	if point != nil {
		out.Point = &dto.ArrivalPointRefDto{Name: point.Name, Kind: point.Kind}
	}
	return out
}

// guide loads the transport guide for the trip's origin; a failure only hides transport details, so it is logged.
func (uc *ItineraryUseCases) guide(ctx context.Context, trip *entity.Trip, lang string) *transportin.Guide {
	if uc.transport == nil {
		return nil
	}
	g, err := uc.transport.Guide(ctx, trip.DestinationID, string(trip.OriginCity), lang)
	if err != nil {
		uc.logger.Warn().Err(err).Str("trip", trip.ID).Msg("transport guide unavailable")
		return nil
	}
	return &g
}

// tripMonths lists the calendar months the trip covers (rainy-season warnings).
func tripMonths(trip *entity.Trip) []int {
	var out []int
	for d := range trip.Days {
		m := int(trip.DayDate(d).Month())
		if !slices.Contains(out, m) {
			out = append(out, m)
		}
	}
	return out
}

// dayLegs is the road distance of every ridden (not walked) move between located stops, per day.
func dayLegs(days []entity.Day, places map[string]*entity.PlaceFacts, travel rules.TravelFunc) [][]int {
	out := make([][]int, len(days))
	for d, day := range days {
		out[d] = []int{}
		for i := 0; i+1 < len(day.Items); i++ {
			from := rules.ItemLocation(&day.Items[i], places)
			to := rules.ItemLocation(&day.Items[i+1], places)
			if from == nil || to == nil {
				continue
			}
			if leg := travel(*from, *to); leg.Mode != rules.ModeWalk && leg.DistanceM >= 50 {
				out[d] = append(out[d], leg.DistanceM)
			}
		}
	}
	return out
}

// recommendLocal estimates every local mode with the itinerary's distances (none yet = guessed from the pace).
func (pc *planningContext) recommendLocal(days []entity.Day) []transportin.LocalEstimate {
	if pc.local == nil {
		return []transportin.LocalEstimate{}
	}
	in := transportin.TripInput{
		PartySize: pc.trip.PartySize, Budget: string(pc.trip.BudgetLevel), Pace: string(pc.trip.Pace),
		Days: pc.trip.Days, Months: tripMonths(pc.trip),
	}
	if hasItems(days) {
		in.DayLegsM = dayLegs(days, pc.places, pc.travel)
	}
	return pc.local.Recommend(in)
}

func hasItems(days []entity.Day) bool {
	return slices.ContainsFunc(days, func(d entity.Day) bool { return len(d.Items) > 0 })
}

func estimateFor(es []transportin.LocalEstimate, mode string) *transportin.LocalEstimate {
	for i := range es {
		if es[i].Mode == mode {
			e := es[i]
			return &e
		}
	}
	return nil
}

func transportChoiceDto(trip *entity.Trip, effective string) dto.TransportChoiceDto {
	c := trip.Transport
	out := dto.TransportChoiceDto{
		OutboundRouteID: c.OutboundRouteID, ReturnRouteID: c.ReturnRouteID, ArrivalTransfer: c.ArrivalTransfer,
		LocalMode: c.LocalMode, EffectiveLocalMode: effective,
		ArriveBlockMin: blockOr(trip.ArriveBlockMin, rules.ArriveBlockMin), DepartBlockMin: blockOr(trip.DepartBlockMin, rules.DepartBlockMin),
	}
	if c.OutboundDepartMin != nil {
		s := rules.FormatHHMM(*c.OutboundDepartMin)
		out.OutboundDepartTime = &s
	}
	if c.ReturnDepartMin != nil {
		s := rules.FormatHHMM(*c.ReturnDepartMin)
		out.ReturnDepartTime = &s
	}
	return out
}

func blockOr(v, fallback int) int {
	if v > 0 {
		return v
	}
	return fallback
}
