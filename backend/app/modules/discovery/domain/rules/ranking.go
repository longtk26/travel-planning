package rules

import (
	"math"
	"slices"
	"time"

	"github.com/longtk26/travel-planning/backend/app/modules/discovery/domain/entity"
)

// RankingParams configures the Bayesian weighted rating (E1-S5).
type RankingParams struct {
	MinReviewCount        int     // below this, a place is not auto-recommended unless editorial_boost > 0
	ReviewCountPercentile float64 // m = this percentile of review counts in the destination + category
	BoostStep             float64 // score added per editorial_boost point
}

func DefaultRankingParams() RankingParams {
	return RankingParams{MinReviewCount: 30, ReviewCountPercentile: 70, BoostStep: 0.25}
}

type RankingInput struct {
	PlaceID        string
	Rating         *float64 // nil when there is no live Google snapshot
	ReviewCount    int
	EditorialBoost int
	Hidden         bool
}

// CategoryStats are the priors for one destination + category: C (mean rating) and m (confidence).
type CategoryStats struct {
	MeanRating float64
	Confidence float64
}

// ComputeCategoryStats derives C and m from visible places that have a rating.
func ComputeCategoryStats(inputs []RankingInput, percentile float64) CategoryStats {
	var sum float64
	counts := make([]float64, 0, len(inputs))
	for _, in := range inputs {
		if in.Hidden || in.Rating == nil || in.ReviewCount <= 0 {
			continue
		}
		sum += *in.Rating
		counts = append(counts, float64(in.ReviewCount))
	}
	if len(counts) == 0 {
		return CategoryStats{}
	}
	return CategoryStats{
		MeanRating: sum / float64(len(counts)),
		Confidence: Percentile(counts, percentile),
	}
}

// Percentile returns the p-th percentile (0–100) using linear interpolation between closest ranks.
func Percentile(values []float64, p float64) float64 {
	if len(values) == 0 {
		return 0
	}
	sorted := slices.Clone(values)
	slices.Sort(sorted)
	p = math.Max(0, math.Min(100, p))
	rank := p / 100 * float64(len(sorted)-1)
	lo, hi := int(math.Floor(rank)), int(math.Ceil(rank))
	return sorted[lo] + (sorted[hi]-sorted[lo])*(rank-float64(lo))
}

// WeightedRating = (v/(v+m))·R + (m/(v+m))·C.
func WeightedRating(rating float64, reviewCount int, stats CategoryStats) float64 {
	v, m := float64(reviewCount), stats.Confidence
	if v+m == 0 {
		return stats.MeanRating
	}
	return (v/(v+m))*rating + (m/(v+m))*stats.MeanRating
}

// ScorePlace computes the final score: weighted rating adjusted by editorial boost.
// Places without Google data get the category prior C; hidden places are never eligible.
func ScorePlace(in RankingInput, stats CategoryStats, params RankingParams, now time.Time) entity.PlaceScore {
	var rating float64
	reviews := 0
	if in.Rating != nil && in.ReviewCount > 0 {
		rating, reviews = *in.Rating, in.ReviewCount
	}
	weighted := WeightedRating(rating, reviews, stats)
	return entity.PlaceScore{
		Rating:         in.Rating,
		ReviewCount:    reviews,
		MeanRating:     stats.MeanRating,
		Confidence:     stats.Confidence,
		WeightedRating: weighted,
		EditorialBoost: in.EditorialBoost,
		Final:          weighted + float64(in.EditorialBoost)*params.BoostStep,
		Eligible:       !in.Hidden && (reviews >= params.MinReviewCount || in.EditorialBoost > 0),
		ComputedAt:     now,
	}
}

// ScoreGroup scores places that share a destination + category, keyed by place ID.
func ScoreGroup(inputs []RankingInput, params RankingParams, now time.Time) map[string]entity.PlaceScore {
	stats := ComputeCategoryStats(inputs, params.ReviewCountPercentile)
	scores := make(map[string]entity.PlaceScore, len(inputs))
	for _, in := range inputs {
		scores[in.PlaceID] = ScorePlace(in, stats, params, now)
	}
	return scores
}
