package dto

import stayin "github.com/longtk26/travel-planning/backend/app/modules/accommodation/ports/in"

// Epic 4: the trip's place to stay.

type StayFilterDto struct {
	Area string `form:"area" binding:"omitempty,max=60"`
	Type string `form:"type" binding:"omitempty,oneof=hotel homestay villa hostel resort glamping"`
	Lang string `form:"lang" binding:"omitempty,oneof=vi en"`
}

// SaveStayDto replaces the choice; a null accommodation_id clears it.
type SaveStayDto struct {
	AccommodationID *string `json:"accommodation_id" binding:"omitempty,uuid"`
	RoomOption      string  `json:"room_option" binding:"omitempty,oneof=doubles families mixed dorm privates whole"`
	Booked          bool    `json:"booked"`
	ActualTotalVnd  *int64  `json:"actual_total_vnd" binding:"omitempty,min=0,max=2000000000"` // all nights, as paid
	Lang            string  `json:"lang" binding:"omitempty,oneof=vi en"`
}

type StayChoiceDto struct {
	AccommodationID *string `json:"accommodation_id"`
	RoomOption      string  `json:"room_option"`
	Booked          bool    `json:"booked"`
	ActualTotalVnd  *int64  `json:"actual_total_vnd"`
}

// ItemStayDto names the stay on check-in / check-out items.
type ItemStayDto struct {
	ID   string          `json:"id"`
	Name string          `json:"name"`
	Type string          `json:"type"`
	Area *stayin.AreaRef `json:"area"`
}

// TripStayInfoDto is the stay part of the trip page: the chosen stay, or the top 3 to pick from (E4-S2).
type TripStayInfoDto struct {
	Available bool               `json:"available"` // false on a trip without nights
	Selected  *stayin.Stay       `json:"selected"`
	Option    *stayin.RoomOption `json:"option"` // the chosen (or recommended) room split
	Booked    bool               `json:"booked"`
	Actual    *int64             `json:"actual_total_vnd"`
	Top       []stayin.Stay      `json:"top"`
}

// TripStayDto is the trip's "where to stay" page.
type TripStayDto struct {
	Trip           TripDto               `json:"trip"`
	Recommendation stayin.Recommendation `json:"recommendation"`
	Selected       *stayin.Stay          `json:"selected"`
	HasPlan        bool                  `json:"has_plan"`
	// After a save: days that no longer fit once travel to and from the stay is counted (hard violations); the
	// traveller can regenerate them.
	OverfullDays []int `json:"overfull_days"`
}
