package usecases

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	accountin "github.com/longtk26/travel-planning/backend/app/modules/account/ports/in"
	"github.com/longtk26/travel-planning/backend/app/modules/itinerary/domain"
	"github.com/longtk26/travel-planning/backend/app/modules/itinerary/domain/entity"
)

// In-memory group repository (Epic 5).
type fakeGroups struct {
	groups     map[string]*entity.Group
	members    []*entity.Member
	activities []entity.Activity
	notes      map[string]*entity.CostNote
	payouts    map[string]entity.Payout // by member id
	payments   []entity.Payment
	n          int
}

func newFakeGroups() *fakeGroups {
	return &fakeGroups{groups: map[string]*entity.Group{}, notes: map[string]*entity.CostNote{}, payouts: map[string]entity.Payout{}}
}

func (f *fakeGroups) id(prefix string) string {
	f.n++
	return fmt.Sprintf("%s-0000-0000-0000-%012d", prefix, f.n)
}

func (f *fakeGroups) CreateGroup(ctx context.Context, g *entity.Group, owner *entity.Member) error {
	c := *g
	f.groups[g.TripID] = &c
	return f.AddMember(ctx, owner)
}

func (f *fakeGroups) FindGroup(_ context.Context, tripID string) (*entity.Group, error) {
	if g, ok := f.groups[tripID]; ok {
		c := *g
		return &c, nil
	}
	return nil, domain.ErrNotFound
}

func (f *fakeGroups) FindGroupByInvite(_ context.Context, code string) (*entity.Group, error) {
	for _, g := range f.groups {
		if g.InviteCode != nil && *g.InviteCode == code {
			c := *g
			return &c, nil
		}
	}
	return nil, domain.ErrNotFound
}

func (f *fakeGroups) UpdateGroup(_ context.Context, g *entity.Group) error {
	c := *g
	f.groups[g.TripID] = &c
	return nil
}

func (f *fakeGroups) ListMembers(_ context.Context, tripID string) ([]entity.Member, error) {
	var out []entity.Member
	for _, m := range f.members {
		if m.TripID == tripID {
			out = append(out, *m)
		}
	}
	slices.SortFunc(out, func(a, b entity.Member) int {
		if len(a.Code) != len(b.Code) {
			return len(a.Code) - len(b.Code)
		}
		return strings.Compare(a.Code, b.Code)
	})
	return out, nil
}

func (f *fakeGroups) AddMember(_ context.Context, m *entity.Member) error {
	for _, x := range f.members {
		if x.TripID == m.TripID && (x.Code == m.Code ||
			(m.UserID != nil && x.UserID != nil && *x.UserID == *m.UserID && x.Status == entity.MemberJoined && m.Status == entity.MemberJoined)) {
			return fmt.Errorf("unique violation")
		}
	}
	m.ID = f.id("70000000")
	c := *m
	f.members = append(f.members, &c)
	return nil
}

func (f *fakeGroups) UpdateMember(_ context.Context, m *entity.Member) error {
	for i, x := range f.members {
		if x.ID == m.ID {
			c := *m
			f.members[i] = &c
		}
	}
	return nil
}

func (f *fakeGroups) TripIDsOfUser(_ context.Context, userID string) ([]string, error) {
	var out []string
	for _, m := range f.members {
		if m.UserID != nil && *m.UserID == userID && m.Status == entity.MemberJoined {
			out = append(out, m.TripID)
		}
	}
	return out, nil
}

func (f *fakeGroups) MemberCounts(_ context.Context, tripIDs []string) (map[string]int, error) {
	out := map[string]int{}
	for _, m := range f.members {
		if slices.Contains(tripIDs, m.TripID) && m.Status == entity.MemberJoined {
			out[m.TripID]++
		}
	}
	return out, nil
}

func (f *fakeGroups) AddActivity(_ context.Context, a *entity.Activity) error {
	f.activities = append(f.activities, *a)
	return nil
}

func (f *fakeGroups) ListActivity(_ context.Context, tripID string, limit int) ([]entity.Activity, error) {
	var out []entity.Activity
	for i := len(f.activities) - 1; i >= 0 && len(out) < limit; i-- {
		if f.activities[i].TripID == tripID {
			out = append(out, f.activities[i])
		}
	}
	return out, nil
}

func (f *fakeGroups) ListNotes(_ context.Context, tripID string) ([]entity.CostNote, error) {
	var out []entity.CostNote
	for _, n := range f.notes {
		if n.TripID == tripID {
			out = append(out, *n)
		}
	}
	slices.SortFunc(out, func(a, b entity.CostNote) int { return strings.Compare(a.ID, b.ID) })
	return out, nil
}

func (f *fakeGroups) FindNote(_ context.Context, tripID, noteID string) (*entity.CostNote, error) {
	if n, ok := f.notes[noteID]; ok && n.TripID == tripID {
		c := *n
		return &c, nil
	}
	return nil, domain.ErrNotFound
}

func (f *fakeGroups) SaveNote(_ context.Context, n *entity.CostNote) error {
	if n.ID == "" {
		n.ID = f.id("80000000")
	}
	c := *n
	f.notes[n.ID] = &c
	return nil
}

func (f *fakeGroups) DeleteNote(_ context.Context, tripID, noteID string) error {
	delete(f.notes, noteID)
	return nil
}

func (f *fakeGroups) CountMemberNotes(_ context.Context, memberID string) (int64, error) {
	var n int64
	for _, note := range f.notes {
		hit := note.CreatedBy == memberID || (note.PaidBy != nil && *note.PaidBy == memberID)
		for _, s := range note.Shares {
			hit = hit || (s.MemberID == memberID && s.AmountVnd > 0)
		}
		if hit {
			n++
		}
	}
	for _, p := range f.payments {
		if p.From == memberID || p.To == memberID {
			n++
		}
	}
	return n, nil
}

func (f *fakeGroups) LinkEmail(_ context.Context, userID, email, name string) (int64, error) {
	var n int64
	for _, m := range f.members {
		if m.UserID != nil || m.Status != entity.MemberJoined || !strings.EqualFold(m.Email, email) {
			continue
		}
		taken := false
		for _, o := range f.members {
			taken = taken || (o.TripID == m.TripID && o.UserID != nil && *o.UserID == userID && o.Status == entity.MemberJoined)
		}
		if taken {
			continue
		}
		u := userID
		m.UserID = &u
		if name != "" {
			m.Name = name
		}
		n++
	}
	return n, nil
}

// fakeUsers is the account directory: who has signed up, by email.
type fakeUsers map[string]accountin.UserRef

func (f fakeUsers) FindByEmail(_ context.Context, email string) (*accountin.UserRef, error) {
	if u, ok := f[strings.ToLower(email)]; ok {
		return &u, nil
	}
	return nil, nil
}

func (f *fakeGroups) ListPayouts(_ context.Context, tripID string, now time.Time) ([]entity.Payout, error) {
	out := []entity.Payout{}
	for _, p := range f.payouts {
		if p.TripID == tripID && p.ExpiresAt.After(now) {
			p.Image = nil
			out = append(out, p)
		}
	}
	return out, nil
}

func (f *fakeGroups) FindPayout(_ context.Context, tripID, memberID string, now time.Time) (*entity.Payout, error) {
	p, ok := f.payouts[memberID]
	if !ok || p.TripID != tripID || !p.ExpiresAt.After(now) {
		return nil, domain.ErrNotFound
	}
	return &p, nil
}

func (f *fakeGroups) SavePayout(_ context.Context, p *entity.Payout) error {
	cp := *p
	cp.UpdatedAt = time.Now()
	f.payouts[p.MemberID] = cp
	return nil
}

func (f *fakeGroups) DeletePayout(_ context.Context, tripID, memberID string) error {
	delete(f.payouts, memberID)
	return nil
}

func (f *fakeGroups) DeleteTripPayouts(_ context.Context, tripID string) error {
	for id, p := range f.payouts {
		if p.TripID == tripID {
			delete(f.payouts, id)
		}
	}
	return nil
}

func (f *fakeGroups) PurgeExpiredPayouts(_ context.Context, now time.Time) (int64, error) {
	var n int64
	for id, p := range f.payouts {
		if !p.ExpiresAt.After(now) {
			delete(f.payouts, id)
			n++
		}
	}
	return n, nil
}

func (f *fakeGroups) ListPayments(_ context.Context, tripID string) ([]entity.Payment, error) {
	out := []entity.Payment{}
	for _, p := range f.payments {
		if p.TripID == tripID {
			out = append(out, p)
		}
	}
	return out, nil
}

func (f *fakeGroups) FindPayment(_ context.Context, tripID, paymentID string) (*entity.Payment, error) {
	for _, p := range f.payments {
		if p.TripID == tripID && p.ID == paymentID {
			return &p, nil
		}
	}
	return nil, domain.ErrNotFound
}

func (f *fakeGroups) AddPayment(_ context.Context, p *entity.Payment) error {
	p.ID, p.CreatedAt = f.id("p"), time.Now()
	f.payments = append(f.payments, *p)
	return nil
}

func (f *fakeGroups) ConfirmPayment(_ context.Context, tripID, paymentID string, at time.Time) error {
	for i := range f.payments {
		if f.payments[i].ID == paymentID {
			f.payments[i].Status, f.payments[i].ConfirmedAt = entity.PaymentConfirmed, &at
		}
	}
	return nil
}

func (f *fakeGroups) DeletePayment(_ context.Context, tripID, paymentID string) error {
	f.payments = slices.DeleteFunc(f.payments, func(p entity.Payment) bool { return p.ID == paymentID })
	return nil
}
