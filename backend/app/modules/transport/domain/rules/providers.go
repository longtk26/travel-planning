package rules

import (
	"slices"
	"strings"

	"github.com/longtk26/travel-planning/backend/app/modules/transport/domain/entity"
)

// ProviderQuery is one Google Text Search used to discover rental providers in a destination (E3-S3).
type ProviderQuery struct {
	Type  entity.ProviderType
	Query string // the destination name is appended
}

// ProviderQueries run in this order; a business found by an earlier query keeps that type.
var ProviderQueries = []ProviderQuery{
	{Type: entity.ProviderMotorbikeRental, Query: "thuê xe máy"},
	{Type: entity.ProviderCarWithDriver, Query: "thuê xe du lịch có tài xế"},
	{Type: entity.ProviderCarRental, Query: "thuê xe ô tô tự lái"},
}

// Google types that are not rental shops even when they rent vehicles on the side.
var skippedBusinessTypes = []string{
	"lodging", "hotel", "hostel", "motel", "guest_house", "resort_hotel", "bed_and_breakfast", "inn",
	"car_dealer", "car_repair", "car_wash", "gas_station", "motorcycle_dealer", "motorcycle_repair", "parking",
}

// AcceptBusiness keeps open businesses we can contact that are not hotels, dealers or garages.
func AcceptBusiness(closedPermanently bool, phone, primaryType string) bool {
	if closedPermanently || DialNumber(phone) == "" {
		return false
	}
	return !slices.Contains(skippedBusinessTypes, primaryType)
}

// DialNumber keeps the digits of a Vietnamese phone number in national form ("+84 90 123 4567" → "0901234567").
// Returns "" when there are too few digits to call.
func DialNumber(phone string) string {
	var b strings.Builder
	for _, r := range phone {
		if r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	d := b.String()
	if strings.HasPrefix(d, "84") && len(d) >= 11 {
		d = "0" + d[2:]
	}
	if len(d) < 4 {
		return ""
	}
	return d
}

// IsMobile reports whether a national number is a Vietnamese mobile (Zalo accounts are tied to these).
func IsMobile(dial string) bool {
	if len(dial) != 10 || dial[0] != '0' {
		return false
	}
	switch dial[1] {
	case '3', '5', '7', '8', '9':
		return true
	}
	return false
}

// ZaloURL is the zalo.me chat link for an explicit Zalo number, else for a mobile phone; "" when neither.
func ZaloURL(zalo, phone string) string {
	if d := DialNumber(zalo); d != "" {
		return "https://zalo.me/" + d
	}
	if d := DialNumber(phone); IsMobile(d) {
		return "https://zalo.me/" + d
	}
	return ""
}

// providerPrior is the Bayesian prior for ranking providers by rating: an average of 4.3 worth 20 reviews.
const (
	providerPriorRating = 4.3
	providerPriorCount  = 20
)

// ProviderScore ranks directory entries: verified first, then a review-count-weighted rating.
func ProviderScore(verified bool, rating *float64, count *int) float64 {
	score := providerPriorRating
	if rating != nil && count != nil && *count > 0 {
		v := float64(*count)
		score = (v*(*rating) + providerPriorCount*providerPriorRating) / (v + providerPriorCount)
	}
	if verified {
		score += 10
	}
	return score
}
