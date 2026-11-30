package entity

import "time"

type ItemType string

const (
	ItemActivity      ItemType = "activity"
	ItemMeal          ItemType = "meal"
	ItemTransport     ItemType = "transport"     // intercity arrival/departure (Epic 3 fills in the mode)
	ItemAccommodation ItemType = "accommodation" // check-in / check-out (Epic 4 fills in the stay)
	ItemFreeTime      ItemType = "free_time"
	ItemCustom        ItemType = "custom" // free text added by the traveller, optional location
)

func (t ItemType) IsValid() bool {
	switch t {
	case ItemActivity, ItemMeal, ItemTransport, ItemAccommodation, ItemFreeTime, ItemCustom:
		return true
	}
	return false
}

// Item kinds refine a type.
const (
	KindBreakfast = "breakfast" // meal
	KindLunch     = "lunch"
	KindDinner    = "dinner"
	KindArrive    = "arrive" // transport
	KindDepart    = "depart"
	KindCheckIn   = "check_in" // accommodation
	KindCheckOut  = "check_out"
)

type GeoPoint struct {
	Lat float64 `json:"lat"`
	Lng float64 `json:"lng"`
}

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

// Item is one time block. Times are minutes since midnight of the day, local to the destination.
//
// Google content is never stored here: a place item keeps only PlaceID; its name, location and hours are read
// live from the catalog. Title and Location are the traveller's own text/pin for custom items.
type Item struct {
	ID         string        `json:"id"`
	Type       ItemType      `json:"type"`
	Kind       string        `json:"kind,omitempty"`
	StartMin   int           `json:"start_min"`
	EndMin     int           `json:"end_min"`
	PlaceID    *string       `json:"place_id,omitempty"`
	Title      string        `json:"title,omitempty"`
	Note       LocalizedText `json:"note"`
	Location   *GeoPoint     `json:"location,omitempty"`
	CostMinVnd *int64        `json:"cost_min_vnd,omitempty"` // per person; set = overrides the estimate
	CostMaxVnd *int64        `json:"cost_max_vnd,omitempty"`
	Locked     bool          `json:"locked"`
}

func (i *Item) DurationMin() int { return i.EndMin - i.StartMin }

type Day struct {
	Index int    `json:"index"`
	Items []Item `json:"items"`
}

type Itinerary struct {
	TripID  string
	Version int
	Days    []Day
}

type VersionReason string

const (
	ReasonGenerate      VersionReason = "generate"
	ReasonRegenerateDay VersionReason = "regenerate_day"
	ReasonEdit          VersionReason = "edit"
	ReasonRestore       VersionReason = "restore"
)

// ItineraryVersion is a full copy of the itinerary after a change (the last N are kept for undo/history).
type ItineraryVersion struct {
	TripID    string
	Version   int
	Reason    VersionReason
	Source    *GenerationSource
	Days      []Day
	CreatedAt time.Time
}
