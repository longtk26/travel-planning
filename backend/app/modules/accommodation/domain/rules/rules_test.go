package rules

import (
	"testing"

	"github.com/longtk26/travel-planning/backend/app/modules/accommodation/domain/entity"
)

func TestClassifyStay(t *testing.T) {
	cases := []struct {
		query   entity.StayType
		name    string
		primary string
		types   []string
		closed  bool
		want    entity.StayType
		ok      bool
	}{
		{entity.TypeHotel, "Dalat Palace", "hotel", nil, false, entity.TypeHotel, true},
		{entity.TypeHomestay, "Ở Mô Dalat Hostel", "bed_and_breakfast", nil, false, entity.TypeHostel, true},
		{entity.TypeHomestay, "X", "hostel", nil, false, entity.TypeHostel, true},
		{entity.TypeHotel, "X", "resort_hotel", nil, false, entity.TypeResort, true},
		{entity.TypeVilla, "X", "guest_house", nil, false, entity.TypeVilla, true}, // a villa listed as guest house stays a villa
		{entity.TypeHomestay, "X", "restaurant", []string{"restaurant", "lodging"}, false, "", false},
		{entity.TypeHomestay, "X", "", []string{"lodging", "point_of_interest"}, false, entity.TypeHomestay, true},
		{entity.TypeHomestay, "X", "", []string{"point_of_interest"}, false, "", false},
		{entity.TypeHotel, "X", "hotel", nil, true, "", false},
	}
	for _, c := range cases {
		got, ok := ClassifyStay(c.query, c.name, c.primary, c.types, c.closed)
		if got != c.want || ok != c.ok {
			t.Errorf("ClassifyStay(%s, %q) = %s %v, want %s %v", c.query, c.primary, got, ok, c.want, c.ok)
		}
	}
}

var center = entity.Area{Code: "center", Center: entity.GeoPoint{Lat: 11.94, Lng: 108.44}, RadiusKm: 1.5,
	Prices: map[entity.BudgetTier]entity.PriceRange{entity.TierMid: {Min: 700_000, Max: 1_400_000}}}
var lake = entity.Area{Code: "lake", Center: entity.GeoPoint{Lat: 11.90, Lng: 108.43}, RadiusKm: 3,
	Prices: map[entity.BudgetTier]entity.PriceRange{entity.TierMid: {Min: 900_000, Max: 1_800_000}}}

func TestAssignAndRankAreas(t *testing.T) {
	near := entity.GeoPoint{Lat: 11.945, Lng: 108.44}
	if got := AssignArea(&near, []entity.Area{center, lake}); got != "center" {
		t.Errorf("assigned %q", got)
	}
	far := entity.GeoPoint{Lat: 12.2, Lng: 108.7}
	if got := AssignArea(&far, []entity.Area{center, lake}); got != "" {
		t.Errorf("a far stay belongs to no area, got %q", got)
	}
	days := [][]entity.GeoPoint{{{Lat: 11.941, Lng: 108.441}, {Lat: 11.95, Lng: 108.45}}, {}, {{Lat: 11.938, Lng: 108.438}}}
	fits := RankAreas([]entity.Area{lake, center}, days)
	if len(fits) != 2 || fits[0].Code != "center" || fits[0].Rank != 1 || fits[0].KmPerDay >= fits[1].KmPerDay {
		t.Fatalf("fits = %+v", fits)
	}
	if RankAreas([]entity.Area{center}, [][]entity.GeoPoint{{}}) != nil {
		t.Error("no stops: no ranking")
	}
}

func TestRoomOptionsForGroups(t *testing.T) {
	price := func(u Unit) entity.PriceRange {
		return entity.PriceRange{Min: int64(500_000 * u.Factor), Max: int64(500_000 * u.Factor)}
	}
	opts := RoomOptions(entity.TypeHotel, 6, 2, price)
	if len(opts) != 2 || opts[0].Code != "doubles" || opts[0].Units != 3 {
		t.Fatalf("6 people in a hotel: %+v", opts)
	}
	// 3 doubles × 500k × 2 nights = 3.0M; 1 family (850k) + 1 double (500k) × 2 = 2.7M → mixed is cheaper.
	if opts[0].Total.Min != 3_000_000 || opts[1].Code != "mixed" || opts[1].Total.Min != 2_700_000 || !opts[1].Recommended {
		t.Fatalf("totals = %+v", opts)
	}
	if opts[1].PerPerson.Min != 450_000 {
		t.Fatalf("per person = %+v", opts[1].PerPerson)
	}
	villa := RoomOptions(entity.TypeVilla, 12, 1, price)
	if len(villa) != 1 || villa[0].Units != 2 || villa[0].Code != "whole" {
		t.Fatalf("12 people need two villas: %+v", villa)
	}
	hostel := RoomOptions(entity.TypeHostel, 3, 1, price)
	if hostel[0].Code != "dorm" || hostel[0].Units != 3 || hostel[1].Units != 2 {
		t.Fatalf("hostel = %+v", hostel)
	}
	if one := RoomOptions(entity.TypeHotel, 1, 0, price); len(one) != 1 || one[0].Total.Min != 500_000 {
		t.Fatalf("one person, day trip reference night: %+v", one)
	}
}

func TestPrices(t *testing.T) {
	base := BaseRoomPrice(nil, []entity.Area{center, lake}, entity.TierMid)
	if base.Min != 800_000 || base.Max != 1_600_000 {
		t.Errorf("destination average = %+v", base)
	}
	if p := BaseRoomPrice(nil, nil, entity.TierBudget); p != DefaultPrices[entity.TierBudget] {
		t.Errorf("default = %+v", p)
	}
	s := &entity.Stay{Type: entity.TypeResort}
	u := Units(entity.TypeResort)
	if p, curated := UnitPrice(s, u[0], u[0], center.Prices[entity.TierMid]); curated || p.Min != 1_260_000 {
		t.Errorf("resort double = %+v", p)
	}
	min, max := int64(600_000), int64(800_000)
	s.PriceMinVnd, s.PriceMaxVnd = &min, &max
	if p, curated := UnitPrice(s, u[1], u[0], center.Prices[entity.TierMid]); !curated || p.Min != 1_000_000 {
		t.Errorf("curated family room scaled from the curated double: %+v", p)
	}
	level := "PRICE_LEVEL_EXPENSIVE"
	if TierFromPriceLevel(&level) != entity.TierPremium || TierFromPriceLevel(nil) != "" {
		t.Error("price level mapping")
	}
}

func stay(id string, typ entity.StayType, rating float64, n int, area string) entity.Stay {
	return entity.Stay{ID: id, Type: typ, AreaCode: area, Snapshot: &entity.StaySnapshot{Rating: &rating, UserRatingCount: &n}}
}

func TestScorePrefersReviewsGroupFitAndArea(t *testing.T) {
	few, many := stay("few", entity.TypeHotel, 5.0, 3, ""), stay("many", entity.TypeHotel, 4.6, 2000, "")
	typical := []entity.Stay{few, many}
	for i, n := range []int{80, 150, 240, 400, 600} {
		typical = append(typical, stay(string(rune('a'+i)), entity.TypeHotel, 4.3, n, ""))
	}
	stats := ComputeStats(typical)
	fit := TripFit{PartySize: 2, Budget: entity.TierMid}
	if a, _ := Score(&few, "", stats, fit); a >= func() float64 { b, _ := Score(&many, "", stats, fit); return b }() {
		t.Error("5.0 with 3 reviews must not beat 4.6 with 2000")
	}
	villa, hostel := stay("v", entity.TypeVilla, 4.5, 200, ""), stay("h", entity.TypeHostel, 4.5, 200, "")
	group := TripFit{PartySize: 8, Budget: entity.TierMid}
	sv, reasons := Score(&villa, "", stats, group)
	sh, _ := Score(&hostel, "", stats, group)
	if sv <= sh || reasons[len(reasons)-1] != "fits_group" {
		t.Errorf("villa %v vs hostel %v for 8 people, reasons %v", sv, sh, reasons)
	}
	inBest, inOther := stay("a", entity.TypeHotel, 4.5, 200, "center"), stay("b", entity.TypeHotel, 4.5, 200, "lake")
	areaFit := TripFit{PartySize: 2, BestAreas: map[string]int{"center": 1, "lake": 2}}
	if a, _ := Score(&inBest, "", stats, areaFit); a <= func() float64 { b, _ := Score(&inOther, "", stats, areaFit); return b }() {
		t.Error("the best area must rank first")
	}
	premium, budget := stay("p", entity.TypeHotel, 4.5, 200, ""), stay("b", entity.TypeHotel, 4.5, 200, "")
	budgetTrip := TripFit{PartySize: 2, Budget: entity.TierBudget}
	sp, _ := Score(&premium, entity.TierPremium, stats, budgetTrip)
	sb, _ := Score(&budget, entity.TierBudget, stats, budgetTrip)
	if sp >= sb {
		t.Error("a premium hotel must rank below a budget one for a budget trip")
	}
}

func TestBookingURL(t *testing.T) {
	r := BookingRequest{Name: "Dalat Palace", Destination: "Đà Lạt", CheckIn: "2026-12-12", CheckOut: "2026-12-13", Adults: 4, Rooms: 2}
	link, aff, ok := BookingURL(ChannelBooking, r, Affiliates{BookingAID: "123"})
	if !ok || !aff || link != "https://www.booking.com/searchresults.html?aid=123&checkin=2026-12-12&checkout=2026-12-13&group_adults=4&no_rooms=2&ss=Dalat+Palace+%C4%90%C3%A0+L%E1%BA%A1t" {
		t.Errorf("booking = %s", link)
	}
	link, aff, _ = BookingURL(ChannelAgoda, BookingRequest{Name: "X", Adults: 2}, Affiliates{})
	if aff || link != "https://www.agoda.com/search?adults=2&rooms=1&textToSearch=X" {
		t.Errorf("agoda without dates = %s", link)
	}
	if _, _, ok := BookingURL("expedia", r, Affiliates{}); ok {
		t.Error("unknown channel")
	}
}

func TestUnratedVillaDoesNotBeatAWellReviewedHotel(t *testing.T) {
	hotel := stay("h", entity.TypeHotel, 4.9, 1044, "")
	villa := entity.Stay{ID: "v", Type: entity.TypeVilla, Snapshot: &entity.StaySnapshot{}}
	stats := RatingStats{C: 4.6, M: 60}
	group := TripFit{PartySize: 6, Budget: entity.TierMid}
	sh, _ := Score(&hotel, "", stats, group)
	sv, _ := Score(&villa, "", stats, group)
	if sv >= sh {
		t.Errorf("unrated villa %.2f must rank below a 4.9★ hotel with 1044 reviews %.2f", sv, sh)
	}
}
