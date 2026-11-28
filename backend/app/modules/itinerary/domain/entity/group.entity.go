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

// Settle up (Epic 7). The app never holds or moves money: members pay each other by bank transfer and record it.

type PayoutKind string

const (
	PayoutBank  PayoutKind = "bank"  // bank and account read from the member's VietQR or typed by hand
	PayoutImage PayoutKind = "image" // a QR image we could not read (e.g. an e-wallet): shown as uploaded
)

// Payout is where a member wants to be paid back, for this trip only (E7-S6). It expires 30 days after the trip
// ends and is deleted as soon as the group is settled.
type Payout struct {
	TripID        string
	MemberID      string
	Kind          PayoutKind
	BankBIN       string
	AccountNumber string
	AccountName   string
	Image         []byte // only for PayoutImage; not loaded when listing
	ImageType     string
	ExpiresAt     time.Time
	UpdatedAt     time.Time
}

type PaymentStatus string

const (
	PaymentSent      PaymentStatus = "sent"      // the payer says they transferred it
	PaymentConfirmed PaymentStatus = "confirmed" // the receiver got it
)

// Payment is money one member gave another (a settle-up transfer, or cash handed to the treasurer). Sent payments
// already count in balances so the same transfer is not suggested twice; the receiver can reject a wrong one.
type Payment struct {
	ID          string
	TripID      string
	From        string // member id
	To          string // member id
	AmountVnd   int64
	Status      PaymentStatus
	Note        string
	CreatedBy   string // member id
	CreatedAt   time.Time
	ConfirmedAt *time.Time
}
