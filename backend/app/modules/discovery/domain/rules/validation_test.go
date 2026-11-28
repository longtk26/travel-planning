package rules

import (
	"reflect"
	"strings"
	"testing"

	"github.com/longtk26/travel-planning/backend/app/modules/discovery/domain/entity"
)

func TestNormalizeTags(t *testing.T) {
	got := NormalizeTags([]string{" Sunrise", "check-in", "", "sunrise", "CHECK-IN "})
	if want := []string{"sunrise", "check-in"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	if NormalizeTags(nil) == nil {
		t.Fatal("must never return nil (tags column is a JSON array)")
	}
}

func TestValidateCuratedPlace(t *testing.T) {
	valid := &entity.Place{Category: entity.CategoryCafe, Tags: []string{"view"}}
	if err := ValidateCuratedPlace(valid); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	invalid := &entity.Place{Category: "spa", EditorialBoost: 3}
	err := ValidateCuratedPlace(invalid)
	if err == nil {
		t.Fatal("expected error")
	}
	for _, want := range []string{"category", "tag", "editorial_boost"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q should mention %q", err, want)
		}
	}
}

func TestDestinationSearchKeyMatchesWithAndWithoutDiacritics(t *testing.T) {
	key := DestinationSearchKey(&entity.Destination{
		Name:   entity.LocalizedText{Vi: "Đà Lạt", En: "Da Lat"},
		SlugEn: "dalat",
	})
	for _, q := range []string{"dalat", "lat"} {
		if !strings.Contains(key, q) {
			t.Errorf("key %q should contain %q", key, q)
		}
	}
}
