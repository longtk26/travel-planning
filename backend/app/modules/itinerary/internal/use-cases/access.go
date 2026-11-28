package usecases

import (
	"context"
	"crypto/subtle"
	"errors"

	"github.com/google/uuid"
	"github.com/longtk26/travel-planning/backend/app/modules/itinerary/domain"
	"github.com/longtk26/travel-planning/backend/app/modules/itinerary/domain/entity"
	"github.com/longtk26/travel-planning/backend/app/modules/itinerary/dto"
	"github.com/longtk26/travel-planning/backend/pkg/exceptions"
)

// Caller is who makes a request: the trip's edit token (from its cookie, anonymous trips) and the signed-in Google
// account, if any.
type Caller struct {
	Token     string
	UserID    string
	Email     string
	Name      string
	AvatarURL string
}

func (c Caller) SignedIn() bool { return c.UserID != "" }

type need int

const (
	needView   need = iota // see the trip
	needEdit               // change the itinerary, settings, transport, stay
	needManage             // manage the group: members, roles, invite
)

// tripAccess is what the caller may do with a trip.
type tripAccess struct {
	trip   *entity.Trip
	group  *entity.Group  // nil = not a group trip
	member *entity.Member // the caller's joined membership in the group
	owner  bool           // owns the trip: its account, or the token holder of an anonymous trip
}

func (a *tripAccess) canView() bool { return a.owner || a.member != nil }

func (a *tripAccess) canEdit() bool {
	return a.owner || (a.member != nil && (a.member.Role == entity.RoleOwner || a.group.EditPermission == entity.EditAllMembers))
}

func (a *tripAccess) canManage() bool {
	return a.owner || (a.member != nil && a.member.Role == entity.RoleOwner)
}

// canManageCosts: the owner and the treasurer may edit or delete any cost note.
func (a *tripAccess) canManageCosts() bool {
	return a.canManage() || (a.member != nil && a.member.Role == entity.RoleTreasurer)
}

var errTripNotFound = exceptions.ErrNotFound("Trip not found", nil)

// loadAccess works out the caller's rights. An anonymous trip is the token holder's; signing in while holding the
// token attaches it to the account (E8-S1). Once a trip has an account owner, only that account and the group's
// members get in — a token alone no longer does.
func (uc *ItineraryUseCases) loadAccess(ctx context.Context, tripID string, caller Caller) (*tripAccess, error) {
	if _, err := uuid.Parse(tripID); err != nil {
		return nil, errTripNotFound
	}
	trip, err := uc.trips.FindByID(ctx, tripID)
	if errors.Is(err, domain.ErrNotFound) {
		return nil, errTripNotFound
	}
	if err != nil {
		return nil, exceptions.ErrInternalServerError("Failed to load trip", err)
	}
	a := &tripAccess{trip: trip}
	tokenOK := caller.Token != "" && subtle.ConstantTimeCompare([]byte(hashToken(caller.Token)), []byte(trip.EditTokenHash)) == 1
	if tokenOK && trip.OwnerID == nil && caller.SignedIn() {
		if claimed, err := uc.trips.ClaimOwner(ctx, trip.ID, caller.UserID); err != nil {
			uc.logger.Warn().Err(err).Str("trip", trip.ID).Msg("failed to attach trip to account")
		} else if claimed {
			trip.OwnerID = &caller.UserID
		}
	}
	a.owner = (trip.OwnerID == nil && tokenOK) || (trip.OwnerID != nil && caller.SignedIn() && *trip.OwnerID == caller.UserID)

	if uc.groups != nil {
		g, err := uc.groups.FindGroup(ctx, trip.ID)
		switch {
		case err == nil:
			a.group = g
		case !errors.Is(err, domain.ErrNotFound):
			return nil, exceptions.ErrInternalServerError("Failed to load group", err)
		}
		if a.group != nil && caller.SignedIn() {
			a.member, err = uc.membership(ctx, trip.ID, caller.UserID)
			if err != nil {
				return nil, err
			}
			// Added by email before having an account: the first visit after signing in links the slot.
			if a.member == nil && caller.Email != "" {
				if n, err := uc.groups.LinkEmail(ctx, caller.UserID, caller.Email, memberName(caller.Name)); err != nil {
					uc.logger.Warn().Err(err).Msg("failed to link member by email")
				} else if n > 0 {
					if a.member, err = uc.membership(ctx, trip.ID, caller.UserID); err != nil {
						return nil, err
					}
				}
			}
		}
	}
	return a, nil
}

// membership is the user's joined membership of the trip's group, if any.
func (uc *ItineraryUseCases) membership(ctx context.Context, tripID, userID string) (*entity.Member, error) {
	members, err := uc.groups.ListMembers(ctx, tripID)
	if err != nil {
		return nil, exceptions.ErrInternalServerError("Failed to load members", err)
	}
	for i := range members {
		if m := &members[i]; m.Status == entity.MemberJoined && m.UserID != nil && *m.UserID == userID {
			return m, nil
		}
	}
	return nil, nil
}

// authorize loads the trip and checks the caller may do what they need. Someone who may not see the trip gets the
// same 404 as for a missing trip.
func (uc *ItineraryUseCases) authorize(ctx context.Context, tripID string, caller Caller, n need) (*tripAccess, error) {
	a, err := uc.loadAccess(ctx, tripID, caller)
	if err != nil {
		return nil, err
	}
	switch {
	case !a.canView():
		return nil, errTripNotFound
	case n == needEdit && !a.canEdit():
		return nil, exceptions.ErrForbidden("Only the trip's owner can change the plan", nil)
	case n == needManage && !a.canManage():
		return nil, exceptions.ErrForbidden("Only the trip's owner can manage the group", nil)
	}
	return a, nil
}

func (a *tripAccess) dto() dto.AccessDto {
	out := dto.AccessDto{Role: "owner", CanEdit: a.canEdit(), CanManage: a.canManage(), IsGroup: a.group != nil}
	if a.member != nil {
		out.Role, out.MemberID = string(a.member.Role), a.member.ID
	}
	if a.group != nil {
		out.GroupName = a.group.Name
	}
	return out
}

// detailFor is the trip page with what the caller may do on it.
func (uc *ItineraryUseCases) detailFor(ctx context.Context, a *tripAccess, lang string) (dto.TripDetailDto, error) {
	d, err := uc.tripDetail(ctx, a.trip, lang)
	if err != nil {
		return d, err
	}
	d.Access = a.dto()
	if a.group != nil {
		if counts, err := uc.groups.MemberCounts(ctx, []string{a.trip.ID}); err == nil {
			d.Access.MemberCount = counts[a.trip.ID]
		}
	}
	return d, nil
}
