package entity

import "time"

type TemplateStatus string

const (
	TemplateDraft     TemplateStatus = "draft"     // failed validation or has unresolved places
	TemplatePublished TemplateStatus = "published" // used as a generation fallback
)

// Template is a curated, proven itinerary for one destination and duration (E2-S2).
// Items reference places by search key (diacritic-free name) so a template survives Google re-discovery.
type Template struct {
	ID            string
	Slug          string
	DestinationID string
	Days          int
	Nights        int
	Name          LocalizedText
	Description   LocalizedText
	Pace          Pace
	Interests     []string
	Items         []TemplateItem
	Status        TemplateStatus
	Issues        []string // why it is a draft (unresolved place, validator violations)
	UpdatedAt     time.Time
}

type TemplateItem struct {
	Day       int           `json:"day"`  // 1-based
	Kind      string        `json:"kind"` // activity | breakfast | lunch | dinner
	PlaceKey  string        `json:"place_key"`
	NotBefore string        `json:"not_before,omitempty"` // "HH:MM", e.g. a sunrise spot
	Note      LocalizedText `json:"note"`

	PlaceID *string `json:"place_id,omitempty"` // resolved when seeded
}
