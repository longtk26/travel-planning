package domain

import (
	"context"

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
	// CountMemberNotes counts notes a member paid, created or shares in (to protect their ledger on removal).
	CountMemberNotes(ctx context.Context, memberID string) (int64, error)
}
