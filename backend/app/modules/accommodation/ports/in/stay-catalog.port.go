package in

import (
	"context"
	"errors"
)

var (
	ErrDestinationNotFound = errors.New("destination not found")
	ErrStayNotFound        = errors.New("stay not found")
)

// IStayCatalog is what the accommodation module (Epic 4) offers the itinerary module: stays ranked and priced for
// a trip, and one stay with its room options. Implemented by AccommodationUseCases. View types carry JSON tags
// because both the public and the trip APIs return them as-is. Location is Google content and never serialised.
type IStayCatalog interface {
	Recommend(ctx context.Context, destinationID string, q TripQuery) (Recommendation, error)
	// Find returns a visible stay of the destination priced for the trip, or ErrStayNotFound.
	Find(ctx context.Context, destinationID, stayID string, q TripQuery) (Stay, error)
}

type GeoPoint struct {
	Lat float64 `json:"lat"`
	Lng float64 `json:"lng"`
}

type PriceRange struct {
	Min int64 `json:"min"`
	Max int64 `json:"max"`
}

// TripQuery describes who stays, when, and what the itinerary looks like.
type TripQuery struct {
	PartySize int
	Nights    int
	Budget    string // budget | mid | premium
	CheckIn   string // YYYY-MM-DD; "" = no dates (public guide)
	CheckOut  string
	DayStops  [][]GeoPoint // located stops of each itinerary day, in order; empty = no itinerary
	Area      string       // filter by area code
	Type      string       // filter by stay type
	Limit     int          // 0 = all
	Lang      string
	TripID    string // recorded with booking clicks
}

type Area struct {
	Code        string     `json:"code"`
	Name        string     `json:"name"`
	Description string     `json:"description"`
	Center      GeoPoint   `json:"center"`
	RadiusKm    float64    `json:"radius_km"`
	Pros        []string   `json:"pros"`
	Cons        []string   `json:"cons"`
	Types       []string   `json:"types"`
	Price       PriceRange `json:"price"`      // standard double room per night at the query's budget
	KmPerDay    *float64   `json:"km_per_day"` // to and from the itinerary's stops (E4-S1)
	Rank        int        `json:"rank"`       // 1 = least travel; 0 = no itinerary
	Recommended bool       `json:"recommended"`
	StayCount   int        `json:"stay_count"`
}

type AreaRef struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

type RoomPart struct {
	Kind  string     `json:"kind"` // double | family | dorm_bed | private | whole
	Units int        `json:"units"`
	Price PriceRange `json:"price"` // per unit and night
}

type RoomOption struct {
	Code        string     `json:"code"`
	Parts       []RoomPart `json:"parts"`
	Units       int        `json:"units"`
	PerNight    PriceRange `json:"per_night"`
	Total       PriceRange `json:"total"`
	PerPerson   PriceRange `json:"per_person"`
	Recommended bool       `json:"recommended"`
}

// BookingLink points at our tracked redirect, which records the click and sends the traveller to the channel.
type BookingLink struct {
	Channel string `json:"channel"`
	URL     string `json:"url"`
}

type Stay struct {
	ID             string        `json:"id"`
	Type           string        `json:"type"`
	Source         string        `json:"source"`
	Name           string        `json:"name"`
	Area           *AreaRef      `json:"area"`
	Rating         *float64      `json:"rating"`
	RatingCount    *int          `json:"rating_count"`
	Address        string        `json:"address"`
	MapsURL        string        `json:"maps_url"`
	Phone          string        `json:"phone"`
	Dial           string        `json:"dial"`
	ZaloURL        string        `json:"zalo_url"`
	Website        string        `json:"website"`
	PricePerNight  PriceRange    `json:"price_per_night"` // usual unit (double room, dorm bed, whole villa)
	UnitKind       string        `json:"unit_kind"`
	PriceEstimated bool          `json:"price_estimated"` // from the area's typical prices, not the stay's own
	PriceTier      string        `json:"price_tier"`
	RoomOptions    []RoomOption  `json:"room_options"`
	CheckIn        string        `json:"check_in"`
	CheckOut       string        `json:"check_out"`
	Amenities      []string      `json:"amenities"`
	Booking        []BookingLink `json:"booking"`
	Recommended    bool          `json:"recommended"` // top 3 for the query
	Reasons        []string      `json:"reasons"`
	Location       *GeoPoint     `json:"-"`
	CheckInMin     int           `json:"-"`
	CheckOutMin    int           `json:"-"`
}

// Option returns the room option with that code, else the recommended one.
func (s Stay) Option(code string) (RoomOption, bool) {
	var rec *RoomOption
	for i := range s.RoomOptions {
		if s.RoomOptions[i].Code == code {
			return s.RoomOptions[i], true
		}
		if s.RoomOptions[i].Recommended {
			rec = &s.RoomOptions[i]
		}
	}
	if rec != nil {
		return *rec, code == ""
	}
	return RoomOption{}, false
}

type Attribution struct {
	Provider string `json:"provider"`
	Required bool   `json:"required"`
}

type Recommendation struct {
	Areas       []Area       `json:"areas"`
	Stays       []Stay       `json:"stays"`
	Total       int          `json:"total"` // matching stays before the limit
	Nights      int          `json:"nights"`
	PartySize   int          `json:"party_size"`
	Budget      string       `json:"budget"`
	Attribution *Attribution `json:"attribution"`
}

type DestinationRef struct {
	ID     string `json:"id"`
	Slug   string `json:"slug"`
	SlugEn string `json:"slug_en"`
	Name   string `json:"name"`
}

// DestinationStays is the public "where to stay" page.
type DestinationStays struct {
	Destination DestinationRef `json:"destination"`
	Recommendation
}
