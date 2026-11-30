package entity

import "time"

// GoogleCall is one Google operation the app made, for the admin's usage page. It never holds what was asked (search
// text, place) nor Google's answer.
type GoogleCall struct {
	CalledAt  time.Time
	SKU       string
	Purpose   string
	Outcome   GoogleCallOutcome
	ErrorCode string // short code ("HTTP_503", "TIMEOUT"…), never a message or URL
	Attempts  int    // calls counted against the limit: the first one and every retry
	Duration  time.Duration
	UserID    string // the signed-in traveller whose action caused it; "" otherwise
}

type GoogleCallOutcome string

const (
	GoogleCallOK       GoogleCallOutcome = "ok"
	GoogleCallNotFound GoogleCallOutcome = "not_found"
	GoogleCallError    GoogleCallOutcome = "error"
	GoogleCallLimited  GoogleCallOutcome = "limited" // Google itself refused: its own quota or rate limit
)
