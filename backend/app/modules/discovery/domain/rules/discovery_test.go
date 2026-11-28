package rules

import (
	"math"
	"reflect"
	"testing"

	"github.com/longtk26/travel-planning/backend/app/modules/discovery/domain/entity"
)

func TestClassifyPlace(t *testing.T) {
	tests := []struct {
		name        string
		primaryType string
		types       []string
		fallback    entity.PlaceCategory
		want        entity.PlaceCategory
		skip        bool
	}{
		{"google type wins over query", "coffee_shop", nil, entity.CategoryAttraction, entity.CategoryCafe, false},
		{"cuisine restaurants are food", "vietnamese_restaurant", nil, entity.CategoryNightlife, entity.CategoryFood, false},
		{"beach is nature", "beach", nil, entity.CategoryViewpoint, entity.CategoryNature, false},
		{"hotels are skipped", "hotel", []string{"lodging"}, entity.CategoryFood, "", true},
		{"untyped lodging is skipped", "", []string{"lodging", "point_of_interest"}, entity.CategoryNature, "", true},
		{"unknown type uses query category", "point_of_interest", nil, entity.CategoryViewpoint, entity.CategoryViewpoint, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, skip := ClassifyPlace(tt.primaryType, tt.types, tt.fallback)
			if got != tt.want || skip != tt.skip {
				t.Fatalf("got (%q, %v), want (%q, %v)", got, skip, tt.want, tt.skip)
			}
		})
	}
}

func TestDefaultTagsAlwaysHasOneTagAndAddsTypeTags(t *testing.T) {
	got := DefaultTags(entity.CategoryAttraction, []string{"museum", "tourist_attraction", "museum"})
	if want := []string{"check-in", "culture"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for _, c := range entity.AllCategories {
		if len(DefaultTags(c, nil)) == 0 || DefaultDurationMin(c) <= 0 {
			t.Errorf("category %s needs a default tag and duration", c)
		}
	}
}

func TestDiversifyTopCapsEachCategory(t *testing.T) {
	var sorted []entity.Place
	for i := 0; i < 6; i++ {
		sorted = append(sorted, entity.Place{ID: "cafe", Category: entity.CategoryCafe})
	}
	sorted = append(sorted, entity.Place{ID: "museum", Category: entity.CategoryAttraction}, entity.Place{ID: "beach", Category: entity.CategoryNature})

	got := DiversifyTop(sorted, 5, 2)
	ids := []string{}
	for _, p := range got {
		ids = append(ids, p.ID)
	}
	// Round-robin in traveller priority: sights first, then cafés; each category capped at 2.
	if want := []string{"museum", "beach", "cafe", "cafe"}; !reflect.DeepEqual(ids, want) {
		t.Fatalf("got %v, want %v", ids, want)
	}
}

func TestSpaIsSkipped(t *testing.T) {
	if _, skip := ClassifyPlace("massage", []string{"massage", "spa"}, entity.CategoryAttraction); !skip {
		t.Fatal("massage places must not be listed")
	}
	// Seen in Đà Nẵng: a massage/karaoke venue whose types still mark it as a tourist attraction.
	if _, skip := ClassifyPlace("tourist_attraction", []string{"tourist_attraction", "massage_spa", "spa"}, entity.CategoryAttraction); !skip {
		t.Fatal("a spa secondary type must exclude the place")
	}
}

func TestBoundsAround(t *testing.T) {
	b := BoundsAround(entity.GeoPoint{Lat: 16.0544, Lng: 108.2022}, 12) // Đà Nẵng
	if math.Abs((b.High.Lat-b.Low.Lat)*111.32-24) > 0.01 {
		t.Fatalf("lat span = %v km, want 24", (b.High.Lat-b.Low.Lat)*111.32)
	}
	if b.High.Lng-b.Low.Lng <= b.High.Lat-b.Low.Lat {
		t.Fatal("longitude span must be wider than latitude span away from the equator")
	}
}
