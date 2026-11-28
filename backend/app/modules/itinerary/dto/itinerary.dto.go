package dto

import "time"

// SaveItineraryDto replaces the whole itinerary (E2-S6). base_version must be the version the edit was made on.
// Days listed in reflow_days are re-timed in the given order (after a drag & drop) keeping durations.
type SaveItineraryDto struct {
	BaseVersion int          `json:"base_version" binding:"min=0"`
	Days        []SaveDayDto `json:"days" binding:"required,max=10,dive"`
	ReflowDays  []int        `json:"reflow_days" binding:"max=10,dive,min=0,max=9"`
	Lang        string       `json:"lang" binding:"omitempty,oneof=vi en"`
}

type SaveDayDto struct {
	Items []SaveItemDto `json:"items" binding:"max=40,dive"`
}

type SaveItemDto struct {
	ID         string   `json:"id" binding:"omitempty,uuid"` // empty = new item
	Type       string   `json:"type" binding:"required,oneof=activity meal transport accommodation free_time custom"`
	Kind       string   `json:"kind" binding:"omitempty,oneof=breakfast lunch dinner arrive depart check_in check_out"`
	StartMin   int      `json:"start_min" binding:"min=0,max=1440"`
	EndMin     int      `json:"end_min" binding:"min=0,max=1440"`
	PlaceID    *string  `json:"place_id" binding:"omitempty,uuid"`
	Title      string   `json:"title" binding:"max=200"`
	NoteVi     string   `json:"note_vi" binding:"max=500"`
	NoteEn     string   `json:"note_en" binding:"max=500"`
	Lat        *float64 `json:"lat" binding:"omitempty,latitude"`
	Lng        *float64 `json:"lng" binding:"omitempty,longitude"`
	CostMinVnd *int64   `json:"cost_min_vnd" binding:"omitempty,min=0,max=1000000000"`
	CostMaxVnd *int64   `json:"cost_max_vnd" binding:"omitempty,min=0,max=1000000000"`
	Locked     bool     `json:"locked"`
}

type VersionDto struct {
	Version   int       `json:"version"`
	Reason    string    `json:"reason"`
	Source    *string   `json:"source"`
	ItemCount int       `json:"item_count"`
	Current   bool      `json:"current"`
	CreatedAt time.Time `json:"created_at"`
}

type VersionListDto struct {
	Items []VersionDto `json:"items"`
}

// PlaceSuggestionDto is a swap alternative (E2-S7).
type PlaceSuggestionDto struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Category    string   `json:"category"`
	Area        string   `json:"area,omitempty"`
	Rating      *float64 `json:"rating"`
	RatingCount *int     `json:"rating_count"`
	DistanceM   *int     `json:"distance_m"` // from the previous stop
	Note        string   `json:"note"`
}

type SuggestionListDto struct {
	Items       []PlaceSuggestionDto `json:"items"`
	Attribution *AttributionDto      `json:"attribution"`
}

// TemplateSeedDto is one entry of seeds/itinerary-templates.json (E2-S2; admin authoring comes with Epic 8).
type TemplateSeedDto struct {
	Slug          string                `json:"slug"`
	Destination   string                `json:"destination"`
	Days          int                   `json:"days"`
	Nights        int                   `json:"nights"`
	NameVi        string                `json:"name_vi"`
	NameEn        string                `json:"name_en"`
	DescriptionVi string                `json:"description_vi"`
	DescriptionEn string                `json:"description_en"`
	Pace          string                `json:"pace"`
	Interests     []string              `json:"interests"`
	Items         []TemplateItemSeedDto `json:"items"`
}

type TemplateItemSeedDto struct {
	Day       int    `json:"day"`
	Kind      string `json:"kind"` // activity | breakfast | lunch | dinner
	Place     string `json:"place"`
	NotBefore string `json:"not_before,omitempty"`
	NoteVi    string `json:"note_vi"`
	NoteEn    string `json:"note_en"`
}

type TemplateSeedResultDto struct {
	Slug      string   `json:"slug"`
	Created   bool     `json:"created"`
	Published bool     `json:"published"`
	Issues    []string `json:"issues"`
}
