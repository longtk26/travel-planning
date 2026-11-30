package usecases

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/longtk26/travel-planning/backend/app/modules/discovery/domain"
	"github.com/longtk26/travel-planning/backend/app/modules/discovery/domain/entity"
	"github.com/longtk26/travel-planning/backend/app/modules/discovery/domain/rules"
	"github.com/longtk26/travel-planning/backend/app/modules/discovery/dto"
	discoveryin "github.com/longtk26/travel-planning/backend/app/modules/discovery/ports/in"
	discoveryout "github.com/longtk26/travel-planning/backend/app/modules/discovery/ports/out"
	"github.com/longtk26/travel-planning/backend/pkg/textnorm"
)

// ImportPlaces imports curated CSV rows into a destination (E1-S3). Rows with only a query are
// resolved with Google Text Search inside the destination bounds; rows with a google_place_id get
// an initial snapshot from Place Details. Invalid rows are reported and skipped. Idempotent.
func (uc *DiscoveryUseCases) ImportPlaces(ctx context.Context, destinationSlug string, rows []dto.PlaceImportRowDto) (dto.ImportResultDto, error) {
	result := dto.ImportResultDto{Errors: []dto.RowErrorDto{}, Warnings: []string{}}

	d, err := uc.destinations.FindBySlug(ctx, destinationSlug)
	if errors.Is(err, domain.ErrNotFound) {
		return result, fmt.Errorf("destination %q not found (run seed-destinations first)", destinationSlug)
	}
	if err != nil {
		return result, err
	}

	imp := &placeImport{
		uc: uc, destination: d, result: &result,
		googleOn: uc.google.Enabled(), exhausted: map[discoveryout.SKU]bool{},
	}
	if !imp.googleOn {
		result.Warnings = append(result.Warnings, "GOOGLE_PLACES_API_KEY is not set: places are imported with curated data only")
	}

	for i := range rows {
		created, err := imp.importRow(ctx, &rows[i])
		switch {
		case err != nil:
			result.Errors = append(result.Errors, dto.RowErrorDto{Line: rows[i].Line, Message: err.Error()})
			result.Skipped++
		case created:
			result.Created++
		default:
			result.Updated++
		}
	}

	if err := uc.recomputeDestination(ctx, d.ID); err != nil {
		return result, fmt.Errorf("recompute scores: %w", err)
	}
	return result, nil
}

type placeImport struct {
	uc          *DiscoveryUseCases
	destination *entity.Destination
	result      *dto.ImportResultDto
	googleOn    bool
	exhausted   map[discoveryout.SKU]bool // SKUs whose daily budget or monthly cap was hit during this import
}

func (imp *placeImport) importRow(ctx context.Context, row *dto.PlaceImportRowDto) (bool, error) {
	place := imp.uc.mapper.ImportRowToPlace(row, imp.destination.ID)
	place.Tags = rules.NormalizeTags(row.Tags)
	// Validate curated fields before spending a Google call on the row.
	if err := rules.ValidateCuratedPlace(place); err != nil {
		return false, err
	}

	details, err := imp.resolveGoogle(ctx, place, row)
	if err != nil {
		return false, err
	}
	if details != nil {
		if place.GooglePlaceID == nil {
			id := details.PlaceID
			place.GooglePlaceID = &id
		}
		if place.Name == "" {
			place.Name = details.DisplayName
		}
		if place.Address == nil && details.FormattedAddress != "" {
			address := details.FormattedAddress
			place.Address = &address
		}
	}
	if err := rules.RequirePlaceName(place.Name); err != nil {
		return false, err
	}
	place.SearchKey = textnorm.SearchKey(place.Name)

	existing, err := imp.findExisting(ctx, place)
	if err != nil {
		return false, err
	}
	created := existing == nil
	if created {
		place.ID = uuid.NewString()
	} else {
		place.ID = existing.ID
		if place.GooglePlaceID == nil {
			place.GooglePlaceID = existing.GooglePlaceID // a curated-only re-import must not unlink Google
		}
	}

	err = imp.uc.tx.Execute(ctx, func(txCtx context.Context) error {
		if err := imp.uc.places.Save(txCtx, place); err != nil {
			return err
		}
		if details == nil {
			return nil
		}
		snapshot := imp.uc.snapshotFromDetails(details)
		if err := imp.uc.places.SaveSnapshot(txCtx, place.ID, snapshot, rules.WeeklyIntervals(snapshot.OpeningHours)); err != nil {
			return err
		}
		if isClosedPermanently(details) {
			return imp.uc.places.MarkHiddenForReview(txCtx, place.ID, "Google reports CLOSED_PERMANENTLY")
		}
		return nil
	})
	if err != nil {
		return false, fmt.Errorf("save place: %w", err)
	}
	return created, nil
}

// resolveGoogle returns nil details (and no error) when the row should be imported curated-only.
func (imp *placeImport) resolveGoogle(ctx context.Context, place *entity.Place, row *dto.PlaceImportRowDto) (*discoveryout.PlaceDetails, error) {
	if !imp.googleOn || (place.GooglePlaceID == nil && row.Query == "") {
		return nil, nil
	}

	sku := discoveryout.SKUTextSearchEnterprise
	if place.GooglePlaceID != nil {
		sku = discoveryout.SKUPlaceDetailsEnterprise
	}
	if imp.exhausted[sku] {
		return nil, nil
	}
	var details *discoveryout.PlaceDetails
	called := false
	err := imp.uc.googleCall(discoveryin.WithGooglePurpose(ctx, discoveryin.PurposeImport), sku, func(ctx context.Context) (err error) {
		called = true
		if place.GooglePlaceID != nil {
			details, err = imp.uc.google.GetPlaceDetails(ctx, *place.GooglePlaceID)
			return err
		}
		results, err := imp.uc.google.SearchText(ctx, row.Query, searchArea(imp.destination), 5)
		if err == nil && len(results) == 0 {
			return discoveryout.ErrPlaceNotFound
		}
		if err == nil {
			details = &results[0]
		}
		return err
	})
	if called {
		imp.result.GoogleCalls++
	}
	if isGoogleLimit(err) {
		imp.exhausted[sku] = true
		imp.warn("line %d: %v; rows needing %s are imported with curated data only", row.Line, err, sku)
		return nil, nil
	}
	if err != nil && !called {
		return nil, err
	}

	switch {
	case err == nil:
		return details, nil
	case errors.Is(err, discoveryout.ErrPlaceNotFound) && place.GooglePlaceID != nil:
		return nil, fmt.Errorf("google_place_id %q was not found on Google", *place.GooglePlaceID)
	case errors.Is(err, discoveryout.ErrPlaceNotFound):
		imp.warn("line %d: no Google result for query %q inside the destination bounds; imported with curated data only", row.Line, row.Query)
		return nil, nil
	default:
		imp.warn("line %d: Google lookup failed (%v); imported with curated data only", row.Line, err)
		return nil, nil
	}
}

// findExisting matches by google_place_id first, then by name within the destination
// (only places without a conflicting Google ID count as the same place).
func (imp *placeImport) findExisting(ctx context.Context, place *entity.Place) (*entity.Place, error) {
	if place.GooglePlaceID != nil {
		existing, err := imp.uc.places.FindByGooglePlaceID(ctx, *place.GooglePlaceID)
		if err == nil {
			return existing, nil
		}
		if !errors.Is(err, domain.ErrNotFound) {
			return nil, err
		}
	}

	candidates, err := imp.uc.places.FindByDestinationAndSearchKey(ctx, imp.destination.ID, place.SearchKey)
	if err != nil {
		return nil, err
	}
	for i := range candidates {
		// Same name is the same place unless both sides are linked to different Google places.
		if place.GooglePlaceID == nil || candidates[i].GooglePlaceID == nil {
			return &candidates[i], nil
		}
	}
	return nil, nil
}

func (imp *placeImport) warn(format string, args ...any) {
	imp.result.Warnings = append(imp.result.Warnings, fmt.Sprintf(format, args...))
}
