package usecases

import (
	"context"
	"strings"

	"github.com/longtk26/travel-planning/backend/app/modules/discovery/domain"
	"github.com/longtk26/travel-planning/backend/app/modules/discovery/domain/entity"
	"github.com/longtk26/travel-planning/backend/app/modules/discovery/domain/rules"
	"github.com/longtk26/travel-planning/backend/app/modules/discovery/dto"
	"github.com/longtk26/travel-planning/backend/pkg/exceptions"
	"github.com/longtk26/travel-planning/backend/pkg/textnorm"
)

// ListPlaces browses a destination's places with filters, sorting and pagination (E1-S6).
// It reads only from our DB — never calls Google.
func (uc *DiscoveryUseCases) ListPlaces(ctx context.Context, destinationSlug string, query dto.ListPlacesQueryDto) (dto.PlacePageDto, error) {
	if (query.Lat == nil) != (query.Lng == nil) {
		return dto.PlacePageDto{}, exceptions.ErrBadRequest("lat and lng must be provided together", nil)
	}
	sort := domain.PlaceSort(query.Sort)
	if sort == "" {
		sort = domain.SortByScore
	}
	if sort == domain.SortByDistance && query.Lat == nil {
		return dto.PlacePageDto{}, exceptions.ErrBadRequest("sort=distance requires lat and lng", nil)
	}

	d, err := uc.publishedDestination(ctx, destinationSlug)
	if err != nil {
		return dto.PlacePageDto{}, err
	}

	now := uc.now()
	page := max(query.Page, 1)
	pageSize := query.PageSize
	if pageSize <= 0 {
		pageSize = defaultPageSize
	}

	filter := domain.PlaceListFilter{
		DestinationID: d.ID,
		Tags:          rules.NormalizeTags(strings.Split(query.Tags, ",")),
		PriceMaxVnd:   query.PriceMax,
		Sort:          sort,
		Offset:        (page - 1) * pageSize,
		Limit:         pageSize,
		Now:           now,
	}
	if query.Category != "" {
		category := entity.PlaceCategory(query.Category)
		filter.Category = &category
	}
	if key := textnorm.SearchKey(query.Q); key != "" {
		filter.SearchKey = key
	}
	if area := strings.TrimSpace(query.Area); area != "" {
		filter.Area = &area
	}
	if query.OpenNow {
		minute := rules.MinuteOfWeek(now, rules.Location(d, now))
		filter.OpenAtMinuteOfWeek = &minute
	}
	if query.Lat != nil {
		filter.Near = &entity.GeoPoint{Lat: *query.Lat, Lng: *query.Lng}
	}

	places, total, err := uc.places.List(ctx, filter)
	if err != nil {
		return dto.PlacePageDto{}, exceptions.ErrInternalServerError("Failed to list places", err)
	}

	return dto.PlacePageDto{
		Items: uc.placeCards(d, places, now, filter.Near),
		Meta:  dto.PageMetaDto{Page: page, PageSize: pageSize, Total: total},
	}, nil
}
