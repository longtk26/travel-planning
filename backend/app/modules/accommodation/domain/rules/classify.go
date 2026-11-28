// Package rules holds the pure accommodation logic of Epic 4: classifying Google results, areas, price
// estimates, room splits and ranking. No I/O; everything is unit-tested.
package rules

import (
	"slices"
	"strings"

	"github.com/longtk26/travel-planning/backend/app/modules/accommodation/domain/entity"
)

// StayQuery is one Google Text Search used to discover places to stay of a type (the destination name is appended).
type StayQuery struct {
	Type  entity.StayType
	Query string
}

// StayQueries run in this order; a place found by an earlier query keeps that type unless Google's own type says
// otherwise (a "homestay" result typed as a hostel is a hostel).
var StayQueries = []StayQuery{
	{Type: entity.TypeHotel, Query: "khách sạn"},
	{Type: entity.TypeHomestay, Query: "homestay"},
	{Type: entity.TypeVilla, Query: "villa nguyên căn"},
	{Type: entity.TypeResort, Query: "resort"},
	{Type: entity.TypeHostel, Query: "hostel"},
	{Type: entity.TypeGlamping, Query: "glamping cắm trại"},
}

// Google primary types that are lodging, and the stay type they imply ("" = keep the query's type).
var lodgingTypes = map[string]entity.StayType{
	"lodging": "", "hotel": "", "motel": entity.TypeHotel, "inn": entity.TypeHomestay,
	"extended_stay_hotel": entity.TypeHotel, "resort_hotel": entity.TypeResort, "hostel": entity.TypeHostel,
	"guest_house": entity.TypeHomestay, "bed_and_breakfast": entity.TypeHomestay, "farmstay": entity.TypeHomestay,
	"private_guest_room": entity.TypeHomestay, "cottage": entity.TypeVilla, "campground": entity.TypeGlamping,
	"camping_cabin": entity.TypeGlamping,
}

// Words in a business name that state its type, checked in this order ("Hostel & Homestay" is a hostel).
var nameHints = []struct {
	word string
	t    entity.StayType
}{
	{"hostel", entity.TypeHostel}, {"glamping", entity.TypeGlamping}, {"villa", entity.TypeVilla},
	{"resort", entity.TypeResort}, {"homestay", entity.TypeHomestay},
}

// ClassifyStay keeps open lodging businesses and decides their type: a type word in the name wins, then Google's
// primary type, then the query that found it. Results whose primary type is something else (a restaurant or travel
// agency matching "homestay") are rejected; an unknown primary type is accepted only when "lodging" is among the
// place's types.
func ClassifyStay(queryType entity.StayType, name, primaryType string, types []string, closedPermanently bool) (entity.StayType, bool) {
	if closedPermanently {
		return "", false
	}
	implied, ok := lodgingTypes[primaryType]
	if !ok {
		if primaryType != "" || !slices.Contains(types, "lodging") {
			return "", false
		}
	}
	lower := strings.ToLower(name)
	for _, h := range nameHints {
		if strings.Contains(lower, h.word) {
			return h.t, true
		}
	}
	if implied != "" && !(queryType == entity.TypeVilla && implied == entity.TypeHomestay) {
		return implied, true
	}
	return queryType, true
}
