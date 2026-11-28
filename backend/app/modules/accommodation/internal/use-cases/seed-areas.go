package usecases

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/longtk26/travel-planning/backend/app/modules/accommodation/domain/entity"
	"github.com/longtk26/travel-planning/backend/app/modules/accommodation/dto"
	"github.com/longtk26/travel-planning/backend/pkg/exceptions"
)

// SeedAreas validates the whole file first (nothing is written when a row is wrong), then replaces each
// destination's areas in one transaction.
func (uc *AccommodationUseCases) SeedAreas(ctx context.Context, seed dto.AccommodationSeedDto) (dto.AreaSeedResultDto, error) {
	var result dto.AreaSeedResultDto
	dests, err := uc.search.ListPlanningDestinations(ctx)
	if err != nil {
		return result, exceptions.ErrInternalServerError("Failed to list destinations", err)
	}
	ids := map[string]string{}
	for _, d := range dests {
		ids[d.Slug], ids[d.SlugEn] = d.ID, d.ID
	}

	var errs []string
	fail := func(format string, args ...any) { errs = append(errs, fmt.Sprintf(format, args...)) }
	type batch struct {
		destinationID string
		areas         []entity.Area
	}
	var batches []batch
	for _, d := range seed.Destinations {
		id, ok := ids[d.Destination]
		if !ok {
			fail("unknown or unpublished destination %q", d.Destination)
			continue
		}
		b := batch{destinationID: id}
		seen := map[string]bool{}
		for _, a := range d.Areas {
			where := d.Destination + "/" + a.Code
			area := entity.Area{
				Code: a.Code, Name: entity.LocalizedText{Vi: strings.TrimSpace(a.Name.Vi), En: strings.TrimSpace(a.Name.En)},
				Description: entity.LocalizedText{Vi: strings.TrimSpace(a.Description.Vi), En: strings.TrimSpace(a.Description.En)},
				Center:      entity.GeoPoint{Lat: a.Lat, Lng: a.Lng}, RadiusKm: a.RadiusKm, Pros: a.Pros, Cons: a.Cons,
				Prices: map[entity.BudgetTier]entity.PriceRange{},
			}
			switch {
			case a.Code == "" || seen[a.Code]:
				fail("%s: area code missing or duplicated", where)
			case area.Name.Vi == "":
				fail("%s: name.vi is required", where)
			case a.Lat < 8 || a.Lat > 24 || a.Lng < 102 || a.Lng > 110:
				fail("%s: location is outside Vietnam", where)
			case a.RadiusKm <= 0 || a.RadiusKm > 20:
				fail("%s: radius_km out of range", where)
			}
			seen[a.Code] = true
			for _, p := range a.Pros {
				if !slices.Contains(entity.AreaPros, p) {
					fail("%s: unknown pro %q", where, p)
				}
			}
			for _, c := range a.Cons {
				if !slices.Contains(entity.AreaCons, c) {
					fail("%s: unknown con %q", where, c)
				}
			}
			for _, t := range a.Types {
				if !entity.StayType(t).IsValid() {
					fail("%s: unknown type %q", where, t)
				}
				area.Types = append(area.Types, entity.StayType(t))
			}
			prev := int64(0)
			for _, tier := range entity.Tiers {
				p, ok := a.PricePerNight[string(tier)]
				if !ok || p[0] <= 0 || p[1] < p[0] || p[0] < prev {
					fail("%s: price_per_night.%s must be [min, max], increasing by budget", where, tier)
					continue
				}
				prev = p[0]
				area.Prices[tier] = entity.PriceRange{Min: p[0], Max: p[1]}
			}
			for k := range a.PricePerNight {
				if !slices.Contains(entity.Tiers, entity.BudgetTier(k)) {
					fail("%s: unknown budget %q", where, k)
				}
			}
			b.areas = append(b.areas, area)
		}
		batches = append(batches, b)
	}
	if len(errs) > 0 {
		return result, exceptions.ErrBadRequest("invalid accommodation seed:\n  "+strings.Join(errs, "\n  "), nil)
	}

	err = uc.tx.Execute(ctx, func(txCtx context.Context) error {
		for _, b := range batches {
			removed, err := uc.areas.Replace(txCtx, b.destinationID, b.areas)
			if err != nil {
				return err
			}
			result.Areas += len(b.areas)
			result.Removed += removed
		}
		return nil
	})
	if err != nil {
		return result, exceptions.ErrInternalServerError("Failed to save areas", err)
	}
	result.Destinations = len(batches)
	return result, nil
}
