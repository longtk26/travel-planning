package usecases

import (
	"context"
	"errors"
	"slices"
	"strconv"
	"strings"

	"github.com/longtk26/travel-planning/backend/app/modules/itinerary/domain"
	"github.com/longtk26/travel-planning/backend/app/modules/itinerary/domain/entity"
	"github.com/longtk26/travel-planning/backend/app/modules/itinerary/domain/rules"
	"github.com/longtk26/travel-planning/backend/app/modules/itinerary/dto"
	"github.com/longtk26/travel-planning/backend/pkg/exceptions"
)

// Cost notes and member bills (E5-S8, E5-S9); the settle-up part is in settle.go (Epic 7).

// ListCosts returns the group's cost notes, every member's bill and the itinerary's places to note costs at.
func (uc *ItineraryUseCases) ListCosts(ctx context.Context, tripID string, caller Caller, lang string) (dto.CostsDto, error) {
	a, err := uc.groupAccess(ctx, tripID, caller, needView)
	if err != nil {
		return dto.CostsDto{}, err
	}
	return uc.costs(ctx, a, lang)
}

func (uc *ItineraryUseCases) costs(ctx context.Context, a *tripAccess, lang string) (dto.CostsDto, error) {
	lang = normLang(lang)
	members, err := uc.groups.ListMembers(ctx, a.trip.ID)
	if err != nil {
		return dto.CostsDto{}, exceptions.ErrInternalServerError("Failed to load members", err)
	}
	notes, err := uc.groups.ListNotes(ctx, a.trip.ID)
	if err != nil {
		return dto.CostsDto{}, exceptions.ErrInternalServerError("Failed to load cost notes", err)
	}
	itinerary, err := uc.trips.GetItinerary(ctx, a.trip)
	if err != nil {
		return dto.CostsDto{}, exceptions.ErrInternalServerError("Failed to load itinerary", err)
	}

	// Place names are Google content: read live, never stored with the note.
	ids := placeIDs(itinerary.Days)
	for _, n := range notes {
		if n.PlaceID != nil {
			ids = append(ids, *n.PlaceID)
		}
	}
	places := map[string]string{}
	if len(ids) > 0 {
		found, err := uc.catalog.GetPlanningPlaces(ctx, ids)
		if err != nil {
			return dto.CostsDto{}, exceptions.ErrInternalServerError("Failed to load places", err)
		}
		for id, p := range found {
			if !p.Hidden && p.Name != "" {
				places[id] = p.Name
			}
		}
	}

	payments, err := uc.groups.ListPayments(ctx, a.trip.ID)
	if err != nil {
		return dto.CostsDto{}, exceptions.ErrInternalServerError("Failed to load payments", err)
	}
	out := dto.CostsDto{
		Trip: uc.groupTrip(ctx, a.trip, lang), Members: memberDtos(members, a.member, false),
		Notes: make([]dto.CostNoteViewDto, 0, len(notes)), Bill: rules.BuildBill(memberIDs(members), notes, payments),
		Places: []dto.TripPlaceDto{}, CanManage: a.canManageCosts(),
	}
	if a.member != nil {
		out.MeID = a.member.ID
	}
	for _, n := range notes {
		v := dto.CostNoteViewDto{
			ID: n.ID, DayIndex: n.DayIndex, Title: n.Title, Category: n.Category, AmountVnd: n.AmountVnd, PaidBy: n.PaidBy,
			SplitMode: string(n.SplitMode), SpentOn: n.SpentOn.Format("2006-01-02"), Note: n.Note, CreatedBy: n.CreatedBy,
			ShareList: make([]dto.ShareView, 0, len(n.Shares)), UpdatedAt: n.UpdatedAt,
			CanEdit: a.canManageCosts() || (a.member != nil && a.member.ID == n.CreatedBy),
		}
		if n.PlaceID != nil {
			name, ok := places[*n.PlaceID]
			v.Place = &dto.NotePlaceDto{ID: *n.PlaceID, Name: name, Available: ok}
		}
		for _, s := range n.Shares {
			v.ShareList = append(v.ShareList, dto.ShareView{MemberID: s.MemberID, AmountVnd: s.AmountVnd})
		}
		out.Notes = append(out.Notes, v)
	}
	seen := map[string]bool{}
	for _, day := range itinerary.Days {
		for _, it := range day.Items {
			if it.PlaceID == nil {
				continue
			}
			key := strconv.Itoa(day.Index) + "|" + *it.PlaceID
			if name, ok := places[*it.PlaceID]; ok && !seen[key] {
				seen[key] = true
				out.Places = append(out.Places, dto.TripPlaceDto{DayIndex: day.Index, PlaceID: *it.PlaceID, Name: name})
			}
		}
	}
	if est, err := uc.tripDetail(ctx, a.trip, lang); err == nil && est.Cost != nil {
		out.Estimate = &est.Cost.PerPerson
	}
	if err := uc.settleView(ctx, a, members, payments, &out); err != nil {
		return dto.CostsDto{}, exceptions.ErrInternalServerError("Failed to load bank details", err)
	}
	return out, nil
}

// noteFromDto validates a note against the group's members and the trip.
func (uc *ItineraryUseCases) noteFromDto(ctx context.Context, a *tripAccess, members []entity.Member, in dto.CostNoteDto) (*entity.CostNote, error) {
	spent, err := rules.ParseDate(in.SpentOn)
	if err != nil {
		return nil, exceptions.ErrBadRequest("spent_on must be YYYY-MM-DD", err)
	}
	joined := map[string]bool{}
	for _, m := range members {
		if m.Status == entity.MemberJoined {
			joined[m.ID] = true
		}
	}
	n := &entity.CostNote{
		TripID: a.trip.ID, DayIndex: in.DayIndex, PlaceID: in.PlaceID, Title: strings.TrimSpace(in.Title),
		Category: in.Category, AmountVnd: in.AmountVnd, PaidBy: in.PaidBy, SplitMode: entity.SplitMode(in.SplitMode),
		SpentOn: spent, Note: strings.TrimSpace(in.Note),
	}
	if in.DayIndex != nil && *in.DayIndex >= a.trip.Days {
		return nil, exceptions.ErrBadRequest("day_index is outside the trip", nil)
	}
	if n.PlaceID == nil && n.Title == "" {
		return nil, exceptions.ErrBadRequest("say where the money was spent: a place of the trip or a title", nil)
	}
	if n.PlaceID != nil {
		if err := uc.checkItemPlaces(ctx, a.trip.DestinationID, []string{*n.PlaceID}); err != nil {
			return nil, err
		}
	}
	if n.PaidBy != nil && !joined[*n.PaidBy] {
		return nil, exceptions.ErrBadRequest("paid_by must be a member of the group", nil)
	}

	switch n.SplitMode {
	case entity.SplitEqual:
		var participants []string
		for _, id := range sortedJoined(members) {
			if len(in.Participants) == 0 || slices.Contains(in.Participants, id) {
				participants = append(participants, id)
			}
		}
		for _, id := range in.Participants {
			if !joined[id] {
				return nil, exceptions.ErrBadRequest("participants must be members of the group", nil)
			}
		}
		if len(participants) == 0 {
			return nil, exceptions.ErrBadRequest(rules.ErrSplitEmpty.Error(), nil)
		}
		n.Shares = rules.SplitEqual(n.AmountVnd, participants)
	case entity.SplitExact:
		for _, s := range in.Shares {
			if !joined[s.MemberID] {
				return nil, exceptions.ErrBadRequest("shares must be for members of the group", nil)
			}
			if s.AmountVnd > 0 {
				n.Shares = append(n.Shares, entity.CostShare{MemberID: s.MemberID, AmountVnd: s.AmountVnd})
			}
		}
		if err := rules.ValidateExact(n.AmountVnd, n.Shares); err != nil {
			return nil, exceptions.ErrBadRequest(err.Error(), nil)
		}
	}
	return n, nil
}

func costParams(n *entity.CostNote) map[string]string {
	p := map[string]string{"amount": strconv.FormatInt(n.AmountVnd, 10), "title": n.Title}
	if n.PlaceID != nil {
		p["place_id"] = *n.PlaceID
	}
	return p
}

// CreateCost notes money spent by the group (any joined member).
func (uc *ItineraryUseCases) CreateCost(ctx context.Context, tripID string, caller Caller, in dto.CostNoteDto) (dto.CostsDto, error) {
	a, err := uc.groupAccess(ctx, tripID, caller, needView)
	if err != nil {
		return dto.CostsDto{}, err
	}
	if a.member == nil {
		return dto.CostsDto{}, exceptions.ErrForbidden("Only members of the group can note costs", nil)
	}
	members, err := uc.groups.ListMembers(ctx, a.trip.ID)
	if err != nil {
		return dto.CostsDto{}, exceptions.ErrInternalServerError("Failed to load members", err)
	}
	n, err := uc.noteFromDto(ctx, a, members, in)
	if err != nil {
		return dto.CostsDto{}, err
	}
	n.CreatedBy = a.member.ID
	if err := uc.tx.Execute(ctx, func(txCtx context.Context) error { return uc.groups.SaveNote(txCtx, n) }); err != nil {
		return dto.CostsDto{}, exceptions.ErrInternalServerError("Failed to save the cost", err)
	}
	uc.activity(ctx, a.trip.ID, a.member.Name, "cost_added", costParams(n))
	return uc.costs(ctx, a, in.Lang)
}

// editableNote loads a note the caller may change: its creator, the owner or the treasurer.
func (uc *ItineraryUseCases) editableNote(ctx context.Context, a *tripAccess, noteID string) (*entity.CostNote, error) {
	n, err := uc.groups.FindNote(ctx, a.trip.ID, noteID)
	if errors.Is(err, domain.ErrNotFound) {
		return nil, exceptions.ErrNotFound("Cost note not found", nil)
	}
	if err != nil {
		return nil, exceptions.ErrInternalServerError("Failed to load the cost", err)
	}
	if !a.canManageCosts() && (a.member == nil || a.member.ID != n.CreatedBy) {
		return nil, exceptions.ErrForbidden("Only the note's author, the owner or the treasurer can change it", nil)
	}
	return n, nil
}

func (uc *ItineraryUseCases) UpdateCost(ctx context.Context, tripID, noteID string, caller Caller, in dto.CostNoteDto) (dto.CostsDto, error) {
	a, err := uc.groupAccess(ctx, tripID, caller, needView)
	if err != nil {
		return dto.CostsDto{}, err
	}
	old, err := uc.editableNote(ctx, a, noteID)
	if err != nil {
		return dto.CostsDto{}, err
	}
	members, err := uc.groups.ListMembers(ctx, a.trip.ID)
	if err != nil {
		return dto.CostsDto{}, exceptions.ErrInternalServerError("Failed to load members", err)
	}
	n, err := uc.noteFromDto(ctx, a, members, in)
	if err != nil {
		return dto.CostsDto{}, err
	}
	n.ID, n.CreatedBy = old.ID, old.CreatedBy
	if err := uc.tx.Execute(ctx, func(txCtx context.Context) error { return uc.groups.SaveNote(txCtx, n) }); err != nil {
		return dto.CostsDto{}, exceptions.ErrInternalServerError("Failed to save the cost", err)
	}
	uc.activity(ctx, a.trip.ID, actorName(a, caller), "cost_updated", costParams(n))
	return uc.costs(ctx, a, in.Lang)
}

func (uc *ItineraryUseCases) DeleteCost(ctx context.Context, tripID, noteID string, caller Caller, lang string) (dto.CostsDto, error) {
	a, err := uc.groupAccess(ctx, tripID, caller, needView)
	if err != nil {
		return dto.CostsDto{}, err
	}
	n, err := uc.editableNote(ctx, a, noteID)
	if err != nil {
		return dto.CostsDto{}, err
	}
	if err := uc.groups.DeleteNote(ctx, a.trip.ID, n.ID); err != nil {
		return dto.CostsDto{}, exceptions.ErrInternalServerError("Failed to delete the cost", err)
	}
	uc.activity(ctx, a.trip.ID, actorName(a, caller), "cost_deleted", costParams(n))
	return uc.costs(ctx, a, lang)
}
