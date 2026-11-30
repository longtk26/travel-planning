package rules

import "time"

// Google Maps Platform bills, and resets the monthly free usage caps, by calendar month in Pacific Time.
// Counting usage by Vietnam date would start a new month ~15 hours early and overshoot the old month's cap.
var googleBillingLocation = func() *time.Location {
	loc, err := time.LoadLocation("America/Los_Angeles") // tzdata is embedded via pkg/vntime
	if err != nil {
		return time.FixedZone("PST", -8*60*60)
	}
	return loc
}()

// GoogleBillingDay returns midnight of t's calendar day in Google's billing timezone.
func GoogleBillingDay(t time.Time) time.Time {
	local := t.In(googleBillingLocation)
	return time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, googleBillingLocation)
}

// NextGoogleBillingDay is when the daily budgets reset.
func NextGoogleBillingDay(t time.Time) time.Time {
	d := GoogleBillingDay(t)
	return time.Date(d.Year(), d.Month(), d.Day()+1, 0, 0, 0, 0, googleBillingLocation)
}

// NextGoogleBillingMonth is when the monthly caps reset.
func NextGoogleBillingMonth(t time.Time) time.Time {
	d := GoogleBillingDay(t)
	return time.Date(d.Year(), d.Month()+1, 1, 0, 0, 0, 0, googleBillingLocation)
}
