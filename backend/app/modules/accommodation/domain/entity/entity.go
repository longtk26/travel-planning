// Package entity holds the accommodation catalog of Epic 4: curated areas (permanent) and places to stay found on
// Google, whose name, location, phone and rating are Google content kept at most 30 days (in the snapshot).
package entity

import "time"

type LocalizedText struct {
	Vi string `json:"vi"`
	En string `json:"en"`
}

// In returns the text for lang ("vi" | "en"), falling back to Vietnamese.
func (t LocalizedText) In(lang string) string {
	if lang == "en" && t.En != "" {
		return t.En
	}
	return t.Vi
}

type GeoPoint struct {
	Lat float64 `json:"lat"`
	Lng float64 `json:"lng"`
}

type StayType string

const (
	TypeHotel    StayType = "hotel"
	TypeHomestay StayType = "homestay"
	TypeVilla    StayType = "villa"
	TypeHostel   StayType = "hostel"
	TypeResort   StayType = "resort"
	TypeGlamping StayType = "glamping"
)

var StayTypes = []StayType{TypeHotel, TypeHomestay, TypeVilla, TypeResort, TypeHostel, TypeGlamping}

func (t StayType) IsValid() bool {
	for _, s := range StayTypes {
		if s == t {
			return true
		}
	}
	return false
}

type BudgetTier string

const (
	TierBudget  BudgetTier = "budget"
	TierMid     BudgetTier = "mid"
	TierPremium BudgetTier = "premium"
)

var Tiers = []BudgetTier{TierBudget, TierMid, TierPremium}

// PriceRange is VND.
type PriceRange struct {
	Min int64 `json:"min"`
	Max int64 `json:"max"`
}

// Area pros/cons are codes the UI translates.
var (
	AreaPros = []string{"walkable", "near_sights", "local_food", "nightlife", "quiet", "views", "beach", "nature",
		"family_friendly", "cheap", "luxury", "romantic"}
	AreaCons = []string{"noisy", "touristy", "far_from_center", "needs_transport", "few_restaurants", "steep_roads",
		"pricey", "flood_prone", "basic_facilities"}
)

// Area is a curated part of a destination to stay in (E4-S1). Prices are a standard double room per night.
type Area struct {
	ID            string
	DestinationID string
	Code          string
	Name          LocalizedText
	Description   LocalizedText
	Center        GeoPoint
	RadiusKm      float64
	Pros          []string
	Cons          []string
	Types         []StayType
	Prices        map[BudgetTier]PriceRange
	Position      int
}

type Source string

const (
	SourceCurated Source = "curated"
	SourceGoogle  Source = "google"
)

// Stay is a place to stay (E4-S2). Discovered stays carry only their Google place id permanently; everything
// else Google says about them lives in Snapshot.
type Stay struct {
	ID              string
	DestinationID   string
	Source          Source
	Type            StayType
	GooglePlaceID   *string
	AreaCode        string // nearest curated area, "" = none
	Name            string // curated only
	Phone           string // curated only
	Zalo            string
	Website         string
	CheckInMin      *int
	CheckOutMin     *int
	PriceMinVnd     *int64 // curated price per unit and night
	PriceMaxVnd     *int64
	CapacityPerUnit *int
	WholeUnit       bool
	Amenities       []string
	EditorialBoost  int // −2…+2
	Hidden          bool
	VerifiedAt      *time.Time
	Snapshot        *StaySnapshot
}

type StaySnapshot struct {
	Name            string
	Address         string
	Phone           string
	Website         string
	MapsURI         string
	Location        *GeoPoint
	Rating          *float64
	UserRatingCount *int
	PriceLevel      *string
	PrimaryType     string
	FetchedAt       time.Time
	ExpiresAt       time.Time
}

func (s *Stay) DisplayName() string {
	if s.Name != "" {
		return s.Name
	}
	if s.Snapshot != nil {
		return s.Snapshot.Name
	}
	return ""
}

func (s *Stay) ContactPhone() string {
	if s.Phone != "" {
		return s.Phone
	}
	if s.Snapshot != nil {
		return s.Snapshot.Phone
	}
	return ""
}

func (s *Stay) Location() *GeoPoint {
	if s.Snapshot != nil {
		return s.Snapshot.Location
	}
	return nil
}

func (s *Stay) Rating() (*float64, *int) {
	if s.Snapshot != nil {
		return s.Snapshot.Rating, s.Snapshot.UserRatingCount
	}
	return nil, nil
}
