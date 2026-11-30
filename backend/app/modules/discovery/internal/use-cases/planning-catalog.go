package usecases

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/longtk26/travel-planning/backend/app/modules/discovery/domain"
	"github.com/longtk26/travel-planning/backend/app/modules/discovery/domain/entity"
	"github.com/longtk26/travel-planning/backend/app/modules/discovery/domain/rules"
	discoveryin "github.com/longtk26/travel-planning/backend/app/modules/discovery/ports/in"
)

var _ discoveryin.IPlaceCatalog = (*DiscoveryUseCases)(nil)

func (uc *DiscoveryUseCases) FindPlanningDestination(ctx context.Context, slug string) (discoveryin.PlanningDestination, error) {
	d, err := uc.destinations.FindBySlug(ctx, slug)
	return uc.planningDestination(ctx, d, err)
}

func (uc *DiscoveryUseCases) FindPlanningDestinationByID(ctx context.Context, id string) (discoveryin.PlanningDestination, error) {
	if _, err := uuid.Parse(id); err != nil {
		return discoveryin.PlanningDestination{}, discoveryin.ErrDestinationNotFound
	}
	d, err := uc.destinations.FindByID(ctx, id)
	return uc.planningDestination(ctx, d, err)
}

// planningDestination: a destination prepared on request can be planned once its places are ready.
func (uc *DiscoveryUseCases) planningDestination(ctx context.Context, d *entity.Destination, err error) (discoveryin.PlanningDestination, error) {
	if errors.Is(err, domain.ErrNotFound) {
		return discoveryin.PlanningDestination{}, discoveryin.ErrDestinationNotFound
	}
	if err != nil {
		return discoveryin.PlanningDestination{}, err
	}
	if d.Status != entity.DestinationPublished {
		return discoveryin.PlanningDestination{}, discoveryin.ErrDestinationNotFound
	}
	if d.IsRequested() {
		req, err := uc.destinations.FindRequest(ctx, d.ID)
		if err != nil && !errors.Is(err, domain.ErrNotFound) {
			return discoveryin.PlanningDestination{}, err
		}
		if req != nil && req.PrepState != entity.PrepReady {
			return discoveryin.PlanningDestination{}, discoveryin.ErrDestinationNotFound
		}
	}
	return discoveryin.PlanningDestination{ID: d.ID, Slug: d.Slug, SlugEn: d.SlugEn, NameVi: d.Name.Vi, NameEn: d.Name.En,
		Requested: d.IsRequested(), Abroad: !d.InVietnam(), CountryCode: d.CountryCode}, nil
}

func (uc *DiscoveryUseCases) ListPlanningPlaces(ctx context.Context, destinationID string) ([]discoveryin.PlanningPlace, error) {
	places, err := uc.places.ListForScoring(ctx, destinationID, uc.now())
	if err != nil {
		return nil, err
	}
	out := make([]discoveryin.PlanningPlace, 0, len(places))
	for i := range places {
		if !places[i].Hidden {
			out = append(out, toPlanningPlace(&places[i]))
		}
	}
	return out, nil
}

func (uc *DiscoveryUseCases) GetPlanningPlaces(ctx context.Context, ids []string) (map[string]discoveryin.PlanningPlace, error) {
	valid := make([]string, 0, len(ids))
	for _, id := range ids {
		if _, err := uuid.Parse(id); err == nil {
			valid = append(valid, id)
		}
	}
	places, err := uc.places.FindByIDs(ctx, valid, uc.now())
	if err != nil {
		return nil, err
	}
	out := make(map[string]discoveryin.PlanningPlace, len(places))
	for i := range places {
		out[places[i].ID] = toPlanningPlace(&places[i])
	}
	return out, nil
}

func toPlanningPlace(p *entity.Place) discoveryin.PlanningPlace {
	pp := discoveryin.PlanningPlace{
		ID:                   p.ID,
		DestinationID:        p.DestinationID,
		GooglePlaceID:        p.GooglePlaceID,
		Name:                 p.Name,
		Category:             string(p.Category),
		Tags:                 p.Tags,
		SuggestedDurationMin: p.SuggestedDurationMin,
		TicketPriceVnd:       p.TicketPriceVnd,
		AvgSpendVnd:          p.AvgSpendVnd,
		Area:                 p.Area,
		EditorialNoteVi:      p.EditorialNote.Vi,
		EditorialNoteEn:      p.EditorialNote.En,
		Hidden:               p.Hidden,
	}
	if p.BestTimeOfDay != nil {
		s := string(*p.BestTimeOfDay)
		pp.BestTimeOfDay = &s
	}
	if p.Score != nil {
		pp.Score = p.Score.Final
		pp.Eligible = p.Score.Eligible
	}
	if s := p.Snapshot; s != nil {
		if s.Location != nil {
			pp.Location = &discoveryin.GeoPoint{Lat: s.Location.Lat, Lng: s.Location.Lng}
		}
		if s.OpeningHours != nil && len(s.OpeningHours.Periods) > 0 {
			intervals := rules.WeeklyIntervals(s.OpeningHours)
			pp.OpeningHours = make([]discoveryin.WeeklyInterval, 0, len(intervals))
			for _, iv := range intervals {
				pp.OpeningHours = append(pp.OpeningHours, discoveryin.WeeklyInterval{Open: iv.OpenMinute, Close: iv.CloseMinute})
			}
		}
		pp.PriceLevel = s.PriceLevel
		pp.Rating = s.Rating
		pp.UserRatingCount = s.UserRatingCount
	}
	return pp
}
