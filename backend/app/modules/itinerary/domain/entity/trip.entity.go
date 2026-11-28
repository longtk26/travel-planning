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
	ArriveMin         int // minute of day the group arrives on day 1 (Epic 3 will set it from the chosen transport)
	DepartMin         int // minute of day the group leaves on the last day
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
