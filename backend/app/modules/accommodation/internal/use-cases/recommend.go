package usecases

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"slices"
	"strconv"

	"github.com/longtk26/travel-planning/backend/app/modules/accommodation/domain"
	"github.com/longtk26/travel-planning/backend/app/modules/accommodation/domain/entity"
	"github.com/longtk26/travel-planning/backend/app/modules/accommodation/domain/rules"
	"github.com/longtk26/travel-planning/backend/app/modules/accommodation/dto"
	stayin "github.com/longtk26/travel-planning/backend/app/modules/accommodation/ports/in"
	"github.com/longtk26/travel-planning/backend/pkg/exceptions"
	"github.com/longtk26/travel-planning/backend/pkg/vnphone"
)

const (
	defaultCheckInMin  = 14 * 60
	defaultCheckOutMin = 12 * 60
	topRecommended     = 3
)

// GetDestinationStays is the public "where to stay" page (E4-S1/S2 without a trip).
func (uc *AccommodationUseCases) GetDestinationStays(ctx context.Context, slug string, q dto.StayQueryDto) (stayin.DestinationStays, error) {
	d, err := uc.destinationBySlug(ctx, slug)
	if err != nil {
		return stayin.DestinationStays{}, err
	}
	lang := normLang(q.Lang)
	rec, err := uc.Recommend(ctx, d.ID, stayin.TripQuery{
		PartySize: max(q.Party, 2), Nights: 1, Budget: q.Budget, Area: q.Area, Type: q.Type, Limit: 30, Lang: lang,
	})
	if err != nil {
		return stayin.DestinationStays{}, exceptions.ErrInternalServerError("Failed to load stays", err)
	}
	return stayin.DestinationStays{
		Destination:    stayin.DestinationRef{ID: d.ID, Slug: d.Slug, SlugEn: d.SlugEn, Name: destinationName(d, lang)},
		Recommendation: rec,
	}, nil
}

func budgetTier(s string) entity.BudgetTier {
	switch entity.BudgetTier(s) {
	case entity.TierBudget, entity.TierPremium:
		return entity.BudgetTier(s)
	}
	return entity.TierMid
}

func toPoints(days [][]stayin.GeoPoint) [][]entity.GeoPoint {
	out := make([][]entity.GeoPoint, len(days))
	for d, day := range days {
		for _, p := range day {
			out[d] = append(out[d], entity.GeoPoint{Lat: p.Lat, Lng: p.Lng})
		}
	}
	return out
}

// Recommend implements IStayCatalog: stays ranked by weighted rating and fit to the trip, priced for its party and
// nights; the top 3 are flagged (E4-S2), areas ranked by travel to the itinerary's stops (E4-S1).
func (uc *AccommodationUseCases) Recommend(ctx context.Context, destinationID string, q stayin.TripQuery) (stayin.Recommendation, error) {
	areas, err := uc.areas.ListByDestination(ctx, destinationID)
	if err != nil {
		return stayin.Recommendation{}, err
	}
	stays, err := uc.stays.ListVisible(ctx, destinationID, uc.now())
	if err != nil {
		return stayin.Recommendation{}, err
	}
	lang, tier, party := normLang(q.Lang), budgetTier(q.Budget), max(q.PartySize, 1)
	days := toPoints(q.DayStops)
	fits := rules.RankAreas(areas, days)
	best := map[string]int{}
	for _, f := range fits {
		best[f.Code] = f.Rank
	}
	stats := rules.ComputeStats(stays)
	fit := rules.TripFit{PartySize: party, Budget: tier, BestAreas: best, Centroid: rules.Centroid(days)}

	type scored struct {
		view  stayin.Stay
		score float64
	}
	var list []scored
	counts := map[string]int{}
	google := false
	for i := range stays {
		s := &stays[i]
		s.AreaCode = rules.AssignArea(s.Location(), areas)
		counts[s.AreaCode]++
		if (q.Area != "" && s.AreaCode != q.Area) || (q.Type != "" && string(s.Type) != q.Type) {
			continue
		}
		own := rules.TierFromPriceLevel(priceLevel(s))
		score, reasons := rules.Score(s, own, stats, fit)
		view := uc.stayView(s, areas, q, lang)
		view.Reasons = nonNil(reasons)
		list = append(list, scored{view: view, score: score})
		google = google || s.Source == entity.SourceGoogle
	}
	slices.SortStableFunc(list, func(a, b scored) int {
		switch {
		case a.score > b.score:
			return -1
		case a.score < b.score:
			return 1
		}
		return 0
	})

	out := stayin.Recommendation{
		Areas: make([]stayin.Area, 0, len(areas)), Stays: []stayin.Stay{}, Total: len(list),
		Nights: q.Nights, PartySize: party, Budget: string(tier),
	}
	for i := range list {
		if q.Limit > 0 && i >= q.Limit {
			break
		}
		list[i].view.Recommended = i < topRecommended
		out.Stays = append(out.Stays, list[i].view)
	}
	for _, a := range areas {
		v := stayin.Area{
			Code: a.Code, Name: a.Name.In(lang), Description: a.Description.In(lang),
			Center: stayin.GeoPoint{Lat: a.Center.Lat, Lng: a.Center.Lng}, RadiusKm: a.RadiusKm,
			Pros: nonNil(a.Pros), Cons: nonNil(a.Cons), Types: []string{},
			Price: stayin.PriceRange(rules.BaseRoomPrice(&a, areas, tier)), StayCount: counts[a.Code],
		}
		for _, t := range a.Types {
			v.Types = append(v.Types, string(t))
		}
		for _, f := range fits {
			if f.Code == a.Code {
				km := f.KmPerDay
				v.KmPerDay, v.Rank, v.Recommended = &km, f.Rank, f.Rank == 1
			}
		}
		out.Areas = append(out.Areas, v)
	}
	if fits != nil {
		slices.SortStableFunc(out.Areas, func(a, b stayin.Area) int { return a.Rank - b.Rank })
	}
	if google {
		out.Attribution = &stayin.Attribution{Provider: "Google Maps", Required: true}
	}
	return out, nil
}

// Find implements IStayCatalog.
func (uc *AccommodationUseCases) Find(ctx context.Context, destinationID, stayID string, q stayin.TripQuery) (stayin.Stay, error) {
	s, err := uc.stays.FindVisible(ctx, stayID, uc.now())
	if errors.Is(err, domain.ErrNotFound) || (err == nil && s.DestinationID != destinationID) {
		return stayin.Stay{}, stayin.ErrStayNotFound
	}
	if err != nil {
		return stayin.Stay{}, err
	}
	areas, err := uc.areas.ListByDestination(ctx, destinationID)
	if err != nil {
		return stayin.Stay{}, err
	}
	s.AreaCode = rules.AssignArea(s.Location(), areas)
	return uc.stayView(s, areas, q, normLang(q.Lang)), nil
}

func priceLevel(s *entity.Stay) *string {
	if s.Snapshot != nil {
		return s.Snapshot.PriceLevel
	}
	return nil
}

// stayView prices a stay for the query: the stay's own price tier when Google knows it, else the trip's budget.
func (uc *AccommodationUseCases) stayView(s *entity.Stay, areas []entity.Area, q stayin.TripQuery, lang string) stayin.Stay {
	tier := rules.TierFromPriceLevel(priceLevel(s))
	if tier == "" {
		tier = budgetTier(q.Budget)
	}
	var area *entity.Area
	for i := range areas {
		if areas[i].Code == s.AreaCode {
			area = &areas[i]
		}
	}
	base := rules.BaseRoomPrice(area, areas, tier)
	units := rules.Units(s.Type)
	usual := units[0]
	perNight, curated := rules.UnitPrice(s, usual, usual, base)
	options := rules.RoomOptions(s.Type, q.PartySize, q.Nights, func(u rules.Unit) entity.PriceRange {
		p, _ := rules.UnitPrice(s, u, usual, base)
		return p
	})

	rating, count := s.Rating()
	v := stayin.Stay{
		ID: s.ID, Type: string(s.Type), Source: string(s.Source), Name: s.DisplayName(),
		Rating: rating, RatingCount: count, Phone: s.ContactPhone(), Website: s.Website,
		PricePerNight: stayin.PriceRange(perNight), UnitKind: usual.Kind, PriceEstimated: !curated, PriceTier: string(tier),
		RoomOptions: make([]stayin.RoomOption, 0, len(options)), Amenities: nonNil(s.Amenities),
		CheckInMin: defaultCheckInMin, CheckOutMin: defaultCheckOutMin, Reasons: []string{},
	}
	if s.CheckInMin != nil {
		v.CheckInMin = *s.CheckInMin
	}
	if s.CheckOutMin != nil {
		v.CheckOutMin = *s.CheckOutMin
	}
	v.CheckIn, v.CheckOut = hhmm(v.CheckInMin), hhmm(v.CheckOutMin)
	if sn := s.Snapshot; sn != nil {
		v.Address, v.MapsURL = sn.Address, sn.MapsURI
		if v.Website == "" {
			v.Website = sn.Website
		}
		if sn.Location != nil {
			v.Location = &stayin.GeoPoint{Lat: sn.Location.Lat, Lng: sn.Location.Lng}
		}
	}
	if area != nil {
		v.Area = &stayin.AreaRef{Code: area.Code, Name: area.Name.In(lang)}
	}
	v.Dial = vnphone.Dial(v.Phone)
	v.ZaloURL = vnphone.ZaloURL(s.Zalo, v.Phone)

	rooms := 1
	for _, o := range options {
		ro := stayin.RoomOption{Code: o.Code, Units: o.Units, PerNight: stayin.PriceRange(o.PerNight), Total: stayin.PriceRange(o.Total),
			PerPerson: stayin.PriceRange(o.PerPerson), Recommended: o.Recommended, Parts: make([]stayin.RoomPart, 0, len(o.Parts))}
		for _, p := range o.Parts {
			ro.Parts = append(ro.Parts, stayin.RoomPart{Kind: p.Kind, Units: p.Units, Price: stayin.PriceRange(p.Price)})
		}
		if o.Recommended {
			rooms = o.Units
		}
		v.RoomOptions = append(v.RoomOptions, ro)
	}
	for _, ch := range rules.Channels {
		qs := url.Values{"channel": {ch}, "adults": {strconv.Itoa(max(q.PartySize, 1))}, "rooms": {strconv.Itoa(rooms)}, "lang": {lang}}
		if q.CheckIn != "" && q.CheckOut != "" {
			qs.Set("checkin", q.CheckIn)
			qs.Set("checkout", q.CheckOut)
		}
		if q.TripID != "" {
			qs.Set("trip", q.TripID)
		}
		v.Booking = append(v.Booking, stayin.BookingLink{Channel: ch, URL: fmt.Sprintf("/api/v1/stays/%s/book?%s", s.ID, qs.Encode())})
	}
	return v
}

func hhmm(m int) string { return fmt.Sprintf("%02d:%02d", m/60, m%60) }

func nonNil[T any](s []T) []T {
	if s == nil {
		return []T{}
	}
	return s
}
