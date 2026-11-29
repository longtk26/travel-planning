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
	if AreaAcceptable([]string{"country", "political"}) == nil || AreaAcceptable([]string{"locality"}) != nil {
		t.Fatal("the whole country is too broad; a town is fine")
	}
}

func TestContainingDestination(t *testing.T) {
	hanoi := entity.Destination{Slug: "ha-noi", Center: entity.GeoPoint{Lat: 21.0285, Lng: 105.8542}}
	hanoi.Bounds = BoundsAround(hanoi.Center, 10)
	halong := entity.Destination{Slug: "ha-long", Center: entity.GeoPoint{Lat: 20.95, Lng: 107.08}}
	halong.Bounds = BoundsAround(halong.Center, 15)
	if d := ContainingDestination([]entity.Destination{halong, hanoi}, entity.GeoPoint{Lat: 21.0288, Lng: 105.8525}); d == nil || d.Slug != "ha-noi" {
		t.Fatalf("Hồ Gươm is in Hà Nội: %+v", d)
	}
	if d := ContainingDestination([]entity.Destination{halong, hanoi}, entity.GeoPoint{Lat: 10.24, Lng: 106.37}); d != nil {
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
