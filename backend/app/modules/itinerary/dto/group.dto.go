package dto

import (
	"time"

	"github.com/longtk26/travel-planning/backend/app/modules/itinerary/domain/rules"
)

// Epic 5: group trips, members, invites, cost notes and bills.

type CreateGroupDto struct {
	Name string `json:"name" binding:"required,min=1,max=100"`
	Lang string `json:"lang" binding:"omitempty,oneof=vi en"`
}

type UpdateGroupDto struct {
	Name           *string `json:"name" binding:"omitempty,min=1,max=100"`
	EditPermission *string `json:"edit_permission" binding:"omitempty,oneof=owner members"`
	Lang           string  `json:"lang" binding:"omitempty,oneof=vi en"`
}

type InviteActionDto struct {
	Action string `json:"action" binding:"required,oneof=regenerate revoke"`
	Days   int    `json:"days" binding:"omitempty,min=1,max=60"` // regenerate: validity, default 14
	Lang   string `json:"lang" binding:"omitempty,oneof=vi en"`
}

// AddMemberDto adds someone by email: linked at once when the email has an account, else when they sign in with it.
type AddMemberDto struct {
	Email string `json:"email" binding:"required,email,max=320"`
	Lang  string `json:"lang" binding:"omitempty,oneof=vi en"`
}

type ChangeRoleDto struct {
	Role string `json:"role" binding:"required,oneof=treasurer member"`
	Lang string `json:"lang" binding:"omitempty,oneof=vi en"`
}

type RemoveMemberQueryDto struct {
	Confirm bool   `form:"confirm"`
	Lang    string `form:"lang" binding:"omitempty,oneof=vi en"`
}

type JoinDto struct {
	ClaimMemberID *string `json:"claim_member_id" binding:"omitempty,uuid"` // take over this guest slot (owner approves)
}

type MemberDto struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	AvatarURL string    `json:"avatar_url"`
	Role      string    `json:"role"`
	Status    string    `json:"status"`
	Code      string    `json:"code"`
	IsGuest   bool      `json:"is_guest"`        // no account yet: placeholder avatar
	Email     string    `json:"email,omitempty"` // owner only
	IsMe      bool      `json:"is_me"`
	Phone     string    `json:"phone,omitempty"`      // owner only
	ClaimName string    `json:"claim_name,omitempty"` // a user asking to take over this guest slot (owner only)
	JoinedAt  time.Time `json:"joined_at"`
}

type InviteDto struct {
	Code      string    `json:"code"`
	ExpiresAt time.Time `json:"expires_at"`
	Valid     bool      `json:"valid"`
}

type ActivityDto struct {
	Actor     string            `json:"actor"`
	Kind      string            `json:"kind"`
	Params    map[string]string `json:"params"`
	CreatedAt time.Time         `json:"created_at"`
}

type GroupTripDto struct {
	ID          string            `json:"id"`
	Destination DestinationRefDto `json:"destination"`
	StartDate   string            `json:"start_date"`
	Days        int               `json:"days"`
	Nights      int               `json:"nights"`
}

type GroupDto struct {
	Trip           GroupTripDto  `json:"trip"`
	Name           string        `json:"name"`
	EditPermission string        `json:"edit_permission"`
	MaxMembers     int           `json:"max_members"`
	Invite         *InviteDto    `json:"invite"` // owner only; null when revoked
	Members        []MemberDto   `json:"members"`
	MeID           string        `json:"me_id"`
	CanManage      bool          `json:"can_manage"`
	Activity       []ActivityDto `json:"activity"`
}

// InvitePreviewDto is what an invite link shows before joining (E5-S2).
type InvitePreviewDto struct {
	Valid         bool          `json:"valid"`
	Reason        string        `json:"reason,omitempty"` // expired | revoked | full
	GroupName     string        `json:"group_name"`
	OwnerName     string        `json:"owner_name"`
	MemberCount   int           `json:"member_count"`
	Trip          GroupTripDto  `json:"trip"`
	Guests        []GuestRefDto `json:"guests"` // unclaimed guest slots one can claim
	AlreadyMember bool          `json:"already_member"`
	PendingClaim  bool          `json:"pending_claim"`
}

type GuestRefDto struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type JoinResultDto struct {
	TripID string `json:"trip_id"`
	Status string `json:"status"` // joined | pending (claim awaiting approval)
}

type ShareDto struct {
	MemberID  string `json:"member_id" binding:"required,uuid"`
	AmountVnd int64  `json:"amount_vnd" binding:"min=0,max=10000000000"`
}

// CostNoteDto creates or replaces a cost note (E5-S8).
type CostNoteDto struct {
	DayIndex     *int       `json:"day_index" binding:"omitempty,min=0,max=9"`
	PlaceID      *string    `json:"place_id" binding:"omitempty,uuid"`
	Title        string     `json:"title" binding:"max=200"`
	Category     string     `json:"category" binding:"required,oneof=food transport accommodation tickets shopping other"`
	AmountVnd    int64      `json:"amount_vnd" binding:"required,min=1,max=10000000000"`
	PaidBy       *string    `json:"paid_by" binding:"omitempty,uuid"`
	SplitMode    string     `json:"split_mode" binding:"required,oneof=equal exact"`
	Participants []string   `json:"participants" binding:"max=100,dive,uuid"` // equal: empty = every member
	Shares       []ShareDto `json:"shares" binding:"max=100,dive"`            // exact
	SpentOn      string     `json:"spent_on" binding:"required,datetime=2006-01-02"`
	Note         string     `json:"note" binding:"max=500"`
	Lang         string     `json:"lang" binding:"omitempty,oneof=vi en"`
}

type NotePlaceDto struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Available bool   `json:"available"`
}

type CostNoteViewDto struct {
	ID        string        `json:"id"`
	DayIndex  *int          `json:"day_index"`
	Place     *NotePlaceDto `json:"place"`
	Title     string        `json:"title"`
	Category  string        `json:"category"`
	AmountVnd int64         `json:"amount_vnd"`
	PaidBy    *string       `json:"paid_by"`
	SplitMode string        `json:"split_mode"`
	SpentOn   string        `json:"spent_on"`
	Note      string        `json:"note"`
	CreatedBy string        `json:"created_by"`
	ShareList []ShareView   `json:"shares"`
	CanEdit   bool          `json:"can_edit"`
	UpdatedAt time.Time     `json:"updated_at"`
}

type ShareView struct {
	MemberID  string `json:"member_id"`
	AmountVnd int64  `json:"amount_vnd"`
}

// TripPlaceDto is a place of the itinerary to note a cost at.
type TripPlaceDto struct {
	DayIndex int    `json:"day_index"`
	PlaceID  string `json:"place_id"`
	Name     string `json:"name"`
}

// CostsDto is the group's cost notes and the member bills (E5-S8/S9).
type CostsDto struct {
	Trip      GroupTripDto      `json:"trip"`
	Members   []MemberDto       `json:"members"`
	MeID      string            `json:"me_id"`
	Notes     []CostNoteViewDto `json:"notes"`
	Bill      rules.Bill        `json:"bill"`
	Places    []TripPlaceDto    `json:"places"`
	Estimate  *rules.PriceRange `json:"estimate_per_person"` // E2-S8 estimate, to compare; null abroad
	CanManage bool              `json:"can_manage"`          // owner or treasurer: edit any note

	// Settle up (Epic 7). Payouts are shown to the group's members only.
	Settle   []SettleTransferDto `json:"settle"` // the bill's transfers, ready to pay
	Payments []PaymentViewDto    `json:"payments"`
	Payouts  []PayoutViewDto     `json:"payouts"`
	Settled  bool                `json:"settled"`
}

// PayoutDto sets where a member is paid back: the text of their bank QR, or a bank and account typed by hand.
type PayoutDto struct {
	QR            string `json:"qr" binding:"omitempty,max=512"`
	BankBIN       string `json:"bank_bin" binding:"omitempty,len=6,numeric"`
	AccountNumber string `json:"account_number" binding:"omitempty,max=19"`
	AccountName   string `json:"account_name" binding:"omitempty,max=100"`
	Lang          string `json:"lang" binding:"omitempty,oneof=vi en"`
}

// PaymentDto records money one member gave another.
type PaymentDto struct {
	From      string `json:"from_member_id" binding:"required,uuid"`
	To        string `json:"to_member_id" binding:"required,uuid"`
	AmountVnd int64  `json:"amount_vnd" binding:"required,min=1,max=10000000000"`
	Note      string `json:"note" binding:"max=200"`
	Lang      string `json:"lang" binding:"omitempty,oneof=vi en"`
}

type PayoutViewDto struct {
	MemberID      string    `json:"member_id"`
	Kind          string    `json:"kind"` // bank | image
	BankBIN       string    `json:"bank_bin,omitempty"`
	BankName      string    `json:"bank_name,omitempty"`
	AccountNumber string    `json:"account_number,omitempty"`
	AccountName   string    `json:"account_name,omitempty"`
	ImageURL      string    `json:"image_url,omitempty"`
	ExpiresAt     time.Time `json:"expires_at"`
	CanEdit       bool      `json:"can_edit"`
}

type PaymentViewDto struct {
	ID          string     `json:"id"`
	From        string     `json:"from_member_id"`
	To          string     `json:"to_member_id"`
	AmountVnd   int64      `json:"amount_vnd"`
	Status      string     `json:"status"` // sent | confirmed
	Note        string     `json:"note"`
	CreatedAt   time.Time  `json:"created_at"`
	ConfirmedAt *time.Time `json:"confirmed_at"`
	CanConfirm  bool       `json:"can_confirm"`
	CanDelete   bool       `json:"can_delete"`
}

// SettleTransferDto is a transfer left to make, with the receiver's QR drawn for exactly this amount and memo.
type SettleTransferDto struct {
	From      string `json:"from_member_id"`
	To        string `json:"to_member_id"`
	AmountVnd int64  `json:"amount_vnd"`
	Memo      string `json:"memo"`
	QR        string `json:"qr,omitempty"`        // VietQR payload when the receiver shared a bank account
	ImageURL  string `json:"image_url,omitempty"` // the receiver's own QR image otherwise
	CanRecord bool   `json:"can_record"`          // the caller may mark it as sent
}
