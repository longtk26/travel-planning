package rules

import (
	"testing"

	"github.com/longtk26/travel-planning/backend/app/modules/discovery/domain/entity"
)

func TestLookupKey(t *testing.T) {
	a, _ := LookupKey("  Bến Tre ")
	b, _ := LookupKey("ben tre")
	if a != "bentre" || a != b {
		t.Fatalf("keys %q %q", a, b)
	}
	if _, err := LookupKey("đ"); err == nil {
		t.Fatal("one letter is too short")
	}
}

func TestAreaRadiusAndBreadth(t *testing.T) {
	town := entity.GeoBounds{Low: entity.GeoPoint{Lat: 10.19, Lng: 106.31}, High: entity.GeoPoint{Lat: 10.30, Lng: 106.42}}
	if r := AreaRadiusKm(town); r < 8 || r > 9 { // ~17 km diagonal
		t.Fatalf("town radius %v", r)
	}
	landmark := entity.GeoBounds{Low: entity.GeoPoint{Lat: 21.028, Lng: 105.851}, High: entity.GeoPoint{Lat: 21.030, Lng: 105.853}}
	if r := AreaRadiusKm(landmark); r != MinRequestedRadiusKm {
		t.Fatalf("landmark radius %v", r)
	}
	province := entity.GeoBounds{Low: entity.GeoPoint{Lat: 9.8, Lng: 106.0}, High: entity.GeoPoint{Lat: 10.5, Lng: 106.9}}
	if r := AreaRadiusKm(province); r != MaxRequestedRadiusKm {
		t.Fatalf("province radius %v", r)
	}
}

func TestContainingDestination(t *testing.T) {
	hanoi := entity.Destination{Slug: "ha-noi", Center: entity.GeoPoint{Lat: 21.0285, Lng: 105.8542}}
	hanoi.Bounds = BoundsAround(hanoi.Center, 10)
	halong := entity.Destination{Slug: "ha-long", Center: entity.GeoPoint{Lat: 20.95, Lng: 107.08}}
	halong.Bounds = BoundsAround(halong.Center, 15)
	if d := ContainingDestination([]entity.Destination{halong, hanoi}, entity.GeoPoint{Lat: 21.0288, Lng: 105.8525}, "VN"); d == nil || d.Slug != "ha-noi" {
		t.Fatalf("Hồ Gươm is in Hà Nội: %+v", d)
	}
	if d := ContainingDestination([]entity.Destination{halong, hanoi}, entity.GeoPoint{Lat: 10.24, Lng: 106.37}, "VN"); d != nil {
		t.Fatalf("Bến Tre is new: %+v", d)
	}
}

func TestUniqueSlug(t *testing.T) {
	taken := map[string]bool{"ben-tre": true, "ben-tre-2": true}
	if s := UniqueSlug("ben-tre", func(s string) bool { return taken[s] }); s != "ben-tre-3" {
		t.Fatalf("slug %q", s)
	}
	if s := UniqueSlug("", func(string) bool { return false }); s != "diem-den" {
		t.Fatalf("empty base %q", s)
	}
}

func box(lowLat, lowLng, highLat, highLng float64) entity.GeoBounds {
	return entity.GeoBounds{Low: entity.GeoPoint{Lat: lowLat, Lng: lowLng}, High: entity.GeoPoint{Lat: highLat, Lng: highLng}}
}

func TestAreaAcceptable(t *testing.T) {
	tests := []struct {
		name string
		area entity.GeocodedArea
		ok   bool
	}{
		{"town", entity.GeocodedArea{Types: []string{"locality"}, CountryCode: "VN"}, true},
		{"Vietnam", entity.GeocodedArea{Types: []string{"country", "political"}, CountryCode: "VN"}, false},
		{"large Vietnamese province", entity.GeocodedArea{Types: []string{"administrative_area_level_1"}, CountryCode: "VN", Viewport: box(8, 108, 13, 114)}, true},
		{"Thailand", entity.GeocodedArea{Types: []string{"country"}, CountryCode: "TH", Viewport: box(5.6, 97.3, 20.5, 105.6)}, false},
		{"country without a viewport", entity.GeocodedArea{Types: []string{"country"}, CountryCode: "TH"}, false},
		{"Singapore is a country one can plan a trip in", entity.GeocodedArea{Types: []string{"country", "political"}, CountryCode: "SG", Viewport: box(1.1496, 103.594, 1.4784, 104.0945)}, true},
		{"Bangkok", entity.GeocodedArea{Types: []string{"locality"}, CountryCode: "TH", Viewport: box(13.49, 100.33, 13.96, 100.94)}, true},
		{"Bali", entity.GeocodedArea{Types: []string{"administrative_area_level_1"}, CountryCode: "ID", Viewport: box(-8.85, 114.43, -8.06, 115.71)}, true},
		{"California", entity.GeocodedArea{Types: []string{"administrative_area_level_1"}, CountryCode: "US", Viewport: box(32.5, -124.5, 42, -114.1)}, false},
		{"Europe", entity.GeocodedArea{Types: []string{"continent"}}, false},
	}
	for _, tt := range tests {
		if err := AreaAcceptable(&tt.area); (err == nil) != tt.ok {
			t.Errorf("%s: %v", tt.name, err)
		}
	}
}

func TestLookupKeyKeepsOtherScripts(t *testing.T) {
	tokyo, err := LookupKey(" 東京 ")
	if err != nil || MatchesNames(tokyo) {
		t.Fatalf("key %q %v", tokyo, err)
	}
	tower, _ := LookupKey("東京 Tower")
	plain, _ := LookupKey("tower")
	if tower == plain || tower == tokyo {
		t.Fatalf("different searches share a key: %q %q %q", tokyo, tower, plain)
	}
	if k, _ := LookupKey("København"); MatchesNames(k) {
		t.Fatalf("ø is not spelled in a-z: %q", k)
	}
	if k, err := LookupKey("São Paulo"); err != nil || k != "saopaulo" || !MatchesNames(k) {
		t.Fatalf("key %q %v", k, err)
	}
	if _, err := LookupKey("京"); err == nil {
		t.Fatal("one letter is too short")
	}
}

func TestNameMatchesAbroadNeedTheWholeName(t *testing.T) {
	ny := &entity.Destination{Origin: entity.OriginRequested, CountryCode: "US", SearchKey: "newyork|newyork|newyork"}
	if NameMatches(ny, "york") || !NameMatches(ny, "newyork") {
		t.Fatal("York is not New York")
	}
	benTre := &entity.Destination{Origin: entity.OriginRequested, CountryCode: "VN", SearchKey: "bentre|bentre|bentre"}
	if !NameMatches(benTre, "tre") || !NameMatches(&entity.Destination{SearchKey: "dalat"}, "lat") {
		t.Fatal("Vietnamese destinations match by part of the name")
	}
}

func TestContainingDestinationStaysInItsCountry(t *testing.T) {
	sg := entity.Destination{Slug: "singapore", CountryCode: "SG", Center: entity.GeoPoint{Lat: 1.3521, Lng: 103.8198}}
	sg.Bounds = BoundsAround(sg.Center, 25)
	johor := entity.GeoPoint{Lat: 1.4927, Lng: 103.7414}
	if d := ContainingDestination([]entity.Destination{sg}, johor, "MY"); d != nil {
		t.Fatalf("Johor Bahru is not in Singapore: %+v", d)
	}
	if d := ContainingDestination([]entity.Destination{sg}, entity.GeoPoint{Lat: 1.2834, Lng: 103.8607}, "SG"); d == nil {
		t.Fatal("Marina Bay is in Singapore")
	}
	if d := ContainingDestination([]entity.Destination{sg}, johor, ""); d == nil {
		t.Fatal("an unknown country does not exclude a match")
	}
}

func TestBoundsAcrossThe180thMeridian(t *testing.T) {
	taveuni := entity.GeoPoint{Lat: -16.85, Lng: 179.97}
	d := &entity.Destination{Slug: "taveuni", SlugEn: "taveuni", Name: entity.LocalizedText{Vi: "Taveuni"}, Status: entity.DestinationPublished,
		Bounds: BoundsAround(taveuni, 25)}
	if d.Bounds.Low.Lng <= d.Bounds.High.Lng || d.Bounds.High.Lng < -180 || d.Bounds.Low.Lng > 180 {
		t.Fatalf("longitudes must be inverted and in range: %+v", d.Bounds)
	}
	if err := ValidateDestination(d); err != nil {
		t.Fatal(err)
	}
	if !Contains(d.Bounds, taveuni) || !Contains(d.Bounds, entity.GeoPoint{Lat: -16.85, Lng: -179.95}) || Contains(d.Bounds, entity.GeoPoint{Lat: -16.85, Lng: 0}) {
		t.Fatal("Contains must follow the inverted range")
	}
	if b := BoundsAround(entity.GeoPoint{Lat: -90, Lng: 0}, 25); b.Low.Lat < -90 {
		t.Fatalf("latitude out of range: %+v", b)
	}
}

func TestDiscoveryQueryText(t *testing.T) {
	q := DiscoveryQueries[0]
	if got := q.Text(&entity.Destination{CountryCode: "VN", Name: entity.LocalizedText{Vi: "Đà Lạt"}}); got != q.Query+" ở Đà Lạt" {
		t.Fatalf("Vietnam: %q", got)
	}
	for _, q := range DiscoveryQueries {
		if got := q.Text(&entity.Destination{CountryCode: "GB", Name: entity.LocalizedText{Vi: "Luân Đôn"}}); got == "" || got != q.QueryEn {
			t.Fatalf("abroad: %q", got)
		}
	}
}
