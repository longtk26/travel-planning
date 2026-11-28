package entity

import "time"

type BudgetLevel string

const (
	BudgetLow     BudgetLevel = "budget"
	BudgetMid     BudgetLevel = "mid"
	BudgetPremium BudgetLevel = "premium"
)

func (b BudgetLevel) IsValid() bool {
	return b == BudgetLow || b == BudgetMid || b == BudgetPremium
}

type Pace string

const (
	PaceRelaxed  Pace = "relaxed"
	PaceBalanced Pace = "balanced"
	PacePacked   Pace = "packed"
)

func (p Pace) IsValid() bool {
	return p == PaceRelaxed || p == PaceBalanced || p == PacePacked
}

type TripStatus string

const (
	TripDraft     TripStatus = "draft"     // created, no itinerary yet
	TripPlanned   TripStatus = "planned"   // has an itinerary
	TripOngoing   TripStatus = "ongoing"   // reserved for on-trip mode (E2-S10)
	TripCompleted TripStatus = "completed" // reserved
)

type OriginCity string

const (
	OriginHCM   OriginCity = "hcm"
	OriginHanoi OriginCity = "hanoi"
	OriginOther OriginCity = "other"
)

func (o OriginCity) IsValid() bool {
	return o == OriginHCM || o == OriginHanoi || o == OriginOther
}

// Interests a traveller can pick (same set as E1-S8).
var AllInterests = []string{"nature", "food", "cafe", "photo", "nightlife", "culture", "adventure", "family"}

// Trip is a traveller's plan for one destination. Until accounts exist (Epic 8) a trip is anonymous and
// only the holder of its edit token (an httpOnly cookie) can see or change it.
type Trip struct {
	ID                string
	DestinationID     string
	OwnerID           *string // set once Epic 8 auth exists
	EditTokenHash     string  // hex SHA-256 of the edit token
	StartDate         time.Time
	Days              int
	Nights            int
	OriginCity        OriginCity
	PartySize         int
	BudgetLevel       BudgetLevel
	Pace              Pace
	Interests         []string
	MustVisitPlaceIDs []string
	ArriveMin         int // minute of day the group arrives on day 1 (set from the chosen intercity transport)
	DepartMin         int // minute of day the intercity transport leaves on the last day
	ArriveBlockMin    int // length of the day-1 arrival item: transfer from the arrival point (0 = default)
	DepartBlockMin    int // length of the last-day departure item: transfer + boarding (0 = default)
	Transport         TransportChoice
	Stay              StayChoice
	Status            TripStatus
	ItineraryVersion  int // 0 = no itinerary yet
	GeneratedSource   *GenerationSource
	Notices           []Notice // from the last generation, e.g. a must-visit place that did not fit
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

// DayDate returns the calendar date of a day (0-based).
func (t *Trip) DayDate(index int) time.Time {
	return t.StartDate.AddDate(0, 0, index)
}

type GenerationSource string

const (
	SourceLLM       GenerationSource = "llm"
	SourceTemplate  GenerationSource = "template"
	SourceHeuristic GenerationSource = "heuristic"
)

// Notice tells the traveller something about a generated plan; the UI translates Code.
type Notice struct {
	Code    string `json:"code"` // must_visit_closed | must_visit_no_time | must_visit_unknown
	PlaceID string `json:"place_id,omitempty"`
}

// TransportChoice is what the traveller picked on the transport page (Epic 3). Routes are ids in the transport
// catalog; an empty choice means "not decided" and the cost estimate leaves intercity out and prices local moves
// as ride-hailing.
type TransportChoice struct {
	OutboundRouteID   *string
	OutboundDepartMin *int // departure from the origin; may be the evening before day 1 (overnight)
	ReturnRouteID     *string
	ReturnDepartMin   *int   // departure from the destination on the last day
	ArrivalTransfer   string // transfer mode at the arrival point; "" = the point's default
	LocalMode         string // ride_hailing | taxi | motorbike_rental | car_with_driver; "" = not chosen
}

func (c TransportChoice) IsEmpty() bool {
	return c.OutboundRouteID == nil && c.ReturnRouteID == nil && c.LocalMode == "" && c.ArrivalTransfer == ""
}

// StayChoice is the traveller's place to stay (Epic 4): an accommodation id in the catalog, how the group is split
// into rooms, and the real price once booked.
type StayChoice struct {
	AccommodationID *string
	RoomOption      string // room option code; "" = the recommended split
	Booked          bool
	ActualTotalVnd  *int64 // all nights, all units, as paid
}
