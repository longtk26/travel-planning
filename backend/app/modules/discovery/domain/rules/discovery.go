package rules

import (
	"math"
	"slices"
	"strings"

	"github.com/longtk26/travel-planning/backend/app/modules/discovery/domain/entity"
)

// DiscoveryQuery is one Google Text Search run per destination: "<Query> ở <destination>" in Vietnam, QueryEn abroad.
type DiscoveryQuery struct {
	Category entity.PlaceCategory // used when Google's place type doesn't decide the category
	Query    string               // Vietnamese: results and names come back in Vietnamese
	QueryEn  string
}

// Text is what to search for in d. Abroad the name is left out: we only know it in Vietnamese ("Luân Đôn"), and the
// search is already restricted to the destination's area.
func (q DiscoveryQuery) Text(d *entity.Destination) string {
	if d.InVietnam() {
		return q.Query + " ở " + d.Name.Vi
	}
	return q.QueryEn
}

// DiscoveryQueries cover every category once; each returns up to N places (config).
var DiscoveryQueries = []DiscoveryQuery{
	{Category: entity.CategoryAttraction, Query: "điểm tham quan nổi tiếng", QueryEn: "famous tourist attractions"},
	{Category: entity.CategoryNature, Query: "danh lam thắng cảnh thiên nhiên", QueryEn: "parks and natural scenery"},
	{Category: entity.CategoryViewpoint, Query: "điểm ngắm cảnh đẹp", QueryEn: "scenic viewpoints"},
	{Category: entity.CategoryFood, Query: "quán ăn đặc sản nổi tiếng", QueryEn: "famous local food restaurants"},
	{Category: entity.CategoryCafe, Query: "quán cà phê đẹp", QueryEn: "best cafes"},
	{Category: entity.CategoryMarket, Query: "chợ nổi tiếng", QueryEn: "famous markets"},
	{Category: entity.CategoryNightlife, Query: "phố đêm bar nổi tiếng", QueryEn: "popular bars and nightlife"},
}

// Google primary types we never list as places to visit (stays are Epic 4; services are noise).
var skippedTypes = []string{
	"lodging", "hotel", "motel", "hostel", "resort_hotel", "guest_house", "bed_and_breakfast", "inn",
	"campground", "travel_agency", "tour_agency", "real_estate_agency", "car_rental", "bus_station",
	"train_station", "airport", "transit_station", "gas_station", "atm", "bank", "hospital", "school",
}

// neverTypes exclude a place even when they are only secondary types: Google often gives spas and
// massage parlours a primary type such as tourist_attraction.
var neverTypes = []string{
	"spa", "massage", "massage_spa", "beauty_salon", "hair_salon", "nail_salon", "wellness_center", "sauna", "gym",
}

// topPlacesPriority orders categories for a destination's "top places": sights before drinks.
var topPlacesPriority = []entity.PlaceCategory{
	entity.CategoryAttraction, entity.CategoryNature, entity.CategoryViewpoint, entity.CategoryFood,
	entity.CategoryMarket, entity.CategoryCafe, entity.CategoryNightlife,
}

// DiversifyTop picks up to limit places from a score-sorted list: round-robin over categories in
// traveller priority (best attraction, best nature spot, best viewpoint, ...), at most perCategory each.
// Highly rated categories such as cafés or bars therefore cannot fill a destination's top list.
func DiversifyTop(sorted []entity.Place, limit, perCategory int) []entity.Place {
	byCategory := map[entity.PlaceCategory][]entity.Place{}
	for _, p := range sorted {
		byCategory[p.Category] = append(byCategory[p.Category], p)
	}
	picked := make([]entity.Place, 0, limit)
	for round := 0; round < perCategory && len(picked) < limit; round++ {
		for _, category := range topPlacesPriority {
			if places := byCategory[category]; round < len(places) && len(picked) < limit {
				picked = append(picked, places[round])
			}
		}
	}
	return picked
}

var categoryByType = map[string]entity.PlaceCategory{
	"cafe": entity.CategoryCafe, "coffee_shop": entity.CategoryCafe, "tea_house": entity.CategoryCafe,
	"restaurant": entity.CategoryFood, "food_court": entity.CategoryFood, "bakery": entity.CategoryFood,
	"market": entity.CategoryMarket, "farmers_market": entity.CategoryMarket, "shopping_mall": entity.CategoryMarket,
	"bar": entity.CategoryNightlife, "night_club": entity.CategoryNightlife, "pub": entity.CategoryNightlife,
	"observation_deck": entity.CategoryViewpoint,
	"park":             entity.CategoryNature, "national_park": entity.CategoryNature, "state_park": entity.CategoryNature,
	"beach": entity.CategoryNature, "hiking_area": entity.CategoryNature, "garden": entity.CategoryNature,
	"botanical_garden": entity.CategoryNature, "natural_feature": entity.CategoryNature,
	"tourist_attraction": entity.CategoryAttraction, "museum": entity.CategoryAttraction,
	"historical_landmark": entity.CategoryAttraction, "historical_place": entity.CategoryAttraction,
	"monument": entity.CategoryAttraction, "place_of_worship": entity.CategoryAttraction,
	"buddhist_temple": entity.CategoryAttraction, "church": entity.CategoryAttraction,
	"hindu_temple": entity.CategoryAttraction, "mosque": entity.CategoryAttraction, "synagogue": entity.CategoryAttraction,
	"amusement_park": entity.CategoryAttraction, "water_park": entity.CategoryAttraction,
	"zoo": entity.CategoryAttraction, "aquarium": entity.CategoryAttraction, "cultural_landmark": entity.CategoryAttraction,
}

// ClassifyPlace picks our category from Google's primary type (falling back to the query's category)
// and reports whether the place should be skipped entirely.
func ClassifyPlace(primaryType string, types []string, fallback entity.PlaceCategory) (entity.PlaceCategory, bool) {
	if slices.Contains(skippedTypes, primaryType) || slices.Contains(neverTypes, primaryType) ||
		slices.ContainsFunc(types, func(t string) bool { return slices.Contains(neverTypes, t) }) {
		return "", true
	}
	if category, ok := categoryByType[primaryType]; ok {
		return category, false
	}
	if strings.HasSuffix(primaryType, "_restaurant") {
		return entity.CategoryFood, false
	}
	// No primary type: skip if any secondary type is a service we never list, unless it is also an attraction.
	if primaryType == "" && !slices.Contains(types, "tourist_attraction") &&
		slices.ContainsFunc(types, func(t string) bool { return slices.Contains(skippedTypes, t) }) {
		return "", true
	}
	return fallback, false
}

var defaultTags = map[entity.PlaceCategory][]string{
	entity.CategoryAttraction: {"check-in"},
	entity.CategoryNature:     {"nature"},
	entity.CategoryViewpoint:  {"view"},
	entity.CategoryFood:       {"local-food"},
	entity.CategoryCafe:       {"coffee"},
	entity.CategoryMarket:     {"local-food"},
	entity.CategoryNightlife:  {"night"},
}

var tagsByType = map[string]string{
	"museum": "culture", "historical_landmark": "history", "historical_place": "history", "monument": "history",
	"place_of_worship": "culture", "buddhist_temple": "culture", "church": "culture", "hindu_temple": "culture",
	"mosque": "culture", "synagogue": "culture", "cultural_landmark": "culture",
	"beach": "beach", "hiking_area": "adventure", "amusement_park": "family", "water_park": "family",
	"zoo": "family", "aquarium": "family", "observation_deck": "view", "night_market": "night",
}

// DefaultTags gives discovered places at least one tag (required to publish) plus tags implied by Google types.
func DefaultTags(category entity.PlaceCategory, types []string) []string {
	tags := slices.Clone(defaultTags[category])
	for _, t := range types {
		if tag, ok := tagsByType[t]; ok {
			tags = append(tags, tag)
		}
	}
	return NormalizeTags(tags)
}

var defaultDurationMin = map[entity.PlaceCategory]int{
	entity.CategoryAttraction: 60,
	entity.CategoryNature:     120,
	entity.CategoryViewpoint:  45,
	entity.CategoryFood:       60,
	entity.CategoryCafe:       60,
	entity.CategoryMarket:     60,
	entity.CategoryNightlife:  90,
}

func DefaultDurationMin(category entity.PlaceCategory) int {
	if minutes, ok := defaultDurationMin[category]; ok {
		return minutes
	}
	return 60
}

// BoundsAround returns the lat/lng rectangle covering radiusKm around center. Across the 180° meridian (Fiji) the
// longitudes are inverted (low > high), as Google expects.
func BoundsAround(center entity.GeoPoint, radiusKm float64) entity.GeoBounds {
	const kmPerDegreeLat = 111.32
	dLat := radiusKm / kmPerDegreeLat
	dLng := radiusKm / (kmPerDegreeLat * max(math.Cos(center.Lat*math.Pi/180), 0.01))
	return entity.GeoBounds{
		Low:  entity.GeoPoint{Lat: max(center.Lat-dLat, -90), Lng: wrapLng(center.Lng - dLng)},
		High: entity.GeoPoint{Lat: min(center.Lat+dLat, 90), Lng: wrapLng(center.Lng + dLng)},
	}
}

func wrapLng(lng float64) float64 {
	switch {
	case lng > 180:
		return lng - 360
	case lng < -180:
		return lng + 360
	}
	return lng
}
