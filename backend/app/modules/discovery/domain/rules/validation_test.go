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

func TestHeroImageNeedsItsCredit(t *testing.T) {
	d := entity.Destination{
		Slug: "da-lat", SlugEn: "da-lat", Name: entity.LocalizedText{Vi: "Đà Lạt"}, Status: entity.DestinationPublished,
		Bounds:       entity.GeoBounds{Low: entity.GeoPoint{Lat: 11.8, Lng: 108.3}, High: entity.GeoPoint{Lat: 12.0, Lng: 108.6}},
		HeroImageURL: "/images/destinations/da-lat.jpg",
	}
	if err := ValidateDestination(&d); err == nil || !strings.Contains(err.Error(), "hero_image_credit") {
		t.Fatalf("a photo without its credit is refused: %v", err)
	}
	d.HeroImageCredit = &entity.ImageCredit{Author: "Lam Tr Th", License: "CC BY-SA 3.0",
		SourceURL: "https://commons.wikimedia.org/wiki/File:H%E1%BB%93_Xu%C3%A2n_H%C6%B0%C6%A1ng_-_panoramio.jpg"}
	if err := ValidateDestination(&d); err != nil {
		t.Fatalf("credited photo: %v", err)
	}
	d.HeroImageURL, d.HeroImageCredit = "", nil
	if err := ValidateDestination(&d); err != nil {
		t.Fatalf("no photo, no credit needed: %v", err)
	}
}
