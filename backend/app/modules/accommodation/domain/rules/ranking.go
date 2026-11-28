package rules

import (
	"math"
	"slices"

	"github.com/longtk26/travel-planning/backend/app/modules/accommodation/domain/entity"
)

// RatingStats are the Bayesian prior of a destination's stays (README §3.1, the same formula as Epic 1):
// C = mean rating, M = 60th percentile of review counts.
type RatingStats struct {
	C float64
	M float64
}

func ComputeStats(stays []entity.Stay) RatingStats {
	var sum float64
	var counts []int
	for i := range stays {
		r, n := stays[i].Rating()
		if r != nil && n != nil && *n > 0 {
			sum += *r
			counts = append(counts, *n)
		}
	}
	if len(counts) == 0 {
		return RatingStats{C: 4.2, M: 50}
	}
	slices.Sort(counts)
	m := float64(counts[int(math.Floor(float64(len(counts)-1)*0.6))])
	return RatingStats{C: sum / float64(len(counts)), M: max(m, 30)}
}

// unratedPenalty: a stay nobody has reviewed is less certain than an average one.
const unratedPenalty = 0.4

// WeightedRating: a 5.0 with 3 reviews must not beat a 4.6 with 12,000.
func WeightedRating(r *float64, n *int, s RatingStats) float64 {
	if r == nil || n == nil || *n <= 0 {
		return s.C - unratedPenalty
	}
	v := float64(*n)
	return v/(v+s.M)*(*r) + s.M/(v+s.M)*s.C
}

// TripFit describes the trip a stay is ranked for.
type TripFit struct {
	PartySize int
	Budget    entity.BudgetTier
	BestAreas map[string]int   // area code → rank (1 = least travel); empty without an itinerary
	Centroid  *entity.GeoPoint // of the itinerary's stops
}

// Score ranks a stay for a trip (E4-S2): weighted rating, editorial boost, then fit to budget, group and the
// itinerary's areas. Returns the score and the reason codes behind the fit.
func Score(s *entity.Stay, tier entity.BudgetTier, stats RatingStats, fit TripFit) (float64, []string) {
	r, n := s.Rating()
	score := WeightedRating(r, n, stats) + 0.1*float64(s.EditorialBoost)
	var reasons []string
	if r != nil && n != nil && *n >= int(stats.M) && *r >= 4.5 {
		reasons = append(reasons, "highly_rated")
	}

	if tier != "" && fit.Budget != "" {
		gap := tierIndex(tier) - tierIndex(fit.Budget)
		switch {
		case gap == 0:
			score += 0.3
			reasons = append(reasons, "budget_fit")
		case gap > 1 || gap < -1:
			score -= 0.4
		case gap > 0:
			score -= 0.2 // a step above the budget hurts more than a step below
		}
	}

	switch {
	case fit.PartySize >= 6 && s.Type == entity.TypeVilla:
		score += 0.35
		reasons = append(reasons, "fits_group")
	case fit.PartySize >= 6 && s.Type == entity.TypeHostel:
		score -= 0.5
	case fit.PartySize <= 2 && fit.Budget == entity.TierBudget && (s.Type == entity.TypeHostel || s.Type == entity.TypeHomestay):
		score += 0.15
	case fit.Budget == entity.TierPremium && (s.Type == entity.TypeResort || s.Type == entity.TypeVilla):
		score += 0.2
	case fit.Budget == entity.TierPremium && s.Type == entity.TypeHostel:
		score -= 0.4
	}

	if rank, ok := fit.BestAreas[s.AreaCode]; ok && s.AreaCode != "" {
		switch rank {
		case 1:
			score += 0.3
			reasons = append(reasons, "area_fit")
		case 2:
			score += 0.15
		}
	}
	if fit.Centroid != nil {
		if loc := s.Location(); loc != nil {
			if d := distKm(*loc, *fit.Centroid); d > 3 {
				score -= min(0.05*(d-3), 0.5)
			}
		}
	}
	return score, reasons
}

func tierIndex(t entity.BudgetTier) int { return slices.Index(entity.Tiers, t) }
