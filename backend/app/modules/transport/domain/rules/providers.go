package rules

import (
	"slices"

	"github.com/longtk26/travel-planning/backend/pkg/vnphone"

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

// DialNumber, IsMobile and ZaloURL live in pkg/vnphone (shared with accommodation, Epic 4).
var (
	DialNumber = vnphone.Dial
	IsMobile   = vnphone.IsMobile
	ZaloURL    = vnphone.ZaloURL
)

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
