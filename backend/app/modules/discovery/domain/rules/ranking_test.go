package rules

import (
	"math"
	"testing"
	"time"
)

func ptr[T any](v T) *T { return &v }

var now = time.Date(2026, 11, 27, 9, 0, 0, 0, time.UTC)

func cafeGroup() []RankingInput {
	return []RankingInput{
		{PlaceID: "five-star-few", Rating: ptr(5.0), ReviewCount: 3},
		{PlaceID: "popular", Rating: ptr(4.6), ReviewCount: 12000},
		{PlaceID: "decent", Rating: ptr(4.3), ReviewCount: 800},
		{PlaceID: "good", Rating: ptr(4.5), ReviewCount: 2500},
		{PlaceID: "ok", Rating: ptr(4.0), ReviewCount: 150},
	}
}

func TestPercentileInterpolates(t *testing.T) {
	got := Percentile([]float64{12000, 3, 800, 150, 2500}, 70)
	// sorted [3 150 800 2500 12000], rank 2.8 → 800 + 0.8·1700
	if math.Abs(got-2160) > 1e-9 {
		t.Fatalf("p70 = %v, want 2160", got)
	}
}

func TestFewReviewsFiveStarRanksBelowManyReviewsFourSix(t *testing.T) {
	scores := ScoreGroup(cafeGroup(), DefaultRankingParams(), now)

	few, popular := scores["five-star-few"], scores["popular"]
	if few.Final >= popular.Final {
		t.Fatalf("5.0★ with 3 reviews (%.4f) must rank below 4.6★ with 12000 reviews (%.4f)", few.Final, popular.Final)
	}
	if few.Eligible {
		t.Error("place with 3 reviews must not be eligible for auto-recommendation without boost")
	}
	if !popular.Eligible {
		t.Error("place with 12000 reviews must be eligible")
	}
	if few.MeanRating != popular.MeanRating || math.Abs(popular.Confidence-2160) > 1e-9 {
		t.Errorf("breakdown should share category priors, got C=%v m=%v", popular.MeanRating, popular.Confidence)
	}
}

func TestEditorialBoostRaisesScoreAndUnlocksEligibility(t *testing.T) {
	group := cafeGroup()
	group[0].EditorialBoost = 2
	params := DefaultRankingParams()
	scores := ScoreGroup(group, params, now)

	boosted := scores["five-star-few"]
	if !boosted.Eligible {
		t.Fatal("editorial_boost > 0 must make a low-review place eligible")
	}
	if want := boosted.WeightedRating + 2*params.BoostStep; math.Abs(boosted.Final-want) > 1e-9 {
		t.Fatalf("final = %v, want weighted + boost = %v", boosted.Final, want)
	}

	group[0].EditorialBoost = -1
	demoted := ScoreGroup(group, params, now)["five-star-few"]
	if demoted.Final >= demoted.WeightedRating {
		t.Fatal("negative boost must lower the score")
	}
}

func TestHiddenPlaceIsNeverEligibleAndDoesNotSkewPriors(t *testing.T) {
	group := cafeGroup()
	baseline := ScoreGroup(group, DefaultRankingParams(), now)["popular"]

	group = append(group, RankingInput{PlaceID: "hidden", Rating: ptr(1.0), ReviewCount: 50000, EditorialBoost: 2, Hidden: true})
	scores := ScoreGroup(group, DefaultRankingParams(), now)

	if scores["hidden"].Eligible {
		t.Fatal("hidden place must not be eligible, even with boost")
	}
	if scores["popular"].MeanRating != baseline.MeanRating || scores["popular"].Confidence != baseline.Confidence {
		t.Fatal("hidden places must be excluded from category priors")
	}
}

func TestPlaceWithoutGoogleDataGetsCategoryPrior(t *testing.T) {
	group := append(cafeGroup(), RankingInput{PlaceID: "curated-only"})
	scores := ScoreGroup(group, DefaultRankingParams(), now)

	curated := scores["curated-only"]
	if curated.WeightedRating != curated.MeanRating {
		t.Fatalf("weighted rating = %v, want category mean %v", curated.WeightedRating, curated.MeanRating)
	}
	if curated.Eligible {
		t.Fatal("place without reviews must not be eligible without boost")
	}
}

func TestEmptyCategoryDoesNotDivideByZero(t *testing.T) {
	scores := ScoreGroup([]RankingInput{{PlaceID: "a"}}, DefaultRankingParams(), now)
	if s := scores["a"]; math.IsNaN(s.Final) || s.Final != 0 {
		t.Fatalf("final = %v, want 0", s.Final)
	}
}
