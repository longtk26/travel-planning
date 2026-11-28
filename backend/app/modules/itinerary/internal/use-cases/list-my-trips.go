package usecases

import (
	"context"
	"crypto/subtle"
	"slices"

	"github.com/google/uuid"
	"github.com/longtk26/travel-planning/backend/app/modules/itinerary/domain/entity"
	"github.com/longtk26/travel-planning/backend/app/modules/itinerary/dto"
	"github.com/longtk26/travel-planning/backend/pkg/exceptions"
)

const maxListedTrips = 50

// ListMyTrips returns the caller's trips: anonymous ones whose edit tokens the browser holds (trip id → token, from
// cookies), and once signed in the trips the account owns or has joined. Signing in attaches the browser's anonymous
// trips to the account (E8-S1).
func (uc *ItineraryUseCases) ListMyTrips(ctx context.Context, tokens map[string]string, caller Caller, lang string) (dto.TripListDto, error) {
	out := dto.TripListDto{Items: []dto.TripCardDto{}}
	ids := make([]string, 0, len(tokens))
	for id := range tokens {
		if _, err := uuid.Parse(id); err == nil && len(ids) < maxListedTrips {
			ids = append(ids, id)
		}
	}
	tokenTrips, err := uc.trips.FindByIDs(ctx, ids)
	if err != nil {
		return out, exceptions.ErrInternalServerError("Failed to load trips", err)
	}
	visible := map[string]bool{}
	for i := range tokenTrips {
		t := &tokenTrips[i]
		if subtle.ConstantTimeCompare([]byte(hashToken(tokens[t.ID])), []byte(t.EditTokenHash)) != 1 {
			continue
		}
		switch {
		case t.OwnerID == nil && caller.SignedIn():
			if _, err := uc.trips.ClaimOwner(ctx, t.ID, caller.UserID); err != nil {
				uc.logger.Warn().Err(err).Str("trip", t.ID).Msg("failed to attach trip to account")
			}
			visible[t.ID] = true
		case t.OwnerID == nil || (caller.SignedIn() && *t.OwnerID == caller.UserID):
			visible[t.ID] = true
		}
	}

	roles := map[string]string{}
	if caller.SignedIn() && caller.Email != "" && uc.groups != nil {
		// Trips the user was added to by email before having an account.
		if _, err := uc.groups.LinkEmail(ctx, caller.UserID, caller.Email, memberName(caller.Name)); err != nil {
			uc.logger.Warn().Err(err).Msg("failed to link member by email")
		}
	}
	if caller.SignedIn() {
		owned, err := uc.trips.TripIDsOwnedBy(ctx, caller.UserID)
		if err != nil {
			return out, exceptions.ErrInternalServerError("Failed to load trips", err)
		}
		for _, id := range owned {
			visible[id] = true
		}
		if uc.groups != nil {
			joined, err := uc.groups.TripIDsOfUser(ctx, caller.UserID)
			if err != nil {
				return out, exceptions.ErrInternalServerError("Failed to load trips", err)
			}
			for _, id := range joined {
				if !visible[id] {
					roles[id] = string(entity.RoleMember)
				}
				visible[id] = true
			}
		}
	}
	all := make([]string, 0, len(visible))
	for id := range visible {
		all = append(all, id)
	}
	slices.Sort(all)
	trips, err := uc.trips.FindByIDs(ctx, all) // newest first
	if err != nil {
		return out, exceptions.ErrInternalServerError("Failed to load trips", err)
	}
	counts := map[string]int{}
	if uc.groups != nil {
		if counts, err = uc.groups.MemberCounts(ctx, all); err != nil {
			return out, exceptions.ErrInternalServerError("Failed to load trips", err)
		}
	}

	names := map[string]dto.DestinationRefDto{}
	for i := range trips {
		t := &trips[i]
		if len(out.Items) >= maxListedTrips {
			break
		}
		ref, ok := names[t.DestinationID]
		if !ok {
			d, err := uc.catalog.FindPlanningDestinationByID(ctx, t.DestinationID)
			if err != nil {
				continue // destination unpublished since: hide the trip
			}
			ref = destinationRef(&planningContext{destination: d}, normLang(lang))
			names[t.DestinationID] = ref
		}
		role := roles[t.ID]
		if role == "" {
			role = string(entity.RoleOwner)
		}
		out.Items = append(out.Items, dto.TripCardDto{
			ID: t.ID, Destination: ref, StartDate: t.StartDate.Format("2006-01-02"), Days: t.Days, Nights: t.Nights,
			PartySize: t.PartySize, Status: string(t.Status), UpdatedAt: t.UpdatedAt,
			Role: role, IsGroup: counts[t.ID] > 0, MemberCount: counts[t.ID],
		})
	}
	return out, nil
}
