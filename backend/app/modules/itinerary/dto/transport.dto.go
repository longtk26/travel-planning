package dto

import transportin "github.com/longtk26/travel-planning/backend/app/modules/transport/ports/in"

// Epic 3: the trip's transport choice and the transport page.

type RouteChoiceDto struct {
	RouteID    string `json:"route_id" binding:"required,uuid"`
	DepartTime string `json:"depart_time" binding:"required,datetime=15:04"` // a typical departure or the traveller's own
}

// SaveTransportDto replaces the whole choice; null/empty = not chosen.
type SaveTransportDto struct {
	Outbound        *RouteChoiceDto `json:"outbound"`
	Return          *RouteChoiceDto `json:"return"`
	ArrivalTransfer string          `json:"arrival_transfer" binding:"omitempty,oneof=shuttle_bus operator_shuttle taxi ride_hailing hotel_pickup walk"`
	LocalMode       string          `json:"local_mode" binding:"omitempty,oneof=ride_hailing taxi motorbike_rental car_with_driver"`
	Lang            string          `json:"lang" binding:"omitempty,oneof=vi en"`
}

type TransportChoiceDto struct {
	OutboundRouteID    *string `json:"outbound_route_id"`
	OutboundDepartTime *string `json:"outbound_depart_time"`
	ReturnRouteID      *string `json:"return_route_id"`
	ReturnDepartTime   *string `json:"return_depart_time"`
	ArrivalTransfer    string  `json:"arrival_transfer"`
	LocalMode          string  `json:"local_mode"`           // the traveller's choice; "" = not chosen
	EffectiveLocalMode string  `json:"effective_local_mode"` // what estimates use
	ArriveBlockMin     int     `json:"arrive_block_min"`
	DepartBlockMin     int     `json:"depart_block_min"`
}

type ArrivalPointRefDto struct {
	Name string `json:"name"`
	Kind string `json:"kind"`
}

// ItemTransportDto details the day-1 arrival and last-day departure items with the chosen intercity transport.
type ItemTransportDto struct {
	Mode            string                `json:"mode"`
	Title           string                `json:"title"`
	Providers       []string              `json:"providers"`
	DepartTime      string                `json:"depart_time"` // scheduled departure (from the origin when arriving)
	ArriveTime      string                `json:"arrive_time"`
	DayOffset       int                   `json:"day_offset"` // arrival: days after the departure (1 = overnight)
	Point           *ArrivalPointRefDto   `json:"point"`
	Transfer        *transportin.Transfer `json:"transfer"` // E3-S5: to town on arrival, to the station on departure
	BoardingLeadMin int                   `json:"boarding_lead_min"`
}

// TripTransportInfoDto is the transport part of the trip page: how legs are booked (E3-S4) and the local estimate.
type TripTransportInfoDto struct {
	LocalMode   string                     `json:"local_mode"` // effective
	LocalChosen bool                       `json:"local_chosen"`
	Local       *transportin.LocalEstimate `json:"local"`
	RideApps    []transportin.Provider     `json:"ride_apps"`
	Taxis       []transportin.Provider     `json:"taxis"`
}

// TripTransportDto is the trip's transport page: the guide for its origin, local estimates with the itinerary's
// distances, and the current choice (inside trip).
type TripTransportDto struct {
	Trip    TripDto                     `json:"trip"`
	Guide   transportin.Guide           `json:"guide"`
	Local   []transportin.LocalEstimate `json:"local"`
	HasPlan bool                        `json:"has_plan"`
}
