// Package entity holds the transport catalog of Epic 3: intercity routes, arrival points, local options and
// providers. Everything here is curated (permanent) except provider snapshots, which are Google content (≤ 30 days).
package entity

import "time"

type LocalizedText struct {
	Vi string `json:"vi"`
	En string `json:"en"`
}

// In returns the text for lang ("vi" | "en"), falling back to Vietnamese.
func (t LocalizedText) In(lang string) string {
	if lang == "en" && t.En != "" {
		return t.En
	}
	return t.Vi
}

type GeoPoint struct {
	Lat float64 `json:"lat"`
	Lng float64 `json:"lng"`
}

// Verification is the admin's "last verified" date of curated data (E3-S1); nil = never verified.
type Verification struct {
	VerifiedAt *time.Time
}
