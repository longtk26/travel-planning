package entity

import "time"

// Group trips (Epic 5): a trip shared with members, and the costs they note on the way.

type Role string

const (
	RoleOwner     Role = "owner"
	RoleTreasurer Role = "treasurer"
	RoleMember    Role = "member"
)

type MemberStatus string

const (
	MemberJoined MemberStatus = "joined"
	MemberLeft   MemberStatus = "left"
)

type EditPermission string

const (
	EditOwnerOnly  EditPermission = "owner"
	EditAllMembers EditPermission = "members"
)

type Group struct {
	TripID          string
	Name            string
	InviteCode      *string // nil = revoked
	InviteExpiresAt *time.Time
	EditPermission  EditPermission
	MaxMembers      int
	CreatedBy       string
	CreatedAt       time.Time
}

// InviteValid reports whether the invite link works at now.
func (g *Group) InviteValid(now time.Time) bool {
	return g.InviteCode != nil && g.InviteExpiresAt != nil && now.Before(*g.InviteExpiresAt)
}

// Member is a person of the group: a signed-in user, or someone added by email who has no account yet (UserID nil;
// linked when they sign in with that email). A user may also ask to claim such a slot (ClaimUserID) and the owner
// approves.
type Member struct {
	ID          string
	TripID      string
	UserID      *string
	Email       string // lower-case; "" for members who joined with the link
	Name        string
	Phone       string
	AvatarURL   string // from the user's Google account, read live
	Role        Role
	Status      MemberStatus
	Code        string // M01, M02…: stable short code (payment memos in Epic 6)
	JoinedAt    time.Time
	LeftAt      *time.Time
	ClaimUserID *string
	ClaimName   string // the claiming user's name, read live
}

func (m *Member) IsGuest() bool { return m.UserID == nil }

type Activity struct {
	ID        int64
	TripID    string
	ActorName string
	Kind      string
	Params    map[string]string
	CreatedAt time.Time
}

type CostCategory string

var CostNoteCategories = []string{"food", "transport", "accommodation", "tickets", "shopping", "other"}

type SplitMode string

const (
	SplitEqual SplitMode = "equal"
	SplitExact SplitMode = "exact"
)

type CostShare struct {
	MemberID  string `json:"member_id"`
	AmountVnd int64  `json:"amount_vnd"`
}

// CostNote is money the group really spent somewhere (E5-S8). A note at a place of the trip keeps only the place id
// (its Google name is read live); Title is the traveller's own text.
type CostNote struct {
	ID        string
	TripID    string
	DayIndex  *int
	PlaceID   *string
	Title     string
	Category  string
	AmountVnd int64
	PaidBy    *string // member id; nil = not recorded
	SplitMode SplitMode
	SpentOn   time.Time // calendar date
	Note      string
	CreatedBy string // member id
	Shares    []CostShare
	CreatedAt time.Time
	UpdatedAt time.Time
}
