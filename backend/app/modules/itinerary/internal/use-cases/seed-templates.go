package usecases

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	discoveryin "github.com/longtk26/travel-planning/backend/app/modules/discovery/ports/in"
	"github.com/longtk26/travel-planning/backend/app/modules/itinerary/domain/entity"
	"github.com/longtk26/travel-planning/backend/app/modules/itinerary/domain/rules"
	"github.com/longtk26/travel-planning/backend/app/modules/itinerary/dto"
	"github.com/longtk26/travel-planning/backend/pkg/textnorm"
	"github.com/longtk26/travel-planning/backend/pkg/vntime"
)

var templateKinds = map[string]bool{"activity": true, entity.KindBreakfast: true, entity.KindLunch: true, entity.KindDinner: true}

// SeedTemplates upserts curated templates (E2-S2). Places are matched by name within the destination; a template is
// published only when every place resolves and a sample weekend trip built from it passes the validator.
func (uc *ItineraryUseCases) SeedTemplates(ctx context.Context, seeds []dto.TemplateSeedDto) ([]dto.TemplateSeedResultDto, error) {
	var results []dto.TemplateSeedResultDto
	for _, seed := range seeds {
		res := dto.TemplateSeedResultDto{Slug: seed.Slug, Issues: []string{}}
		dest, err := uc.catalog.FindPlanningDestination(ctx, seed.Destination)
		if errors.Is(err, discoveryin.ErrDestinationNotFound) {
			res.Issues = append(res.Issues, "destination not found or not published: "+seed.Destination)
			results = append(results, res)
			continue
		}
		if err != nil {
			return results, err
		}
		list, err := uc.catalog.ListPlanningPlaces(ctx, dest.ID)
		if err != nil {
			return results, err
		}

		t := &entity.Template{
			Slug: seed.Slug, DestinationID: dest.ID, Days: seed.Days, Nights: seed.Nights,
			Name:        entity.LocalizedText{Vi: seed.NameVi, En: seed.NameEn},
			Description: entity.LocalizedText{Vi: seed.DescriptionVi, En: seed.DescriptionEn},
			Pace:        entity.Pace(seed.Pace), Interests: seed.Interests,
		}
		if !t.Pace.IsValid() {
			res.Issues = append(res.Issues, "invalid pace: "+seed.Pace)
		}
		for _, src := range seed.Items {
			item := entity.TemplateItem{
				Day: src.Day, Kind: src.Kind, PlaceKey: textnorm.SearchKey(src.Place), NotBefore: src.NotBefore,
				Note: entity.LocalizedText{Vi: src.NoteVi, En: src.NoteEn},
			}
			if !templateKinds[src.Kind] || src.Day < 1 || src.Day > seed.Days {
				res.Issues = append(res.Issues, fmt.Sprintf("invalid item %q (day %d, kind %q)", src.Place, src.Day, src.Kind))
			}
			if id, ok := resolvePlace(list, item.PlaceKey); ok {
				item.PlaceID = &id
			} else {
				res.Issues = append(res.Issues, "place not found (or ambiguous): "+src.Place)
			}
			t.Items = append(t.Items, item)
		}
		if len(res.Issues) == 0 {
			res.Issues = append(res.Issues, uc.validateTemplate(t, list)...)
		}

		t.Issues = res.Issues
		t.Status = entity.TemplateDraft
		if len(res.Issues) == 0 {
			t.Status = entity.TemplatePublished
		}
		created, err := uc.templates.Upsert(ctx, t)
		if err != nil {
			return results, err
		}
		res.Created, res.Published = created, t.Status == entity.TemplatePublished
		results = append(results, res)
	}
	return results, nil
}

// resolvePlace matches a search key exactly, else a unique place whose key starts with it.
func resolvePlace(list []discoveryin.PlanningPlace, key string) (string, bool) {
	var prefix []string
	for _, p := range list {
		k := textnorm.SearchKey(p.Name)
		if k == key {
			return p.ID, true
		}
		if strings.HasPrefix(k, key) {
			prefix = append(prefix, p.ID)
		}
	}
	if len(prefix) == 1 {
		return prefix[0], true
	}
	return "", false
}

// validateTemplate schedules the template as a trip starting next Saturday (2 people, mid budget) and reports
// dropped stops and hard violations.
func (uc *ItineraryUseCases) validateTemplate(t *entity.Template, list []discoveryin.PlanningPlace) []string {
	today := vntime.Today(uc.now())
	start := today.AddDate(0, 0, (int(time.Saturday)-int(today.Weekday())+7)%7)
	trip := &entity.Trip{
		ID: "template-check", DestinationID: t.DestinationID, StartDate: start, Days: t.Days, Nights: t.Nights,
		PartySize: 2, BudgetLevel: entity.BudgetMid, Pace: t.Pace, Interests: t.Interests,
		ArriveMin: rules.DefaultArriveMin, DepartMin: rules.DefaultDepartMin,
	}
	pc := newContext(trip, discoveryin.PlanningDestination{ID: t.DestinationID}, nil)
	for i := range list {
		f := toFacts(&list[i])
		pc.places[f.ID] = f
		pc.visible = append(pc.visible, f)
	}
	out := uc.schedule(pc, rules.TemplateProposal(t), mealPool(pc), make([][]entity.Item, t.Days))
	var issues []string
	for _, d := range out.dropped {
		issues = append(issues, fmt.Sprintf("day %d: %s dropped (%s)", d.DayIndex+1, pc.places[d.PlaceID].Name, d.Reason))
	}
	for _, v := range out.violations {
		if v.Severity == rules.SeverityError {
			issues = append(issues, fmt.Sprintf("day %d: %s", v.DayIndex+1, v.Code))
		}
	}
	return issues
}
