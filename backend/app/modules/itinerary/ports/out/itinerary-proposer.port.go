package out

import (
	"context"
	"errors"
)

// ErrProposerDisabled is returned when no LLM is configured.
var ErrProposerDisabled = errors.New("itinerary proposer is not configured")

// IItineraryProposer asks an LLM which places to visit on which day, in what order and why (E2-S3).
// It handles soft preferences only; the deterministic scheduler and validator enforce every hard constraint.
type IItineraryProposer interface {
	Enabled() bool
	Model() string
	Propose(ctx context.Context, req ProposalRequest) (ProposalResult, error)
}

// ProposalCandidate is a place offered to the LLM under a short ref ("p12"), so it cannot invent ids.
// Only names and our own curated fields are sent: no ratings, no personal data.
type ProposalCandidate struct {
	Ref         string
	Name        string
	Category    string
	Tags        []string
	DurationMin int
	BestTime    string
	Area        string
	MustVisit   bool
}

type ProposalDay struct {
	Day      int    // 1-based
	Date     string // YYYY-MM-DD
	Weekday  string
	Start    string // "07:30": when the group is free
	End      string
	Arrive   bool
	Depart   bool
	Meals    []string // meals this day needs: breakfast | lunch | dinner
	Locked   []string // refs the traveller locked on this day (keep them)
	MaxStops int      // activity budget for the day from the pace
}

type ProposalRequest struct {
	Destination string
	Country     string // ISO 3166-1 alpha-2, "" when unknown
	Language    string // traveller's language for notes: vi | en (both are always returned)
	PartySize   int
	Budget      string
	Pace        string
	Interests   []string
	Days        []ProposalDay
	Activities  []ProposalCandidate
	Restaurants []ProposalCandidate
	// Repair round: the previous answer and what the validator found wrong with it.
	PreviousAnswer string
	Feedback       []string
}

type ProposedStop struct {
	Ref   string `json:"ref"`
	WhyVi string `json:"why_vi"`
	WhyEn string `json:"why_en"`
}

type ProposedDay struct {
	Day       int            `json:"day"`
	Stops     []ProposedStop `json:"stops"`
	Breakfast *ProposedStop  `json:"breakfast"`
	Lunch     *ProposedStop  `json:"lunch"`
	Dinner    *ProposedStop  `json:"dinner"`
}

type ProposalResult struct {
	Days         []ProposedDay
	Model        string
	Prompt       string // system + user text, for the generation log
	Response     string // raw JSON answer
	InputTokens  int
	OutputTokens int
}
