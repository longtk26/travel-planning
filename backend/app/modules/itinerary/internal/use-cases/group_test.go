package usecases

import (
	"context"
	"net/http"
	"testing"

	"github.com/longtk26/travel-planning/backend/app/modules/itinerary/dto"
)

func user(id, name string) Caller { return Caller{UserID: id, Name: name} }

func ptr[T any](v T) *T { return &v }

func memberByName(t *testing.T, g dto.GroupDto, name string) dto.MemberDto {
	t.Helper()
	for _, m := range g.Members {
		if m.Name == name {
			return m
		}
	}
	t.Fatalf("no member %q in %+v", name, g.Members)
	return dto.MemberDto{}
}

func TestGroupTripFromCreationToBills(t *testing.T) {
	env := newEnv(nil)
	ctx := context.Background()
	id, token := createTrip(t, env)
	an := Caller{Token: token, UserID: "user-an", Name: "An"}
	binh, chi := user("user-binh", "Bình"), user("user-chi", "Chi (Google)")

	// E5-S1: signing in with the trip's token attaches it to An's account; An creates the group.
	if _, err := env.uc.CreateGroup(ctx, id, Caller{Token: token}, dto.CreateGroupDto{Name: "x"}); status(err) != http.StatusUnauthorized {
		t.Fatalf("creating a group needs an account: %v", err)
	}
	g, err := env.uc.CreateGroup(ctx, id, an, dto.CreateGroupDto{Name: "Đà Lạt cuối năm"})
	if err != nil {
		t.Fatal(err)
	}
	if g.Invite == nil || !g.Invite.Valid || len(g.Members) != 1 || g.Members[0].Code != "M01" || g.Members[0].Role != "owner" {
		t.Fatalf("group = %+v", g)
	}
	if owner := env.trips.trips[id].OwnerID; owner == nil || *owner != "user-an" {
		t.Fatal("the trip now belongs to An's account")
	}
	if _, err := env.uc.GetTrip(ctx, id, Caller{Token: token}, "vi"); status(err) != http.StatusNotFound {
		t.Fatal("once owned by an account, the token alone no longer opens the trip")
	}
	code := g.Invite.Code

	// E5-S2: Bình previews and joins; members see the plan but only the owner edits it by default.
	preview, err := env.uc.GetInvite(ctx, code, binh, "vi")
	if err != nil || !preview.Valid || preview.OwnerName != "An" || preview.MemberCount != 1 {
		t.Fatalf("preview = %+v %v", preview, err)
	}
	if res, err := env.uc.JoinInvite(ctx, code, binh, dto.JoinDto{}); err != nil || res.Status != "joined" {
		t.Fatalf("join = %+v %v", res, err)
	}
	if _, err := env.uc.GetTrip(ctx, id, binh, "vi"); err != nil {
		t.Fatalf("members see the trip: %v", err)
	}
	pace := "relaxed"
	if _, err := env.uc.UpdateTrip(ctx, id, binh, dto.UpdateTripDto{Pace: &pace}); status(err) != http.StatusForbidden {
		t.Fatalf("only the owner edits by default: %v", err)
	}
	members := "members"
	if _, err := env.uc.UpdateGroup(ctx, id, binh, dto.UpdateGroupDto{EditPermission: &members}); status(err) != http.StatusForbidden {
		t.Fatal("members cannot change group settings")
	}
	if _, err := env.uc.UpdateGroup(ctx, id, an, dto.UpdateGroupDto{EditPermission: &members}); err != nil {
		t.Fatal(err)
	}
	if d, err := env.uc.UpdateTrip(ctx, id, binh, dto.UpdateTripDto{Pace: &pace}); err != nil || !d.Access.CanEdit || d.Access.Role != "member" {
		t.Fatalf("with 'all members' Bình edits: %+v %v", d.Access, err)
	}

	// E5-S3: added by an email nobody signed up with; Chi (another Google email) claims the slot and An approves.
	g, err = env.uc.AddMember(ctx, id, an, dto.AddMemberDto{Email: "Chi.Nguyen@example.com"})
	if err != nil {
		t.Fatal(err)
	}
	guest := memberByName(t, g, "chi.nguyen")
	if !guest.IsGuest || guest.Code != "M03" || guest.Email != "chi.nguyen@example.com" {
		t.Fatalf("guest = %+v", guest)
	}
	if _, err := env.uc.AddMember(ctx, id, an, dto.AddMemberDto{Email: "chi.nguyen@EXAMPLE.com"}); status(err) != http.StatusConflict {
		t.Fatalf("the same email twice: %v", err)
	}
	if res, err := env.uc.JoinInvite(ctx, code, chi, dto.JoinDto{ClaimMemberID: &guest.ID}); err != nil || res.Status != "pending" {
		t.Fatalf("claim = %+v %v", res, err)
	}
	if _, err := env.uc.GetTrip(ctx, id, chi, "vi"); status(err) != http.StatusNotFound {
		t.Fatal("a pending claim does not open the trip yet")
	}
	if g, err = env.uc.ResolveClaim(ctx, id, guest.ID, an, true, "vi"); err != nil {
		t.Fatal(err)
	}
	if m := memberByName(t, g, "chi.nguyen"); m.IsGuest {
		t.Fatal("the slot now belongs to Chi's account")
	}
	if _, err := env.uc.GetTrip(ctx, id, chi, "vi"); err != nil {
		t.Fatalf("approved: Chi sees the trip: %v", err)
	}

	// E5-S8: notes split equally or exactly; E5-S9: bills, balances and transfers.
	if _, err := env.uc.GenerateItinerary(ctx, id, an, dto.GenerateDto{}); err != nil {
		t.Fatal(err)
	}
	anID, binhID, chiID := memberByName(t, g, "An").ID, memberByName(t, g, "Bình").ID, guest.ID
	costs, err := env.uc.CreateCost(ctx, id, binh, dto.CostNoteDto{
		PlaceID: ptr(pFood1), DayIndex: ptr(0), Category: "food", AmountVnd: 300_000, PaidBy: &anID,
		SplitMode: "equal", SpentOn: "2026-12-05",
	})
	if err != nil {
		t.Fatal(err)
	}
	if costs.Notes[0].Place == nil || costs.Notes[0].Place.Name != "Place "+pFood1 {
		t.Fatalf("note place = %+v", costs.Notes[0].Place)
	}
	_, err = env.uc.CreateCost(ctx, id, chi, dto.CostNoteDto{
		Title: "Cà phê", Category: "food", AmountVnd: 90_000, PaidBy: &binhID, SplitMode: "exact", SpentOn: "2026-12-05",
		Shares: []dto.ShareDto{{MemberID: anID, AmountVnd: 30_000}, {MemberID: binhID, AmountVnd: 60_000}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := env.uc.CreateCost(ctx, id, chi, dto.CostNoteDto{Title: "x", Category: "food", AmountVnd: 90_000, SplitMode: "exact",
		SpentOn: "2026-12-05", Shares: []dto.ShareDto{{MemberID: anID, AmountVnd: 10_000}}}); status(err) != http.StatusBadRequest {
		t.Fatalf("exact shares must add up: %v", err)
	}
	costs, err = env.uc.ListCosts(ctx, id, an, "vi")
	if err != nil {
		t.Fatal(err)
	}
	b := costs.Bill
	if b.TotalVnd != 390_000 || len(b.Members) != 3 {
		t.Fatalf("bill = %+v", b)
	}
	byID := map[string]int64{}
	for _, m := range b.Members {
		byID[m.MemberID] = m.BalanceVnd
	}
	// An paid 300k, owes 100k + 30k → +170k; Bình paid 90k, owes 100k + 60k → −70k; Chi owes 100k.
	if byID[anID] != 170_000 || byID[binhID] != -70_000 || byID[chiID] != -100_000 {
		t.Fatalf("balances = %v", byID)
	}
	if len(b.Transfers) != 2 || b.Transfers[0].From != chiID || b.Transfers[0].To != anID {
		t.Fatalf("transfers = %+v", b.Transfers)
	}
	if costs.Estimate == nil || len(costs.Places) == 0 {
		t.Fatalf("estimate and itinerary places expected: %+v %d", costs.Estimate, len(costs.Places))
	}

	// Only the author, the owner or the treasurer edit a note.
	chiNote := costs.Notes[1].ID
	if _, err := env.uc.DeleteCost(ctx, id, chiNote, binh, "vi"); status(err) != http.StatusForbidden {
		t.Fatalf("Bình cannot delete Chi's note: %v", err)
	}
	if _, err := env.uc.ChangeRole(ctx, id, binhID, an, dto.ChangeRoleDto{Role: "treasurer"}); err != nil {
		t.Fatal(err)
	}
	if _, err := env.uc.DeleteCost(ctx, id, chiNote, binh, "vi"); err != nil {
		t.Fatalf("the treasurer can: %v", err)
	}

	// E5-S4: removing a member with notes needs confirmation; their lines stay.
	if _, err := env.uc.RemoveMember(ctx, id, chiID, an, dto.RemoveMemberQueryDto{}); status(err) != http.StatusConflict {
		t.Fatalf("removing Chi needs confirmation: %v", err)
	}
	if _, err := env.uc.RemoveMember(ctx, id, chiID, an, dto.RemoveMemberQueryDto{Confirm: true}); err != nil {
		t.Fatal(err)
	}
	costs, _ = env.uc.ListCosts(ctx, id, an, "vi")
	if len(costs.Bill.Members) != 3 {
		t.Fatal("a removed member keeps their bill")
	}
	if _, err := env.uc.GetTrip(ctx, id, chi, "vi"); status(err) != http.StatusNotFound {
		t.Fatal("a removed member no longer sees the trip")
	}

	// Ownership moves to Bình; An stays as a member. Bình's trips list shows it.
	if _, err := env.uc.TransferOwnership(ctx, id, binhID, an, "vi"); err != nil {
		t.Fatal(err)
	}
	if owner := env.trips.trips[id].OwnerID; *owner != "user-binh" {
		t.Fatal("trip owner is Bình")
	}
	if _, err := env.uc.InviteAction(ctx, id, an, dto.InviteActionDto{Action: "revoke"}); status(err) != http.StatusForbidden {
		t.Fatalf("An is no longer the owner: %v", err)
	}
	if _, err := env.uc.InviteAction(ctx, id, binh, dto.InviteActionDto{Action: "revoke"}); err != nil {
		t.Fatal(err)
	}
	if _, err := env.uc.GetInvite(ctx, code, binh, "vi"); status(err) != http.StatusNotFound {
		t.Fatal("a revoked link is unknown")
	}
	list, err := env.uc.ListMyTrips(ctx, nil, an, "vi")
	if err != nil || len(list.Items) != 1 || list.Items[0].Role != "member" || list.Items[0].MemberCount != 2 {
		t.Fatalf("An's trips = %+v %v", list.Items, err)
	}
}

func TestSignInAttachesAnonymousTrips(t *testing.T) {
	env := newEnv(nil)
	ctx := context.Background()
	id, token := createTrip(t, env)
	list, err := env.uc.ListMyTrips(ctx, map[string]string{id: token}, user("u1", "An"), "vi")
	if err != nil || len(list.Items) != 1 {
		t.Fatalf("list = %+v %v", list, err)
	}
	if owner := env.trips.trips[id].OwnerID; owner == nil || *owner != "u1" {
		t.Fatal("signing in attaches the browser's trips")
	}
	if list, _ := env.uc.ListMyTrips(ctx, nil, user("u1", "An"), "vi"); len(list.Items) != 1 {
		t.Fatal("owned trips are listed without the cookie")
	}
	if list, _ := env.uc.ListMyTrips(ctx, map[string]string{id: token}, Caller{}, "vi"); len(list.Items) != 0 {
		t.Fatal("signed out, the token alone no longer lists an owned trip")
	}
}

func TestAddMemberByEmail(t *testing.T) {
	env := newEnv(nil)
	env.uc.users = fakeUsers{"dung@example.com": {ID: "user-dung", Name: "Dũng", Email: "dung@example.com", AvatarURL: "https://photo/dung"}}
	ctx := context.Background()
	id, token := createTrip(t, env)
	an := Caller{Token: token, UserID: "user-an", Name: "An"}
	if _, err := env.uc.CreateGroup(ctx, id, an, dto.CreateGroupDto{Name: "G"}); err != nil {
		t.Fatal(err)
	}

	// An email with an account joins at once, under its Google name.
	g, err := env.uc.AddMember(ctx, id, an, dto.AddMemberDto{Email: "DUNG@example.com"})
	if err != nil {
		t.Fatal(err)
	}
	if m := memberByName(t, g, "Dũng"); m.IsGuest {
		t.Fatalf("an existing account is linked at once: %+v", m)
	}
	if _, err := env.uc.GetTrip(ctx, id, user("user-dung", "Dũng"), "vi"); err != nil {
		t.Fatalf("Dũng sees the trip: %v", err)
	}

	// An unknown email waits with a placeholder; signing in with it links the slot and lists the trip.
	g, err = env.uc.AddMember(ctx, id, an, dto.AddMemberDto{Email: "em@example.com"})
	if err != nil {
		t.Fatal(err)
	}
	if m := memberByName(t, g, "em"); !m.IsGuest {
		t.Fatalf("no account yet: %+v", m)
	}
	em := Caller{UserID: "user-em", Email: "Em@Example.com", Name: "Em Gái"}
	list, err := env.uc.ListMyTrips(ctx, nil, em, "vi")
	if err != nil || len(list.Items) != 1 || list.Items[0].Role != "member" {
		t.Fatalf("signing in with the email lists the trip: %+v %v", list.Items, err)
	}
	g, err = env.uc.GetGroup(ctx, id, em, "vi")
	if err != nil {
		t.Fatal(err)
	}
	if m := memberByName(t, g, "Em Gái"); m.IsGuest || !m.IsMe || m.Email != "" {
		t.Fatalf("linked and renamed; emails are for the owner only: %+v", m)
	}
	if n := len(g.Members); n != 3 {
		t.Fatalf("no duplicate slot: %d members", n)
	}
}

func TestJoiningWithTheAddedEmailTakesThatSlot(t *testing.T) {
	env := newEnv(nil)
	ctx := context.Background()
	id, token := createTrip(t, env)
	an := Caller{Token: token, UserID: "user-an", Name: "An"}
	g, err := env.uc.CreateGroup(ctx, id, an, dto.CreateGroupDto{Name: "G"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := env.uc.AddMember(ctx, id, an, dto.AddMemberDto{Email: "lan@example.com"}); err != nil {
		t.Fatal(err)
	}
	lan := Caller{UserID: "user-lan", Email: "lan@example.com", Name: "Lan"}
	if res, err := env.uc.JoinInvite(ctx, g.Invite.Code, lan, dto.JoinDto{}); err != nil || res.Status != "joined" {
		t.Fatalf("join = %+v %v", res, err)
	}
	g, _ = env.uc.GetGroup(ctx, id, an, "vi")
	if len(g.Members) != 2 || memberByName(t, g, "Lan").Code != "M02" {
		t.Fatalf("Lan takes the M02 slot added for her email: %+v", g.Members)
	}
}
