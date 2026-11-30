// Package entity holds the admin's reports (E8-S9). They are counts: no search text, trip content, bank detail or list
// of places a traveller opened ever appears in them. The only personal data is the user list (name, email, activity).
package entity

import "time"

type UserStats struct {
	Total       int `json:"total"`
	New7d       int `json:"new_7d"`
	New30d      int `json:"new_30d"`
	ActiveToday int `json:"active_today"`
	Active7d    int `json:"active_7d"`
	Active30d   int `json:"active_30d"`
}

type UserRow struct {
	ID          string     `json:"id"`
	Name        string     `json:"name"`
	Email       string     `json:"email"`
	AvatarURL   string     `json:"avatar_url"`
	CreatedAt   time.Time  `json:"created_at"`
	LastSeenAt  *time.Time `json:"last_seen_at"`
	Sessions    int        `json:"sessions"` // browsers signed in now
	Trips       int        `json:"trips"`
	Groups      int        `json:"groups"`
	Requested   int        `json:"requested"`    // destinations they were the first to ask for
	GoogleCalls int        `json:"google_calls"` // Google calls they caused this billing month
	IsAdmin     bool       `json:"is_admin" gorm:"-"`
}

type UserQuery struct {
	Q      string
	Sort   string // last_seen | created | trips | google
	Limit  int
	Offset int
	// CallsSince is the start of the Google billing month.
	CallsSince time.Time
}

// DayCount is one day (Vietnam time) of a chart; days without data are 0.
type DayCount struct {
	Day   string `json:"day"`
	Count int    `json:"count"`
}

type GoogleUser struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
	Calls int    `json:"calls"`
}

type TripStats struct {
	Created   int `json:"created"`
	Anonymous int `json:"anonymous"` // not attached to an account
	Groups    int `json:"groups"`
	CostNotes int `json:"cost_notes"`
	Payments  int `json:"payments"`
}

// GenerationGroup summarises itinerary generation by planner: llm, template or heuristic.
type GenerationGroup struct {
	Source       string  `json:"source"`
	Attempts     int     `json:"attempts"`
	Accepted     int     `json:"accepted"`
	AvgMs        int     `json:"avg_ms"`
	InputTokens  int64   `json:"input_tokens"`
	OutputTokens int64   `json:"output_tokens"`
	CostUSD      float64 `json:"cost_usd"`
}

type NamedCount struct {
	Name  string `json:"name"`
	Count int    `json:"count"`
}

type DestinationRank struct {
	Name      string `json:"name"`
	Requested bool   `json:"requested"`
	Trips     int    `json:"trips"`
}

// RequestQueue is the state of the destinations prepared on request.
type RequestQueue struct {
	Queued         int        `json:"queued"`
	Running        int        `json:"running"`
	Ready          int        `json:"ready"`
	Failed         int        `json:"failed"`
	OldestQueuedAt *time.Time `json:"oldest_queued_at"`
	ThisMonth      int        `json:"this_month"`
	MonthlyCap     int        `json:"monthly_cap" gorm:"-"`
}

type TrafficDay struct {
	Day          string `json:"day"`
	Requests     int    `json:"requests"`
	ClientErrors int    `json:"client_errors"` // 4xx
	ServerErrors int    `json:"server_errors"` // 5xx
}

type RouteStats struct {
	Method       string `json:"method"`
	Route        string `json:"route"`
	Requests     int    `json:"requests"`
	ClientErrors int    `json:"client_errors"`
	ServerErrors int    `json:"server_errors"`
	AvgMs        int    `json:"avg_ms"`
	MaxMs        int    `json:"max_ms"`
}

// DataHealth tells whether the worker keeps the Google data within its 30 days.
type DataHealth struct {
	Curated          int   `json:"curated"`            // published curated destinations
	StaleCurated     int   `json:"stale_curated"`      // not refreshed for over 30 days
	Places           int   `json:"places"`             // visible
	PlacesWithGoogle int   `json:"places_with_google"` // with Google data that may still be shown
	ExpiredSnapshots int   `json:"expired_snapshots"`  // must be deleted: the worker is not running
	NeedsReview      int   `json:"needs_review"`
	DatabaseBytes    int64 `json:"database_bytes"`
}

type RequestStat struct {
	Hour     time.Time
	Method   string
	Route    string
	Status   int
	Requests int
	TotalMs  int64
	MaxMs    int
}
