package usecases

import (
	"context"
	"errors"

	"github.com/longtk26/travel-planning/backend/app/modules/discovery/domain"
	"github.com/longtk26/travel-planning/backend/app/modules/discovery/domain/entity"
	discoveryin "github.com/longtk26/travel-planning/backend/app/modules/discovery/ports/in"
	discoveryout "github.com/longtk26/travel-planning/backend/app/modules/discovery/ports/out"
)

var _ discoveryin.IBusinessSearch = (*DiscoveryUseCases)(nil)

func (uc *DiscoveryUseCases) ListPlanningDestinations(ctx context.Context) ([]discoveryin.PlanningDestination, error) {
	// Curated only: stays, rental shops and transport seeds are not prepared for requested destinations.
	list, err := uc.destinations.List(ctx, domain.DestinationFilter{
		Statuses: []entity.DestinationStatus{entity.DestinationPublished}, Origins: []entity.DestinationOrigin{entity.OriginCurated},
	})
	if err != nil {
		return nil, err
	}
	out := make([]discoveryin.PlanningDestination, 0, len(list))
	for i := range list {
		d := &list[i]
		out = append(out, discoveryin.PlanningDestination{ID: d.ID, Slug: d.Slug, SlugEn: d.SlugEn, NameVi: d.Name.Vi, NameEn: d.Name.En})
	}
	return out, nil
}

// SearchBusinesses reserves the call first, like every other Google call in the app.
func (uc *DiscoveryUseCases) SearchBusinesses(ctx context.Context, destinationID, query string, maxResults int) ([]discoveryin.Business, error) {
	if !uc.google.Enabled() {
		return nil, discoveryin.ErrGoogleDisabled
	}
	d, err := uc.destinations.FindByID(ctx, destinationID)
	if errors.Is(err, domain.ErrNotFound) {
		return nil, discoveryin.ErrDestinationNotFound
	}
	if err != nil {
		return nil, err
	}
	var found []discoveryout.BusinessDetails
	err = uc.googleCall(ctx, discoveryout.SKUTextSearchEnterprise, func(ctx context.Context) (err error) {
		found, err = uc.google.SearchBusinesses(ctx, query, searchArea(d), maxResults)
		return err
	})
	if isGoogleLimit(err) {
		return nil, errors.Join(discoveryin.ErrGoogleQuota, err)
	}
	if err != nil {
		return nil, err
	}
	out := make([]discoveryin.Business, 0, len(found))
	for _, b := range found {
		out = append(out, discoveryin.Business{
			GooglePlaceID:    b.PlaceID,
			Name:             b.DisplayName,
			FormattedAddress: b.FormattedAddress,
			Phone:            b.NationalPhone,
			Website:          b.Website,
			MapsURI:          b.MapsURI,
			Rating:           b.Rating,
			UserRatingCount:  b.UserRatingCount,
			ClosedPermanent:  b.BusinessStatus != nil && *b.BusinessStatus == entity.BusinessStatusClosedPermanently,
			PrimaryType:      b.PrimaryType,
			Types:            b.Types,
			PriceLevel:       b.PriceLevel,
		})
		if b.Location != nil {
			out[len(out)-1].Location = &discoveryin.GeoPoint{Lat: b.Location.Lat, Lng: b.Location.Lng}
		}
	}
	return out, nil
}
