// Package vntime holds the product timezone (Asia/Ho_Chi_Minh).
package vntime

import (
	"time"
	_ "time/tzdata" // embed tz database so the location loads in minimal containers
)

var Location = func() *time.Location {
	loc, err := time.LoadLocation("Asia/Ho_Chi_Minh")
	if err != nil {
		return time.FixedZone("ICT", 7*60*60)
	}
	return loc
}()

// Today returns midnight of t's calendar day in Vietnam.
func Today(t time.Time) time.Time {
	local := t.In(Location)
	return time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, Location)
}
