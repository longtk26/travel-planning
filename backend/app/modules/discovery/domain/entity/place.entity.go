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

// Place is a curated point of interest. Curated fields are ours and stored permanently;
// Google content lives only in Snapshot and expires after at most 30 days.
type Place struct {
	ID                   string
	DestinationID        string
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
