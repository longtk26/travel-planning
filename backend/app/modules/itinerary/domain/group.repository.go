package domain

import (
	"context"
	"time"

	"github.com/longtk26/travel-planning/backend/app/modules/itinerary/domain/entity"
)

// IGroupRepository stores group trips (Epic 5): the group, its members, the activity feed and cost notes.
type IGroupRepository interface {
	// CreateGroup inserts the group and its first member (the owner). Run inside a transaction.
	CreateGroup(ctx context.Context, g *entity.Group, owner *entity.Member) error
	FindGroup(ctx context.Context, tripID string) (*entity.Group, error)
	FindGroupByInvite(ctx context.Context, code string) (*entity.Group, error)
	UpdateGroup(ctx context.Context, g *entity.Group) error

	// ListMembers returns every member (left ones included) in member-code order, with avatars and claimers' names.
	ListMembers(ctx context.Context, tripID string) ([]entity.Member, error)
	AddMember(ctx context.Context, m *entity.Member) error
	UpdateMember(ctx context.Context, m *entity.Member) error
	// LinkEmail gives an account the member slots added with its email that are still waiting for an account
	// (one per trip, skipping trips the user already joined) and names them after the account. Returns slots linked.
	LinkEmail(ctx context.Context, userID, email, name string) (int64, error)
	// TripIDsOfUser lists the trips where the user is a joined member.
	TripIDsOfUser(ctx context.Context, userID string) ([]string, error)
	// MemberCounts returns joined members per trip.
	MemberCounts(ctx context.Context, tripIDs []string) (map[string]int, error)

	AddActivity(ctx context.Context, a *entity.Activity) error
	ListActivity(ctx context.Context, tripID string, limit int) ([]entity.Activity, error)

	ListNotes(ctx context.Context, tripID string) ([]entity.CostNote, error)
	FindNote(ctx context.Context, tripID, noteID string) (*entity.CostNote, error)
	// SaveNote inserts or updates a note and replaces its shares. Run inside a transaction.
	SaveNote(ctx context.Context, n *entity.CostNote) error
	DeleteNote(ctx context.Context, tripID, noteID string) error
	// CountMemberNotes counts the notes a member paid, created or shares in, and the payments they sent or received
	// (to protect their ledger on removal).
	CountMemberNotes(ctx context.Context, memberID string) (int64, error)

	// ListPayouts returns the trip's unexpired payouts without their images.
	ListPayouts(ctx context.Context, tripID string, now time.Time) ([]entity.Payout, error)
	// FindPayout returns one unexpired payout with its image.
	FindPayout(ctx context.Context, tripID, memberID string, now time.Time) (*entity.Payout, error)
	// SavePayout inserts or replaces a member's payout.
	SavePayout(ctx context.Context, p *entity.Payout) error
	DeletePayout(ctx context.Context, tripID, memberID string) error
	// DeleteTripPayouts forgets every payout of the trip (once the group is settled).
	DeleteTripPayouts(ctx context.Context, tripID string) error
	// PurgeExpiredPayouts deletes payouts past their expiry; returns how many.
	PurgeExpiredPayouts(ctx context.Context, now time.Time) (int64, error)

	ListPayments(ctx context.Context, tripID string) ([]entity.Payment, error)
	FindPayment(ctx context.Context, tripID, paymentID string) (*entity.Payment, error)
	AddPayment(ctx context.Context, p *entity.Payment) error
	ConfirmPayment(ctx context.Context, tripID, paymentID string, at time.Time) error
	DeletePayment(ctx context.Context, tripID, paymentID string) error
}
