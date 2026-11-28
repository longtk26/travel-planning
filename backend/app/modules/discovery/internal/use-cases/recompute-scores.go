package usecases

import (
	"context"
	"errors"
	"fmt"
	"maps"

	"github.com/longtk26/travel-planning/backend/app/modules/discovery/domain"
	"github.com/longtk26/travel-planning/backend/app/modules/discovery/domain/entity"
	"github.com/longtk26/travel-planning/backend/app/modules/discovery/domain/rules"
)

// RecomputeScores recomputes ranking scores for one destination, or all when slug is empty (E1-S5).
func (uc *DiscoveryUseCases) RecomputeScores(ctx context.Context, destinationSlug string) error {
	if destinationSlug == "" {
		return uc.recomputeAll(ctx)
	}
	d, err := uc.destinations.FindBySlug(ctx, destinationSlug)
	if errors.Is(err, domain.ErrNotFound) {
		return fmt.Errorf("destination %q not found", destinationSlug)
	}
	if err != nil {
		return err
	}
	return uc.recomputeDestination(ctx, d.ID)
}

func (uc *DiscoveryUseCases) recomputeAll(ctx context.Context) error {
	destinations, err := uc.destinations.List(ctx, domain.DestinationFilter{})
	if err != nil {
		return err
	}
	for _, d := range destinations {
		if err := uc.recomputeDestination(ctx, d.ID); err != nil {
			return fmt.Errorf("destination %s: %w", d.Slug, err)
		}
	}
	return nil
}

// recomputeDestination scores places per category, so C and m come from the same destination + category.
func (uc *DiscoveryUseCases) recomputeDestination(ctx context.Context, destinationID string) error {
	now := uc.now()
	places, err := uc.places.ListForScoring(ctx, destinationID, now)
	if err != nil {
		return err
	}

	byCategory := map[entity.PlaceCategory][]rules.RankingInput{}
	for _, p := range places {
		input := rules.RankingInput{PlaceID: p.ID, EditorialBoost: p.EditorialBoost, Hidden: p.Hidden}
		if s := p.Snapshot; s != nil {
			input.Rating = s.Rating
			if s.UserRatingCount != nil {
				input.ReviewCount = *s.UserRatingCount
			}
		}
		byCategory[p.Category] = append(byCategory[p.Category], input)
	}

	scores := make(map[string]entity.PlaceScore, len(places))
	for _, group := range byCategory {
		maps.Copy(scores, rules.ScoreGroup(group, uc.settings.Ranking, now))
	}
	return uc.tx.Execute(ctx, func(txCtx context.Context) error {
		return uc.places.SaveScores(txCtx, scores)
	})
}
