package entity

import "time"

type PlaceCategory string

const (
	CategoryAttraction PlaceCategory = "attraction"
	CategoryFood       PlaceCategory = "food"
	CategoryCafe       PlaceCategory = "cafe"
	CategoryViewpoint  PlaceCategory = "viewpoint"
	CategoryMarket     PlaceCategory = "market"
	CategoryNightlife  PlaceCategory = "nightlife"
	CategoryNature     PlaceCategory = "nature"
)

var AllCategories = []PlaceCategory{
	CategoryAttraction, CategoryFood, CategoryCafe, CategoryViewpoint, CategoryMarket, CategoryNightlife, CategoryNature,
}

func (c PlaceCategory) IsValid() bool {
	for _, known := range AllCategories {
		if c == known {
			return true
		}
	}
	return false
}

type TimeOfDay string

const (
	TimeMorning   TimeOfDay = "morning"
	TimeAfternoon TimeOfDay = "afternoon"
	TimeEvening   TimeOfDay = "evening"
	TimeNight     TimeOfDay = "night"
	TimeAny       TimeOfDay = "any"
)

func (t TimeOfDay) IsValid() bool {
	switch t {
	case TimeMorning, TimeAfternoon, TimeEvening, TimeNight, TimeAny:
		return true
	}
	return false
}

type PlaceSource string

const (
	// SourceCurated places come from a CSV; their editorial fields are ours and never overwritten by discovery.
	SourceCurated PlaceSource = "curated"
	// SourceGoogle places were found by discovery; name/address are Google content refreshed on every run.
	SourceGoogle PlaceSource = "google"
)

// Place is a point of interest. Editorial fields are ours and stored permanently;
// Google ratings, hours, location and photos live only in Snapshot and expire after at most 30 days.
type Place struct {
	ID                   string
	DestinationID        string
	Source               PlaceSource
	GooglePlaceID        *string
	Name                 string
	SearchKey            string
	Category             PlaceCategory
	Tags                 []string
	SuggestedDurationMin *int
	BestTimeOfDay        *TimeOfDay
	TicketPriceVnd       *int64
	AvgSpendVnd          *int64
	Area                 *string
	Address              *string
	EditorialNote        LocalizedText
	EditorialBoost       int // -2…+2
	Hidden               bool
	NeedsReview          bool
	ReviewReason         *string
	Score                *PlaceScore     // nil until scores are computed
	Snapshot             *GoogleSnapshot // nil when there is no live (non-expired) Google data
}

// PlaceScore is the ranking result with its breakdown (R, v, C, m, boost).
type PlaceScore struct {
	Rating         *float64 // R
	ReviewCount    int      // v
	MeanRating     float64  // C
	Confidence     float64  // m
	WeightedRating float64
	EditorialBoost int
	Final          float64
	Eligible       bool // may appear in auto-recommendations
	ComputedAt     time.Time
}
