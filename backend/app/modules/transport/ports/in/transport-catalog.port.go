package in

import (
	"context"
	"errors"
)

var ErrDestinationNotFound = errors.New("destination not found")

// ITransportCatalog is what the transport module (Epic 3) offers the itinerary module: the curated guide of a
// destination and the local transport model that prices legs and recommends a mode. Implemented by
// TransportUseCases. The view types carry JSON tags because both APIs return them as-is.
type ITransportCatalog interface {
	// Guide returns the transport guide of a published destination; origin "" (or one without routes) gives no
	// intercity options. lang is "vi" or "en".
	Guide(ctx context.Context, destinationID, origin, lang string) (Guide, error)
	// Local returns the destination's local transport model (curated prices, defaults where missing).
	Local(ctx context.Context, destinationID string) (ILocalModel, error)
}

type ILocalModel interface {
	// LegCost prices one move of `meters` by road for the party: vehicle used and the group cost (0 for rented
	// vehicles, paid per day). ok is false when the mode is not available here.
	LegCost(mode string, partySize, meters int) (vehicle string, cost PriceRange, ok bool)
	// Recommend estimates every available local mode for the trip and marks the recommended one (E3-S2).
	Recommend(in TripInput) []LocalEstimate
	// TransferCost is the group cost of an arrival transfer (E3-S5).
	TransferCost(t Transfer, partySize int) PriceRange
}

type PriceRange struct {
	Min int64 `json:"min"`
	Max int64 `json:"max"`
}

type TripInput struct {
	PartySize int
	Budget    string
	Pace      string
	Days      int
	Months    []int
	DayLegsM  [][]int // road meters of each move, per day; empty = no itinerary yet
}

type LocalEstimate struct {
	Mode         string      `json:"mode"`
	Vehicle      string      `json:"vehicle"`
	Vehicles     int         `json:"vehicles"`
	Total        PriceRange  `json:"total"`
	PerPerson    PriceRange  `json:"per_person"`
	PerDay       *PriceRange `json:"per_day"` // per vehicle (rental modes)
	KmPerDay     int         `json:"km_per_day"`
	Rides        int         `json:"rides"`
	Estimated    bool        `json:"estimated"` // distances guessed from the pace
	Recommended  bool        `json:"recommended"`
	Reasons      []string    `json:"reasons"`
	Warnings     []string    `json:"warnings"`
	Requirements []string    `json:"requirements"`
}

type GeoPoint struct {
	Lat float64 `json:"lat"`
	Lng float64 `json:"lng"`
}

type Provider struct {
	ID              string   `json:"id"`
	Slug            string   `json:"slug,omitempty"`
	Type            string   `json:"type"`
	Source          string   `json:"source"` // curated | google
	Name            string   `json:"name"`
	Phone           string   `json:"phone"`
	Dial            string   `json:"dial"`     // digits for tel:
	ZaloURL         string   `json:"zalo_url"` // zalo.me link: explicit Zalo or a mobile number
	Website         string   `json:"website"`
	BookingURL      string   `json:"booking_url"`
	AppURL          string   `json:"app_url"` // deep link template, "{name}" = drop-off
	IOSStoreURL     string   `json:"ios_store_url"`
	AndroidStoreURL string   `json:"android_store_url"`
	MapsURL         string   `json:"maps_url"`
	Address         string   `json:"address"`
	Rating          *float64 `json:"rating"`
	RatingCount     *int     `json:"rating_count"`
	DeliversToHotel *bool    `json:"delivers_to_hotel"`
	Deposit         string   `json:"deposit"`
	PriceMinVnd     *int64   `json:"price_min_vnd"`
	PriceMaxVnd     *int64   `json:"price_max_vnd"`
	PriceUnit       string   `json:"price_unit"`
	Note            string   `json:"note"`
	Verified        bool     `json:"verified"`
	VerifiedAt      *string  `json:"verified_at"`
	NeedsReview     bool     `json:"needs_review"`
}

type Transfer struct {
	Mode        string `json:"mode"`
	Minutes     int    `json:"minutes"`
	PriceMinVnd int64  `json:"price_min_vnd"`
	PriceMaxVnd int64  `json:"price_max_vnd"`
	PriceUnit   string `json:"price_unit"` // per_person | per_vehicle
	Note        string `json:"note"`
}

type ArrivalPoint struct {
	ID        string     `json:"id"`
	Code      string     `json:"code"`
	Kind      string     `json:"kind"`
	Name      string     `json:"name"`
	Location  GeoPoint   `json:"location"`
	Transfers []Transfer `json:"transfers"` // first = default
}

// Departure is a typical departure time and when it arrives (DayOffset 1 = the next morning).
type Departure struct {
	Time       string `json:"time"`
	ArriveTime string `json:"arrive_time"`
	DayOffset  int    `json:"day_offset"`
}

type IntercityOption struct {
	ID              string        `json:"id"`
	Slug            string        `json:"slug"`
	Origin          string        `json:"origin"`
	Mode            string        `json:"mode"`
	Title           string        `json:"title"` // combos only
	DurationMin     int           `json:"duration_min"`
	DeparturesOut   []Departure   `json:"departures_out"`
	DeparturesBack  []Departure   `json:"departures_back"`
	PriceMinVnd     int64         `json:"price_min_vnd"` // per person, one way
	PriceMaxVnd     int64         `json:"price_max_vnd"`
	ArrivalPoint    *ArrivalPoint `json:"arrival_point"`
	Pickup          string        `json:"pickup"`
	Pros            []string      `json:"pros"`
	Cons            []string      `json:"cons"`
	Providers       []Provider    `json:"providers"`
	Note            string        `json:"note"`
	BoardingLeadMin int           `json:"boarding_lead_min"`
	VerifiedAt      *string       `json:"verified_at"`
	NeedsReview     bool          `json:"needs_review"`
}

type LocalOption struct {
	Mode         string   `json:"mode"`
	Vehicle      string   `json:"vehicle"`
	Seats        int      `json:"seats"`
	PriceUnit    string   `json:"price_unit"` // per_km | per_day
	PriceMinVnd  int64    `json:"price_min_vnd"`
	PriceMaxVnd  int64    `json:"price_max_vnd"`
	MinFareVnd   int64    `json:"min_fare_vnd"`
	Requirements []string `json:"requirements"`
	Note         string   `json:"note"`
	Curated      bool     `json:"curated"` // false = national default price
	NeedsReview  bool     `json:"needs_review"`
}

type Profile struct {
	Warnings       []string `json:"warnings"`
	RainyMonths    []int    `json:"rainy_months"`
	WalkableCenter bool     `json:"walkable_center"`
	Note           string   `json:"note"`
}

type Attribution struct {
	Provider string `json:"provider"`
	Required bool   `json:"required"`
}

// Guide is a destination's transport information (E3-S1…S5).
type Guide struct {
	Origin        string            `json:"origin"`
	Origins       []string          `json:"origins"` // origins with curated routes
	Intercity     []IntercityOption `json:"intercity"`
	ArrivalPoints []ArrivalPoint    `json:"arrival_points"`
	Local         []LocalOption     `json:"local"`
	RideApps      []Provider        `json:"ride_apps"`
	Taxis         []Provider        `json:"taxis"`
	Rentals       []Provider        `json:"rentals"` // rental directory (E3-S3), best first
	Profile       Profile           `json:"profile"`
	Attribution   *Attribution      `json:"attribution"` // Google, when a rental comes from Google
}

// Route finds an intercity option of the guide by id.
func (g Guide) Route(id string) (IntercityOption, bool) {
	for _, o := range g.Intercity {
		if o.ID == id {
			return o, true
		}
	}
	return IntercityOption{}, false
}

type DestinationRef struct {
	ID     string `json:"id"`
	Slug   string `json:"slug"`
	SlugEn string `json:"slug_en"`
	Name   string `json:"name"`
}

// DestinationGuide is the public transport page of a destination.
type DestinationGuide struct {
	Destination DestinationRef `json:"destination"`
	Guide
}
