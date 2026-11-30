package dto

import (
	"time"

	"github.com/longtk26/travel-planning/backend/app/modules/itinerary/domain/rules"
)

type LangQueryDto struct {
	Lang string `form:"lang" binding:"omitempty,oneof=vi en"`
}

// CreateTripDto is the trip setup wizard (E2-S1). Times are "HH:MM"; defaults: arrive 07:00, depart 18:00.
type CreateTripDto struct {
	Destination       string   `json:"destination" binding:"required,max=100"` // vi or en slug
	StartDate         string   `json:"start_date" binding:"required,datetime=2006-01-02"`
	Days              int      `json:"days" binding:"required,min=1,max=10"`
	Nights            *int     `json:"nights" binding:"omitempty,min=0,max=10"` // only with custom_duration
	CustomDuration    bool     `json:"custom_duration"`
	OriginCity        string   `json:"origin_city" binding:"required,oneof=hcm hanoi other"`
	PartySize         int      `json:"party_size" binding:"required,min=1,max=30"`
	BudgetLevel       string   `json:"budget_level" binding:"required,oneof=budget mid premium"`
	Pace              string   `json:"pace" binding:"required,oneof=relaxed balanced packed"`
	Interests         []string `json:"interests" binding:"max=8,dive,oneof=nature food cafe photo nightlife culture adventure family"`
	MustVisitPlaceIDs []string `json:"must_visit_place_ids" binding:"max=10,dive,uuid"`
	ArriveTime        string   `json:"arrive_time" binding:"omitempty,datetime=15:04"`
	DepartTime        string   `json:"depart_time" binding:"omitempty,datetime=15:04"`
	Lang              string   `json:"lang" binding:"omitempty,oneof=vi en"`
}

// UpdateTripDto changes trip settings; duration and destination are fixed once created.
type UpdateTripDto struct {
	StartDate         *string   `json:"start_date" binding:"omitempty,datetime=2006-01-02"`
	OriginCity        *string   `json:"origin_city" binding:"omitempty,oneof=hcm hanoi other"`
	PartySize         *int      `json:"party_size" binding:"omitempty,min=1,max=30"`
	BudgetLevel       *string   `json:"budget_level" binding:"omitempty,oneof=budget mid premium"`
	Pace              *string   `json:"pace" binding:"omitempty,oneof=relaxed balanced packed"`
	Interests         *[]string `json:"interests" binding:"omitempty,max=8,dive,oneof=nature food cafe photo nightlife culture adventure family"`
	MustVisitPlaceIDs *[]string `json:"must_visit_place_ids" binding:"omitempty,max=10,dive,uuid"`
	ArriveTime        *string   `json:"arrive_time" binding:"omitempty,datetime=15:04"`
	DepartTime        *string   `json:"depart_time" binding:"omitempty,datetime=15:04"`
	Lang              string    `json:"lang" binding:"omitempty,oneof=vi en"`
}

// GenerateDto: without day_index the whole trip is (re)generated; with it only that day (E2-S7). Locked items stay.
type GenerateDto struct {
	DayIndex *int   `json:"day_index" binding:"omitempty,min=0,max=9"`
	Lang     string `json:"lang" binding:"omitempty,oneof=vi en"`
}

type DestinationRefDto struct {
	ID     string `json:"id"`
	Slug   string `json:"slug"`
	SlugEn string `json:"slug_en"`
	Name   string `json:"name"`
	// Requested: prepared on a traveller's request with places only (no stays or transport to choose).
	Requested bool `json:"requested"`
	// Abroad: outside Vietnam, so there is no cost estimate.
	Abroad      bool   `json:"abroad"`
	CountryCode string `json:"country_code"`
}

type NoticeDto struct {
	Code      string `json:"code"`
	PlaceID   string `json:"place_id,omitempty"`
	PlaceName string `json:"place_name,omitempty"`
}

type TripDto struct {
	ID                string             `json:"id"`
	Destination       DestinationRefDto  `json:"destination"`
	StartDate         string             `json:"start_date"`
	EndDate           string             `json:"end_date"`
	Days              int                `json:"days"`
	Nights            int                `json:"nights"`
	OriginCity        string             `json:"origin_city"`
	PartySize         int                `json:"party_size"`
	BudgetLevel       string             `json:"budget_level"`
	Pace              string             `json:"pace"`
	Interests         []string           `json:"interests"`
	MustVisitPlaceIDs []string           `json:"must_visit_place_ids"`
	ArriveTime        string             `json:"arrive_time"`
	DepartTime        string             `json:"depart_time"`
	Status            string             `json:"status"`
	ItineraryVersion  int                `json:"itinerary_version"`
	GeneratedSource   *string            `json:"generated_source"`
	Notices           []NoticeDto        `json:"notices"`
	Transport         TransportChoiceDto `json:"transport"`
	Stay              StayChoiceDto      `json:"stay"`
	CreatedAt         time.Time          `json:"created_at"`
	UpdatedAt         time.Time          `json:"updated_at"`
}

type TripCardDto struct {
	ID          string            `json:"id"`
	Destination DestinationRefDto `json:"destination"`
	StartDate   string            `json:"start_date"`
	Days        int               `json:"days"`
	Nights      int               `json:"nights"`
	PartySize   int               `json:"party_size"`
	Status      string            `json:"status"`
	UpdatedAt   time.Time         `json:"updated_at"`
	Role        string            `json:"role"` // owner | member (Epic 5)
	IsGroup     bool              `json:"is_group"`
	MemberCount int               `json:"member_count"`
}

type TripListDto struct {
	Items []TripCardDto `json:"items"`
}

type GeoPointDto struct {
	Lat float64 `json:"lat"`
	Lng float64 `json:"lng"`
}

type ItemPlaceDto struct {
	ID            string       `json:"id"`
	Name          string       `json:"name"`
	Category      string       `json:"category"`
	Area          string       `json:"area,omitempty"`
	GooglePlaceID *string      `json:"google_place_id"`
	Rating        *float64     `json:"rating"`
	RatingCount   *int         `json:"rating_count"`
	Location      *GeoPointDto `json:"location"`
	Available     bool         `json:"available"` // false = hidden or removed from the catalog since it was added
}

type TravelLegDto struct {
	Mode       string `json:"mode"` // walk | motorbike | car
	DistanceM  int    `json:"distance_m"`
	Minutes    int    `json:"minutes"`
	CostMinVnd int64  `json:"cost_min_vnd"` // whole group
	CostMaxVnd int64  `json:"cost_max_vnd"`
}

type ItemCostDto struct {
	PerPerson rules.PriceRange `json:"per_person"`
	Total     rules.PriceRange `json:"total"`
	Category  string           `json:"category"`
	Exact     bool             `json:"exact"`
}

type ItemDto struct {
	ID       string        `json:"id"`
	Type     string        `json:"type"`
	Kind     string        `json:"kind,omitempty"`
	StartMin int           `json:"start_min"`
	EndMin   int           `json:"end_min"`
	Title    string        `json:"title"`
	Note     string        `json:"note"` // in the requested language
	NoteVi   string        `json:"note_vi"`
	NoteEn   string        `json:"note_en"`
	Locked   bool          `json:"locked"`
	Place    *ItemPlaceDto `json:"place"`
	Location *GeoPointDto  `json:"location"` // custom item pin
	// The traveller's own per-person amounts (round-trip them when saving); Cost is what the UI shows.
	CostMinVnd   *int64            `json:"cost_min_vnd"`
	CostMaxVnd   *int64            `json:"cost_max_vnd"`
	Cost         ItemCostDto       `json:"cost"`
	TravelToNext *TravelLegDto     `json:"travel_to_next"`
	NavigateURL  string            `json:"navigate_url,omitempty"` // Google Maps directions deep link
	Transport    *ItemTransportDto `json:"transport"`              // arrival/departure with the chosen intercity transport
	Stay         *ItemStayDto      `json:"stay"`                   // check-in/out at the chosen stay
}

type DayDto struct {
	Index    int       `json:"index"`
	Date     string    `json:"date"`
	Weekday  int       `json:"weekday"` // 0 = Sunday
	StartMin int       `json:"start_min"`
	EndMin   int       `json:"end_min"`
	Items    []ItemDto `json:"items"`
}

type AttributionDto struct {
	Provider string `json:"provider"`
	Required bool   `json:"required"`
}

// TripDetailDto is the trip page: settings, timeline, validation and cost (E2-S4/S5/S8).
type TripDetailDto struct {
	Trip        TripDto              `json:"trip"`
	Days        []DayDto             `json:"days"`
	Violations  []rules.Violation    `json:"violations"`
	Cost        *rules.CostBreakdown `json:"cost"` // null abroad: our prices are Vietnamese
	Attribution *AttributionDto      `json:"attribution"`
	Constraints ConstraintsDto       `json:"constraints"`
	Transport   TripTransportInfoDto `json:"transport"`
	Stay        TripStayInfoDto      `json:"stay"`
	Access      AccessDto            `json:"access"`
}

type MealWindowDto struct {
	Kind     string `json:"kind"`
	StartMin int    `json:"start_min"`
	EndMin   int    `json:"end_min"`
}

type ConstraintsDto struct {
	Meals       []MealWindowDto `json:"meals"`
	CheckInMin  int             `json:"check_in_min"`
	CheckOutMin int             `json:"check_out_min"`
	BufferMin   int             `json:"buffer_min"`
}

// AccessDto is what the caller may do with the trip (Epic 5).
type AccessDto struct {
	Role        string `json:"role"` // owner | treasurer | member
	CanEdit     bool   `json:"can_edit"`
	CanManage   bool   `json:"can_manage"`
	IsGroup     bool   `json:"is_group"`
	MemberID    string `json:"member_id,omitempty"`
	GroupName   string `json:"group_name,omitempty"`
	MemberCount int    `json:"member_count"`
}
