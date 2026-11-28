package usecases

import (
	"context"
	"crypto/rand"
	"errors"
	"math/big"
	"slices"
	"strings"
	"time"

	accountin "github.com/longtk26/travel-planning/backend/app/modules/account/ports/in"
	"github.com/longtk26/travel-planning/backend/app/modules/itinerary/domain"
	"github.com/longtk26/travel-planning/backend/app/modules/itinerary/domain/entity"
	"github.com/longtk26/travel-planning/backend/app/modules/itinerary/domain/rules"
	"github.com/longtk26/travel-planning/backend/app/modules/itinerary/dto"
	"github.com/longtk26/travel-planning/backend/pkg/exceptions"
)

// Group trips (Epic 5): create, view, settings, invite, guests, roles, ownership, removal and guest-slot claims.

const (
	inviteValidity  = 14 * 24 * time.Hour
	activityShown   = 50
	inviteAlphabet  = "abcdefghjkmnpqrstuvwxyz23456789" // no 0/o/1/l/i: easy to read aloud
	inviteCodeChars = 10
)

var (
	errNotGroup     = exceptions.ErrNotFound("This trip is not a group trip", nil)
	errNeedAccount  = exceptions.ErrUnauthorized("Sign in with Google to continue", nil)
	errMemberAbsent = exceptions.ErrNotFound("Member not found", nil)
)

func newInviteCode() string {
	b := make([]byte, inviteCodeChars)
	for i := range b {
		n, err := rand.Int(rand.Reader, big.NewInt(int64(len(inviteAlphabet))))
		if err != nil {
			panic(err)
		}
		b[i] = inviteAlphabet[n.Int64()]
	}
	return string(b)
}

// groupAccess authorizes and requires a group.
func (uc *ItineraryUseCases) groupAccess(ctx context.Context, tripID string, caller Caller, n need) (*tripAccess, error) {
	a, err := uc.authorize(ctx, tripID, caller, n)
	if err != nil {
		return nil, err
	}
	if a.group == nil {
		return nil, errNotGroup
	}
	return a, nil
}

func (uc *ItineraryUseCases) activity(ctx context.Context, tripID, actor, kind string, params map[string]string) {
	if err := uc.groups.AddActivity(ctx, &entity.Activity{TripID: tripID, ActorName: actor, Kind: kind, Params: params}); err != nil {
		uc.logger.Warn().Err(err).Str("trip", tripID).Msg("failed to record group activity")
	}
}

func actorName(a *tripAccess, caller Caller) string {
	if a != nil && a.member != nil {
		return a.member.Name
	}
	return caller.Name
}

func memberCodes(members []entity.Member) []string {
	out := make([]string, 0, len(members))
	for _, m := range members {
		out = append(out, m.Code)
	}
	return out
}

func joinedCount(members []entity.Member) int {
	n := 0
	for _, m := range members {
		if m.Status == entity.MemberJoined {
			n++
		}
	}
	return n
}

func findMember(members []entity.Member, id string) *entity.Member {
	for i := range members {
		if members[i].ID == id {
			return &members[i]
		}
	}
	return nil
}

func (uc *ItineraryUseCases) groupTrip(ctx context.Context, trip *entity.Trip, lang string) dto.GroupTripDto {
	out := dto.GroupTripDto{ID: trip.ID, StartDate: trip.StartDate.Format("2006-01-02"), Days: trip.Days, Nights: trip.Nights}
	if d, err := uc.catalog.FindPlanningDestinationByID(ctx, trip.DestinationID); err == nil {
		out.Destination = destinationRef(&planningContext{destination: d}, normLang(lang))
	}
	return out
}

func memberDtos(members []entity.Member, me *entity.Member, manager bool) []dto.MemberDto {
	out := make([]dto.MemberDto, 0, len(members))
	for _, m := range members {
		d := dto.MemberDto{ID: m.ID, Name: m.Name, AvatarURL: m.AvatarURL, Role: string(m.Role), Status: string(m.Status),
			Code: m.Code, IsGuest: m.IsGuest(), IsMe: me != nil && me.ID == m.ID, JoinedAt: m.JoinedAt}
		if manager {
			d.Phone, d.Email = m.Phone, m.Email
			if m.ClaimUserID != nil {
				d.ClaimName = m.ClaimName
			}
		}
		out = append(out, d)
	}
	return out
}

// CreateGroup turns the caller's trip into a group trip (E5-S1): the owner becomes member M01, an invite link valid
// for 14 days is created.
func (uc *ItineraryUseCases) CreateGroup(ctx context.Context, tripID string, caller Caller, in dto.CreateGroupDto) (dto.GroupDto, error) {
	if !caller.SignedIn() {
		return dto.GroupDto{}, errNeedAccount
	}
	a, err := uc.authorize(ctx, tripID, caller, needManage)
	if err != nil {
		return dto.GroupDto{}, err
	}
	if a.group != nil {
		return dto.GroupDto{}, exceptions.ErrConflict("This trip is already a group trip", nil)
	}
	if a.trip.OwnerID == nil || *a.trip.OwnerID != caller.UserID {
		return dto.GroupDto{}, exceptions.ErrForbidden("Only the trip's owner can create its group", nil)
	}
	now := uc.now()
	code, expires := newInviteCode(), now.Add(inviteValidity)
	g := &entity.Group{TripID: a.trip.ID, Name: strings.TrimSpace(in.Name), InviteCode: &code, InviteExpiresAt: &expires,
		EditPermission: entity.EditOwnerOnly, MaxMembers: rules.MaxGroupMembers, CreatedBy: caller.UserID}
	user := caller.UserID
	owner := &entity.Member{TripID: a.trip.ID, UserID: &user, Name: memberName(caller.Name), Role: entity.RoleOwner,
		Status: entity.MemberJoined, Code: rules.NextMemberCode(nil), JoinedAt: now}
	err = uc.tx.Execute(ctx, func(txCtx context.Context) error {
		if err := uc.groups.CreateGroup(txCtx, g, owner); err != nil {
			return err
		}
		return uc.groups.AddActivity(txCtx, &entity.Activity{TripID: a.trip.ID, ActorName: owner.Name, Kind: "group_created",
			Params: map[string]string{"name": g.Name}})
	})
	if err != nil {
		return dto.GroupDto{}, exceptions.ErrInternalServerError("Failed to create the group", err)
	}
	return uc.GetGroup(ctx, tripID, caller, in.Lang)
}

func memberName(name string) string {
	name = strings.TrimSpace(name)
	if name == "" {
		return "?"
	}
	if r := []rune(name); len(r) > 80 {
		return string(r[:80])
	}
	return name
}

// GetGroup is the group page: members, roles, the invite (owner only) and the activity feed.
func (uc *ItineraryUseCases) GetGroup(ctx context.Context, tripID string, caller Caller, lang string) (dto.GroupDto, error) {
	a, err := uc.groupAccess(ctx, tripID, caller, needView)
	if err != nil {
		return dto.GroupDto{}, err
	}
	members, err := uc.groups.ListMembers(ctx, a.trip.ID)
	if err != nil {
		return dto.GroupDto{}, exceptions.ErrInternalServerError("Failed to load members", err)
	}
	acts, err := uc.groups.ListActivity(ctx, a.trip.ID, activityShown)
	if err != nil {
		return dto.GroupDto{}, exceptions.ErrInternalServerError("Failed to load activity", err)
	}
	out := dto.GroupDto{
		Trip: uc.groupTrip(ctx, a.trip, lang), Name: a.group.Name, EditPermission: string(a.group.EditPermission),
		MaxMembers: a.group.MaxMembers, Members: memberDtos(members, a.member, a.canManage()), CanManage: a.canManage(),
		Activity: make([]dto.ActivityDto, 0, len(acts)),
	}
	if a.member != nil {
		out.MeID = a.member.ID
	}
	if a.canManage() && a.group.InviteCode != nil && a.group.InviteExpiresAt != nil {
		out.Invite = &dto.InviteDto{Code: *a.group.InviteCode, ExpiresAt: *a.group.InviteExpiresAt, Valid: a.group.InviteValid(uc.now())}
	}
	for _, act := range acts {
		params := act.Params
		if params == nil {
			params = map[string]string{}
		}
		out.Activity = append(out.Activity, dto.ActivityDto{Actor: act.ActorName, Kind: act.Kind, Params: params, CreatedAt: act.CreatedAt})
	}
	return out, nil
}

// UpdateGroup renames the group or changes who may edit the plan (E5-S5).
func (uc *ItineraryUseCases) UpdateGroup(ctx context.Context, tripID string, caller Caller, in dto.UpdateGroupDto) (dto.GroupDto, error) {
	a, err := uc.groupAccess(ctx, tripID, caller, needManage)
	if err != nil {
		return dto.GroupDto{}, err
	}
	g := a.group
	if in.Name != nil {
		g.Name = strings.TrimSpace(*in.Name)
	}
	if in.EditPermission != nil && entity.EditPermission(*in.EditPermission) != g.EditPermission {
		g.EditPermission = entity.EditPermission(*in.EditPermission)
		uc.activity(ctx, g.TripID, actorName(a, caller), "edit_permission", map[string]string{"permission": *in.EditPermission})
	}
	if err := uc.groups.UpdateGroup(ctx, g); err != nil {
		return dto.GroupDto{}, exceptions.ErrInternalServerError("Failed to update the group", err)
	}
	return uc.GetGroup(ctx, tripID, caller, in.Lang)
}

// InviteAction regenerates (new code, new expiry) or revokes the invite link.
func (uc *ItineraryUseCases) InviteAction(ctx context.Context, tripID string, caller Caller, in dto.InviteActionDto) (dto.GroupDto, error) {
	a, err := uc.groupAccess(ctx, tripID, caller, needManage)
	if err != nil {
		return dto.GroupDto{}, err
	}
	g := a.group
	switch in.Action {
	case "regenerate":
		code, days := newInviteCode(), in.Days
		if days == 0 {
			days = int(inviteValidity.Hours() / 24)
		}
		expires := uc.now().AddDate(0, 0, days)
		g.InviteCode, g.InviteExpiresAt = &code, &expires
	case "revoke":
		g.InviteCode, g.InviteExpiresAt = nil, nil
	}
	if err := uc.groups.UpdateGroup(ctx, g); err != nil {
		return dto.GroupDto{}, exceptions.ErrInternalServerError("Failed to update the invite", err)
	}
	return uc.GetGroup(ctx, tripID, caller, in.Lang)
}

// AddMember adds someone by email (E5-S3). An email with an account joins at once with its Google name and photo;
// otherwise the member waits with a placeholder and is linked when that person signs in with Google using the email.
func (uc *ItineraryUseCases) AddMember(ctx context.Context, tripID string, caller Caller, in dto.AddMemberDto) (dto.GroupDto, error) {
	a, err := uc.groupAccess(ctx, tripID, caller, needManage)
	if err != nil {
		return dto.GroupDto{}, err
	}
	email := strings.ToLower(strings.TrimSpace(in.Email))
	members, err := uc.groups.ListMembers(ctx, a.trip.ID)
	if err != nil {
		return dto.GroupDto{}, exceptions.ErrInternalServerError("Failed to load members", err)
	}
	if joinedCount(members) >= a.group.MaxMembers {
		return dto.GroupDto{}, exceptions.ErrConflict("The group is full", nil)
	}
	var account *accountin.UserRef
	if uc.users != nil {
		if account, err = uc.users.FindByEmail(ctx, email); err != nil {
			return dto.GroupDto{}, exceptions.ErrInternalServerError("Failed to look up the email", err)
		}
	}
	for _, m := range members {
		if m.Status != entity.MemberJoined {
			continue
		}
		if strings.EqualFold(m.Email, email) || (account != nil && m.UserID != nil && *m.UserID == account.ID) {
			return dto.GroupDto{}, exceptions.ErrConflict("This person is already in the group", nil)
		}
	}
	m := &entity.Member{TripID: a.trip.ID, Email: email, Name: memberName(strings.SplitN(email, "@", 2)[0]), Role: entity.RoleMember,
		Status: entity.MemberJoined, Code: rules.NextMemberCode(memberCodes(members)), JoinedAt: uc.now()}
	if account != nil {
		id := account.ID
		m.UserID, m.Name = &id, memberName(account.Name)
	}
	if err := uc.groups.AddMember(ctx, m); err != nil {
		return dto.GroupDto{}, exceptions.ErrInternalServerError("Failed to add the member", err)
	}
	uc.activity(ctx, a.trip.ID, actorName(a, caller), "member_added", map[string]string{"member": m.Name})
	return uc.GetGroup(ctx, tripID, caller, in.Lang)
}

// ChangeRole makes a member the treasurer (the previous one becomes a member) or a plain member (E5-S4). The
// treasurer will connect a bank account (Epic 6), so it must be a signed-in member, not a guest.
func (uc *ItineraryUseCases) ChangeRole(ctx context.Context, tripID, memberID string, caller Caller, in dto.ChangeRoleDto) (dto.GroupDto, error) {
	a, err := uc.groupAccess(ctx, tripID, caller, needManage)
	if err != nil {
		return dto.GroupDto{}, err
	}
	members, err := uc.groups.ListMembers(ctx, a.trip.ID)
	if err != nil {
		return dto.GroupDto{}, exceptions.ErrInternalServerError("Failed to load members", err)
	}
	m := findMember(members, memberID)
	switch {
	case m == nil || m.Status != entity.MemberJoined:
		return dto.GroupDto{}, errMemberAbsent
	case m.Role == entity.RoleOwner:
		return dto.GroupDto{}, exceptions.ErrBadRequest("transfer ownership instead of changing the owner's role", nil)
	case entity.Role(in.Role) == entity.RoleTreasurer && m.IsGuest():
		return dto.GroupDto{}, exceptions.ErrBadRequest("a guest cannot be the treasurer: they need a Google account", nil)
	}
	role := entity.Role(in.Role)
	err = uc.tx.Execute(ctx, func(txCtx context.Context) error {
		if role == entity.RoleTreasurer {
			for i := range members {
				if o := &members[i]; o.Role == entity.RoleTreasurer && o.Status == entity.MemberJoined && o.ID != m.ID {
					o.Role = entity.RoleMember
					if err := uc.groups.UpdateMember(txCtx, o); err != nil {
						return err
					}
				}
			}
		}
		m.Role = role
		return uc.groups.UpdateMember(txCtx, m)
	})
	if err != nil {
		return dto.GroupDto{}, exceptions.ErrInternalServerError("Failed to change the role", err)
	}
	uc.activity(ctx, a.trip.ID, actorName(a, caller), "role_changed", map[string]string{"member": m.Name, "role": in.Role})
	return uc.GetGroup(ctx, tripID, caller, in.Lang)
}

// TransferOwnership hands the trip to another signed-in member; the old owner stays as a member.
func (uc *ItineraryUseCases) TransferOwnership(ctx context.Context, tripID, memberID string, caller Caller, lang string) (dto.GroupDto, error) {
	a, err := uc.groupAccess(ctx, tripID, caller, needManage)
	if err != nil {
		return dto.GroupDto{}, err
	}
	members, err := uc.groups.ListMembers(ctx, a.trip.ID)
	if err != nil {
		return dto.GroupDto{}, exceptions.ErrInternalServerError("Failed to load members", err)
	}
	target := findMember(members, memberID)
	switch {
	case target == nil || target.Status != entity.MemberJoined:
		return dto.GroupDto{}, errMemberAbsent
	case target.IsGuest():
		return dto.GroupDto{}, exceptions.ErrBadRequest("a guest cannot own the trip: they need a Google account", nil)
	case target.Role == entity.RoleOwner:
		return uc.GetGroup(ctx, tripID, caller, lang)
	}
	err = uc.tx.Execute(ctx, func(txCtx context.Context) error {
		for i := range members {
			if o := &members[i]; o.Role == entity.RoleOwner && o.Status == entity.MemberJoined {
				o.Role = entity.RoleMember
				if err := uc.groups.UpdateMember(txCtx, o); err != nil {
					return err
				}
			}
		}
		target.Role = entity.RoleOwner
		if err := uc.groups.UpdateMember(txCtx, target); err != nil {
			return err
		}
		return uc.trips.SetOwner(txCtx, a.trip.ID, *target.UserID)
	})
	if err != nil {
		return dto.GroupDto{}, exceptions.ErrInternalServerError("Failed to transfer ownership", err)
	}
	uc.activity(ctx, a.trip.ID, actorName(a, caller), "owner_transferred", map[string]string{"member": target.Name})
	return uc.GetGroup(ctx, tripID, caller, lang)
}

// RemoveMember removes a member (owner) or leaves the group (the member themselves). Someone with cost notes keeps
// their lines in the bills; removing them needs confirm (E5-S4). The owner must hand the trip over before leaving.
func (uc *ItineraryUseCases) RemoveMember(ctx context.Context, tripID, memberID string, caller Caller, in dto.RemoveMemberQueryDto) (dto.GroupDto, error) {
	a, err := uc.groupAccess(ctx, tripID, caller, needView)
	if err != nil {
		return dto.GroupDto{}, err
	}
	self := a.member != nil && a.member.ID == memberID
	if !self && !a.canManage() {
		return dto.GroupDto{}, exceptions.ErrForbidden("Only the trip's owner can remove members", nil)
	}
	members, err := uc.groups.ListMembers(ctx, a.trip.ID)
	if err != nil {
		return dto.GroupDto{}, exceptions.ErrInternalServerError("Failed to load members", err)
	}
	m := findMember(members, memberID)
	switch {
	case m == nil || m.Status != entity.MemberJoined:
		return dto.GroupDto{}, errMemberAbsent
	case m.Role == entity.RoleOwner:
		return dto.GroupDto{}, exceptions.ErrBadRequest("the owner must transfer ownership before leaving", nil)
	}
	if !in.Confirm {
		n, err := uc.groups.CountMemberNotes(ctx, m.ID)
		if err != nil {
			return dto.GroupDto{}, exceptions.ErrInternalServerError("Failed to check costs", err)
		}
		if n > 0 {
			return dto.GroupDto{}, exceptions.ErrConflict("This member has cost notes; confirm to remove them (their lines stay in the bills)", nil)
		}
	}
	now := uc.now()
	m.Status, m.LeftAt, m.Role, m.ClaimUserID = entity.MemberLeft, &now, entity.RoleMember, nil
	if err := uc.groups.UpdateMember(ctx, m); err != nil {
		return dto.GroupDto{}, exceptions.ErrInternalServerError("Failed to remove the member", err)
	}
	kind := "member_removed"
	if self {
		kind = "member_left"
	}
	uc.activity(ctx, a.trip.ID, actorName(a, caller), kind, map[string]string{"member": m.Name})
	if self {
		return dto.GroupDto{}, nil
	}
	return uc.GetGroup(ctx, tripID, caller, in.Lang)
}

// ResolveClaim approves or rejects a user's request to take over a guest slot (E5-S3).
func (uc *ItineraryUseCases) ResolveClaim(ctx context.Context, tripID, memberID string, caller Caller, approve bool, lang string) (dto.GroupDto, error) {
	a, err := uc.groupAccess(ctx, tripID, caller, needManage)
	if err != nil {
		return dto.GroupDto{}, err
	}
	members, err := uc.groups.ListMembers(ctx, a.trip.ID)
	if err != nil {
		return dto.GroupDto{}, exceptions.ErrInternalServerError("Failed to load members", err)
	}
	m := findMember(members, memberID)
	if m == nil || m.ClaimUserID == nil || !m.IsGuest() || m.Status != entity.MemberJoined {
		return dto.GroupDto{}, exceptions.ErrNotFound("No pending claim for this member", nil)
	}
	claimer, claimName := *m.ClaimUserID, m.ClaimName
	if approve {
		for _, o := range members {
			if o.UserID != nil && *o.UserID == claimer && o.Status == entity.MemberJoined {
				return dto.GroupDto{}, exceptions.ErrConflict("This person already joined the group", nil)
			}
		}
		m.UserID = &claimer
	}
	m.ClaimUserID = nil
	if err := uc.groups.UpdateMember(ctx, m); err != nil {
		return dto.GroupDto{}, exceptions.ErrInternalServerError("Failed to resolve the claim", err)
	}
	kind := "claim_rejected"
	if approve {
		kind = "claim_approved"
	}
	uc.activity(ctx, a.trip.ID, actorName(a, caller), kind, map[string]string{"member": m.Name, "user": claimName})
	return uc.GetGroup(ctx, tripID, caller, lang)
}

// inviteGroup finds a group by its invite code; an unknown code is a 404.
func (uc *ItineraryUseCases) inviteGroup(ctx context.Context, code string) (*entity.Group, *entity.Trip, []entity.Member, error) {
	g, err := uc.groups.FindGroupByInvite(ctx, strings.ToLower(strings.TrimSpace(code)))
	if errors.Is(err, domain.ErrNotFound) {
		return nil, nil, nil, exceptions.ErrNotFound("This invite link is not valid", nil)
	}
	if err != nil {
		return nil, nil, nil, exceptions.ErrInternalServerError("Failed to load the invite", err)
	}
	trip, err := uc.trips.FindByID(ctx, g.TripID)
	if err != nil {
		return nil, nil, nil, exceptions.ErrInternalServerError("Failed to load the trip", err)
	}
	members, err := uc.groups.ListMembers(ctx, g.TripID)
	if err != nil {
		return nil, nil, nil, exceptions.ErrInternalServerError("Failed to load members", err)
	}
	return g, trip, members, nil
}

// GetInvite previews a trip from its invite link before joining (E5-S2). Revoked links are unknown codes.
func (uc *ItineraryUseCases) GetInvite(ctx context.Context, code string, caller Caller, lang string) (dto.InvitePreviewDto, error) {
	g, trip, members, err := uc.inviteGroup(ctx, code)
	if err != nil {
		return dto.InvitePreviewDto{}, err
	}
	out := dto.InvitePreviewDto{
		Valid: g.InviteValid(uc.now()), GroupName: g.Name, MemberCount: joinedCount(members),
		Trip: uc.groupTrip(ctx, trip, lang), Guests: []dto.GuestRefDto{},
	}
	switch {
	case !out.Valid:
		out.Reason = "expired"
	case out.MemberCount >= g.MaxMembers:
		out.Valid, out.Reason = false, "full"
	}
	for _, m := range members {
		if m.Status != entity.MemberJoined {
			continue
		}
		if m.Role == entity.RoleOwner {
			out.OwnerName = m.Name
		}
		if caller.SignedIn() && m.UserID != nil && *m.UserID == caller.UserID {
			out.AlreadyMember = true
		}
		if caller.SignedIn() && m.ClaimUserID != nil && *m.ClaimUserID == caller.UserID {
			out.PendingClaim = true
		}
		if m.IsGuest() && m.ClaimUserID == nil {
			out.Guests = append(out.Guests, dto.GuestRefDto{ID: m.ID, Name: m.Name})
		}
	}
	return out, nil
}

// JoinInvite joins the group as a new member, or asks to take over a guest slot (the owner approves).
func (uc *ItineraryUseCases) JoinInvite(ctx context.Context, code string, caller Caller, in dto.JoinDto) (dto.JoinResultDto, error) {
	if !caller.SignedIn() {
		return dto.JoinResultDto{}, errNeedAccount
	}
	g, trip, members, err := uc.inviteGroup(ctx, code)
	if err != nil {
		return dto.JoinResultDto{}, err
	}
	out := dto.JoinResultDto{TripID: trip.ID, Status: "joined"}
	for _, m := range members {
		if m.Status == entity.MemberJoined && m.UserID != nil && *m.UserID == caller.UserID {
			return out, nil // already in: joining twice is harmless
		}
	}
	// Added by email already: take that slot rather than a second one.
	if caller.Email != "" {
		for i := range members {
			if m := &members[i]; m.Status == entity.MemberJoined && m.UserID == nil && strings.EqualFold(m.Email, caller.Email) {
				user := caller.UserID
				m.UserID, m.Name, m.ClaimUserID = &user, memberName(caller.Name), nil
				if err := uc.groups.UpdateMember(ctx, m); err != nil {
					return dto.JoinResultDto{}, exceptions.ErrInternalServerError("Failed to join the group", err)
				}
				uc.activity(ctx, trip.ID, m.Name, "member_joined", nil)
				return out, nil
			}
		}
	}
	if !g.InviteValid(uc.now()) {
		return dto.JoinResultDto{}, exceptions.ErrBadRequest("This invite link has expired; ask the owner for a new one", nil)
	}
	if in.ClaimMemberID != nil {
		m := findMember(members, *in.ClaimMemberID)
		if m == nil || !m.IsGuest() || m.Status != entity.MemberJoined || (m.ClaimUserID != nil && *m.ClaimUserID != caller.UserID) {
			return dto.JoinResultDto{}, exceptions.ErrBadRequest("This name cannot be claimed", nil)
		}
		for i := range members { // one pending claim per user
			if o := &members[i]; o.ClaimUserID != nil && *o.ClaimUserID == caller.UserID && o.ID != m.ID {
				o.ClaimUserID = nil
				if err := uc.groups.UpdateMember(ctx, o); err != nil {
					return dto.JoinResultDto{}, exceptions.ErrInternalServerError("Failed to save the claim", err)
				}
			}
		}
		user := caller.UserID
		m.ClaimUserID = &user
		if err := uc.groups.UpdateMember(ctx, m); err != nil {
			return dto.JoinResultDto{}, exceptions.ErrInternalServerError("Failed to save the claim", err)
		}
		uc.activity(ctx, trip.ID, memberName(caller.Name), "claim_requested", map[string]string{"member": m.Name})
		out.Status = "pending"
		return out, nil
	}
	if joinedCount(members) >= g.MaxMembers {
		return dto.JoinResultDto{}, exceptions.ErrConflict("The group is full", nil)
	}
	user := caller.UserID
	m := &entity.Member{TripID: trip.ID, UserID: &user, Name: memberName(caller.Name), Role: entity.RoleMember,
		Status: entity.MemberJoined, Code: rules.NextMemberCode(memberCodes(members)), JoinedAt: uc.now()}
	if err := uc.groups.AddMember(ctx, m); err != nil {
		return dto.JoinResultDto{}, exceptions.ErrInternalServerError("Failed to join the group", err)
	}
	uc.activity(ctx, trip.ID, m.Name, "member_joined", nil)
	return out, nil
}

// sortedJoined returns the joined members' ids in member-code order.
func sortedJoined(members []entity.Member) []string {
	var out []string
	for _, m := range members {
		if m.Status == entity.MemberJoined {
			out = append(out, m.ID)
		}
	}
	return slices.Clip(out)
}
