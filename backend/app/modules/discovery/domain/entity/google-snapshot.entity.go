package entity

import "time"

const BusinessStatusClosedPermanently = "CLOSED_PERMANENTLY"

// GoogleSnapshot is cached Google Places content for one place.
// Google Maps Platform terms allow caching it for at most 30 days (ExpiresAt).
type GoogleSnapshot struct {
	Rating          *float64
	UserRatingCount *int
	PriceLevel      *string
	BusinessStatus  *string
	OpeningHours    *OpeningHours
	Location        *GeoPoint
	Photos          []PhotoRef
	FetchedAt       time.Time
	ExpiresAt       time.Time
}

// OpeningHours mirrors Google's regularOpeningHours. Day 0 is Sunday.
type OpeningHours struct {
	Periods             []OpeningPeriod `json:"periods"`
	WeekdayDescriptions []string        `json:"weekday_descriptions"`
}

type OpeningPeriod struct {
	Open  DayTime  `json:"open"`
	Close *DayTime `json:"close,omitempty"` // nil with Open = Sunday 00:00 means open 24/7
}

type DayTime struct {
	Day    int `json:"day"`
	Hour   int `json:"hour"`
	Minute int `json:"minute"`
}

// WeeklyInterval is an opening interval in minutes since Sunday 00:00 (local time): [OpenMinute, CloseMinute).
type WeeklyInterval struct {
	OpenMinute  int
	CloseMinute int
}

type PhotoRef struct {
	Name               string              `json:"name"` // "places/{placeId}/photos/{photoId}"
	WidthPx            int                 `json:"width_px"`
	HeightPx           int                 `json:"height_px"`
	AuthorAttributions []AuthorAttribution `json:"author_attributions"`
}

type AuthorAttribution struct {
	DisplayName string `json:"display_name"`
	URI         string `json:"uri"`
	PhotoURI    string `json:"photo_uri"`
}
