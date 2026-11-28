package rules

import (
	"net/url"
	"strconv"
	"strings"
)

// Booking channels (E4-S4). Without a partner API (E4-S6) these are search links prefilled with the stay's name,
// dates and guests; affiliate ids are added when configured.
const (
	ChannelAgoda     = "agoda"
	ChannelBooking   = "booking"
	ChannelTraveloka = "traveloka"
)

var Channels = []string{ChannelAgoda, ChannelBooking, ChannelTraveloka}

type BookingRequest struct {
	Name        string
	Destination string
	CheckIn     string // YYYY-MM-DD, "" = no dates
	CheckOut    string
	Adults      int
	Rooms       int
	Lang        string
}

type Affiliates struct {
	AgodaCID   string
	BookingAID string
}

// BookingURL builds the channel's search link. affiliate reports whether an affiliate id was added.
func BookingURL(channel string, r BookingRequest, aff Affiliates) (link string, affiliate, ok bool) {
	adults, rooms := strconv.Itoa(max(r.Adults, 1)), strconv.Itoa(max(r.Rooms, 1))
	search := strings.TrimSpace(r.Name + " " + r.Destination)
	switch channel {
	case ChannelBooking:
		q := url.Values{"ss": {search}, "group_adults": {adults}, "no_rooms": {rooms}}
		if r.CheckIn != "" && r.CheckOut != "" {
			q.Set("checkin", r.CheckIn)
			q.Set("checkout", r.CheckOut)
		}
		if r.Lang == "vi" {
			q.Set("lang", "vi")
		}
		if aff.BookingAID != "" {
			q.Set("aid", aff.BookingAID)
		}
		return "https://www.booking.com/searchresults.html?" + q.Encode(), aff.BookingAID != "", true
	case ChannelAgoda:
		q := url.Values{"textToSearch": {search}, "adults": {adults}, "rooms": {rooms}}
		if r.CheckIn != "" && r.CheckOut != "" {
			q.Set("checkIn", r.CheckIn)
			q.Set("checkOut", r.CheckOut)
		}
		if aff.AgodaCID != "" {
			q.Set("cid", aff.AgodaCID)
		}
		return "https://www.agoda.com/search?" + q.Encode(), aff.AgodaCID != "", true
	case ChannelTraveloka:
		// No documented search parameters: the hotel home page of the right locale.
		if r.Lang == "en" {
			return "https://www.traveloka.com/en-vn/hotel", false, true
		}
		return "https://www.traveloka.com/vi-vn/hotel", false, true
	}
	return "", false, false
}
