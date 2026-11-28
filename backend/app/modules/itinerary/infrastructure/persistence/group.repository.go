package persistence

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/longtk26/travel-planning/backend/app/models"
	"github.com/longtk26/travel-planning/backend/app/modules/database"
	"github.com/longtk26/travel-planning/backend/app/modules/itinerary/domain"
	"github.com/longtk26/travel-planning/backend/app/modules/itinerary/domain/entity"
	"github.com/longtk26/travel-planning/backend/pkg/jsonb"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var _ domain.IGroupRepository = (*GroupRepository)(nil)

type GroupRepository struct{ db *gorm.DB }

func NewGroupRepository(db *gorm.DB) domain.IGroupRepository { return &GroupRepository{db: db} }

func (r *GroupRepository) conn(ctx context.Context) *gorm.DB {
	return database.GetDBFromContext(ctx, r.db).WithContext(ctx)
}

func groupEntity(m *models.TripGroup) *entity.Group {
	g := &entity.Group{TripID: m.TripID, Name: m.Name, InviteCode: m.InviteCode, InviteExpiresAt: m.InviteExpiresAt,
		EditPermission: entity.EditPermission(m.EditPermission), MaxMembers: m.MaxMembers, CreatedAt: m.CreatedAt}
	if m.CreatedBy != nil {
		g.CreatedBy = *m.CreatedBy
	}
	return g
}

func groupModel(g *entity.Group) *models.TripGroup {
	m := &models.TripGroup{TripID: g.TripID, Name: g.Name, InviteCode: g.InviteCode, InviteExpiresAt: g.InviteExpiresAt,
		EditPermission: string(g.EditPermission), MaxMembers: g.MaxMembers}
	if g.CreatedBy != "" {
		m.CreatedBy = &g.CreatedBy
	}
	return m
}

func memberEntity(m *models.TripMember) entity.Member {
	email := ""
	if m.Email != nil {
		email = *m.Email
	}
	return entity.Member{ID: m.ID, TripID: m.TripID, UserID: m.UserID, Email: email, Name: m.DisplayName, Phone: m.Phone,
		AvatarURL: m.AvatarURL, Role: entity.Role(m.Role), Status: entity.MemberStatus(m.Status), Code: m.MemberCode,
		JoinedAt: m.JoinedAt, LeftAt: m.LeftAt, ClaimUserID: m.ClaimUserID, ClaimName: m.ClaimName}
}

func memberModel(m *entity.Member) *models.TripMember {
	var email *string
	if m.Email != "" {
		e := strings.ToLower(m.Email)
		email = &e
	}
	return &models.TripMember{ID: m.ID, TripID: m.TripID, UserID: m.UserID, Email: email, DisplayName: m.Name, Phone: m.Phone,
		Role: string(m.Role), Status: string(m.Status), MemberCode: m.Code, JoinedAt: m.JoinedAt, LeftAt: m.LeftAt,
		ClaimUserID: m.ClaimUserID}
}

func (r *GroupRepository) CreateGroup(ctx context.Context, g *entity.Group, owner *entity.Member) error {
	if err := r.conn(ctx).Create(groupModel(g)).Error; err != nil {
		return err
	}
	return r.AddMember(ctx, owner)
}

func (r *GroupRepository) findGroup(ctx context.Context, where string, arg any) (*entity.Group, error) {
	var row models.TripGroup
	err := r.conn(ctx).Where(where, arg).First(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return groupEntity(&row), nil
}

func (r *GroupRepository) FindGroup(ctx context.Context, tripID string) (*entity.Group, error) {
	return r.findGroup(ctx, "trip_id = ?", tripID)
}

func (r *GroupRepository) FindGroupByInvite(ctx context.Context, code string) (*entity.Group, error) {
	return r.findGroup(ctx, "invite_code = ?", code)
}

func (r *GroupRepository) UpdateGroup(ctx context.Context, g *entity.Group) error {
	m := groupModel(g)
	return r.conn(ctx).Model(&models.TripGroup{}).Where("trip_id = ?", g.TripID).Updates(map[string]any{
		"name": m.Name, "invite_code": m.InviteCode, "invite_expires_at": m.InviteExpiresAt,
		"edit_permission": m.EditPermission, "max_members": m.MaxMembers, "updated_at": gorm.Expr("now()"),
	}).Error
}

func (r *GroupRepository) ListMembers(ctx context.Context, tripID string) ([]entity.Member, error) {
	var rows []models.TripMember
	err := r.conn(ctx).Table("trip_members").
		Select("trip_members.*, COALESCE(u.avatar_url, '') AS avatar_url, COALESCE(cu.name, '') AS claim_name").
		Joins("LEFT JOIN users u ON u.id = trip_members.user_id").
		Joins("LEFT JOIN users cu ON cu.id = trip_members.claim_user_id").
		Where("trip_members.trip_id = ?", tripID).
		Order("length(trip_members.member_code), trip_members.member_code").
		Find(&rows).Error
	if err != nil {
		return nil, err
	}
	out := make([]entity.Member, 0, len(rows))
	for i := range rows {
		out = append(out, memberEntity(&rows[i]))
	}
	return out, nil
}

func (r *GroupRepository) AddMember(ctx context.Context, m *entity.Member) error {
	row := memberModel(m)
	row.ID = ""
	if err := r.conn(ctx).Create(row).Error; err != nil {
		return err
	}
	m.ID = row.ID
	return nil
}

func (r *GroupRepository) UpdateMember(ctx context.Context, m *entity.Member) error {
	row := memberModel(m)
	return r.conn(ctx).Model(&models.TripMember{}).Where("id = ?", m.ID).Updates(map[string]any{
		"user_id": row.UserID, "email": row.Email, "display_name": row.DisplayName, "phone": row.Phone, "role": row.Role,
		"status": row.Status, "left_at": row.LeftAt, "claim_user_id": row.ClaimUserID,
		"claimed_at": gorm.Expr("CASE WHEN ?::uuid IS NULL THEN NULL ELSE COALESCE(claimed_at, now()) END", row.ClaimUserID),
	}).Error
}

func (r *GroupRepository) TripIDsOfUser(ctx context.Context, userID string) ([]string, error) {
	var ids []string
	err := r.conn(ctx).Model(&models.TripMember{}).Where("user_id = ? AND status = 'joined'", userID).Pluck("trip_id", &ids).Error
	return ids, err
}

func (r *GroupRepository) MemberCounts(ctx context.Context, tripIDs []string) (map[string]int, error) {
	out := map[string]int{}
	if len(tripIDs) == 0 {
		return out, nil
	}
	var rows []struct {
		TripID string
		N      int
	}
	err := r.conn(ctx).Model(&models.TripMember{}).Select("trip_id, count(*) AS n").
		Where("trip_id IN ? AND status = 'joined'", tripIDs).Group("trip_id").Scan(&rows).Error
	for _, row := range rows {
		out[row.TripID] = row.N
	}
	return out, err
}

func (r *GroupRepository) AddActivity(ctx context.Context, a *entity.Activity) error {
	params := a.Params
	if params == nil {
		params = map[string]string{}
	}
	return r.conn(ctx).Create(&models.TripActivity{TripID: a.TripID, ActorName: a.ActorName, Kind: a.Kind, Params: jsonb.Of(params)}).Error
}

func (r *GroupRepository) ListActivity(ctx context.Context, tripID string, limit int) ([]entity.Activity, error) {
	var rows []models.TripActivity
	if err := r.conn(ctx).Where("trip_id = ?", tripID).Order("created_at DESC, id DESC").Limit(limit).Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]entity.Activity, 0, len(rows))
	for _, row := range rows {
		out = append(out, entity.Activity{ID: row.ID, TripID: row.TripID, ActorName: row.ActorName, Kind: row.Kind,
			Params: row.Params.Data, CreatedAt: row.CreatedAt})
	}
	return out, nil
}

func noteEntity(m *models.CostNote) entity.CostNote {
	n := entity.CostNote{ID: m.ID, TripID: m.TripID, DayIndex: m.DayIndex, PlaceID: m.PlaceID, Title: m.Title,
		Category: m.Category, AmountVnd: m.AmountVnd, PaidBy: m.PaidByMemberID, SplitMode: entity.SplitMode(m.SplitMode),
		SpentOn: m.SpentOn, Note: m.Note, CreatedAt: m.CreatedAt, UpdatedAt: m.UpdatedAt, Shares: []entity.CostShare{}}
	if m.CreatedByMemberID != nil {
		n.CreatedBy = *m.CreatedByMemberID
	}
	for _, s := range m.Shares {
		n.Shares = append(n.Shares, entity.CostShare{MemberID: s.MemberID, AmountVnd: s.AmountVnd})
	}
	return n
}

func (r *GroupRepository) ListNotes(ctx context.Context, tripID string) ([]entity.CostNote, error) {
	var rows []models.CostNote
	if err := r.conn(ctx).Preload("Shares").Where("trip_id = ?", tripID).Order("spent_on, created_at").Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]entity.CostNote, 0, len(rows))
	for i := range rows {
		out = append(out, noteEntity(&rows[i]))
	}
	return out, nil
}

func (r *GroupRepository) FindNote(ctx context.Context, tripID, noteID string) (*entity.CostNote, error) {
	var row models.CostNote
	err := r.conn(ctx).Preload("Shares").Where("trip_id = ? AND id = ?", tripID, noteID).First(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	n := noteEntity(&row)
	return &n, nil
}

func (r *GroupRepository) SaveNote(ctx context.Context, n *entity.CostNote) error {
	db := r.conn(ctx)
	row := models.CostNote{ID: n.ID, TripID: n.TripID, DayIndex: n.DayIndex, PlaceID: n.PlaceID, Title: n.Title,
		Category: n.Category, AmountVnd: n.AmountVnd, PaidByMemberID: n.PaidBy, SplitMode: string(n.SplitMode),
		SpentOn: n.SpentOn, Note: n.Note}
	if n.CreatedBy != "" {
		row.CreatedByMemberID = &n.CreatedBy
	}
	if n.ID == "" {
		if err := db.Omit("Shares").Create(&row).Error; err != nil {
			return err
		}
		n.ID = row.ID
	} else {
		err := db.Model(&models.CostNote{}).Where("id = ?", n.ID).Updates(map[string]any{
			"day_index": row.DayIndex, "place_id": row.PlaceID, "title": row.Title, "category": row.Category,
			"amount_vnd": row.AmountVnd, "paid_by_member_id": row.PaidByMemberID, "split_mode": row.SplitMode,
			"spent_on": row.SpentOn, "note": row.Note, "updated_at": gorm.Expr("now()"),
		}).Error
		if err != nil {
			return err
		}
		if err := db.Where("note_id = ?", n.ID).Delete(&models.CostNoteShare{}).Error; err != nil {
			return err
		}
	}
	shares := make([]models.CostNoteShare, 0, len(n.Shares))
	for _, s := range n.Shares {
		shares = append(shares, models.CostNoteShare{NoteID: n.ID, MemberID: s.MemberID, AmountVnd: s.AmountVnd})
	}
	if len(shares) == 0 {
		return nil
	}
	return db.Create(&shares).Error
}

func (r *GroupRepository) DeleteNote(ctx context.Context, tripID, noteID string) error {
	return r.conn(ctx).Where("trip_id = ? AND id = ?", tripID, noteID).Delete(&models.CostNote{}).Error
}

func (r *GroupRepository) CountMemberNotes(ctx context.Context, memberID string) (int64, error) {
	var n int64
	err := r.conn(ctx).Model(&models.CostNote{}).
		Where("paid_by_member_id = ? OR created_by_member_id = ? OR id IN (SELECT note_id FROM cost_note_shares WHERE member_id = ? AND amount_vnd > 0)",
			memberID, memberID, memberID).Count(&n).Error
	if err != nil {
		return 0, err
	}
	var payments int64
	err = r.conn(ctx).Model(&models.TripPayment{}).
		Where("from_member_id = ? OR to_member_id = ?", memberID, memberID).Count(&payments).Error
	return n + payments, err
}

func (r *GroupRepository) LinkEmail(ctx context.Context, userID, email, name string) (int64, error) {
	res := r.conn(ctx).Exec(`
		UPDATE trip_members m SET user_id = ?, display_name = CASE WHEN ? = '' THEN m.display_name ELSE ? END
		WHERE m.user_id IS NULL AND m.status = 'joined' AND lower(m.email) = lower(?)
		  AND NOT EXISTS (SELECT 1 FROM trip_members o WHERE o.trip_id = m.trip_id AND o.user_id = ? AND o.status = 'joined')`,
		userID, name, name, email, userID)
	return res.RowsAffected, res.Error
}

func payoutEntity(m *models.TripPayout) entity.Payout {
	p := entity.Payout{TripID: m.TripID, MemberID: m.MemberID, Kind: entity.PayoutKind(m.Kind), AccountName: m.AccountName,
		Image: m.Image, ExpiresAt: m.ExpiresAt, UpdatedAt: m.UpdatedAt}
	if m.BankBin != nil {
		p.BankBIN = *m.BankBin
	}
	if m.AccountNumber != nil {
		p.AccountNumber = *m.AccountNumber
	}
	if m.ImageType != nil {
		p.ImageType = *m.ImageType
	}
	return p
}

func (r *GroupRepository) ListPayouts(ctx context.Context, tripID string, now time.Time) ([]entity.Payout, error) {
	var rows []models.TripPayout
	err := r.conn(ctx).Omit("image").Where("trip_id = ? AND expires_at > ?", tripID, now).Find(&rows).Error
	if err != nil {
		return nil, err
	}
	out := make([]entity.Payout, 0, len(rows))
	for i := range rows {
		out = append(out, payoutEntity(&rows[i]))
	}
	return out, nil
}

func (r *GroupRepository) FindPayout(ctx context.Context, tripID, memberID string, now time.Time) (*entity.Payout, error) {
	var row models.TripPayout
	err := r.conn(ctx).Where("trip_id = ? AND member_id = ? AND expires_at > ?", tripID, memberID, now).First(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	p := payoutEntity(&row)
	return &p, nil
}

func (r *GroupRepository) SavePayout(ctx context.Context, p *entity.Payout) error {
	row := models.TripPayout{MemberID: p.MemberID, TripID: p.TripID, Kind: string(p.Kind), AccountName: p.AccountName,
		ExpiresAt: p.ExpiresAt, UpdatedAt: time.Now()}
	if p.Kind == entity.PayoutBank {
		row.BankBin, row.AccountNumber = &p.BankBIN, &p.AccountNumber
	} else {
		row.Image, row.ImageType = p.Image, &p.ImageType
	}
	return r.conn(ctx).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "member_id"}},
		DoUpdates: clause.AssignmentColumns([]string{"kind", "bank_bin", "account_number", "account_name", "image", "image_type", "expires_at", "updated_at"}),
	}).Create(&row).Error
}

func (r *GroupRepository) DeletePayout(ctx context.Context, tripID, memberID string) error {
	return r.conn(ctx).Where("trip_id = ? AND member_id = ?", tripID, memberID).Delete(&models.TripPayout{}).Error
}

func (r *GroupRepository) DeleteTripPayouts(ctx context.Context, tripID string) error {
	return r.conn(ctx).Where("trip_id = ?", tripID).Delete(&models.TripPayout{}).Error
}

func (r *GroupRepository) PurgeExpiredPayouts(ctx context.Context, now time.Time) (int64, error) {
	res := r.conn(ctx).Where("expires_at <= ?", now).Delete(&models.TripPayout{})
	return res.RowsAffected, res.Error
}

func paymentEntity(m *models.TripPayment) entity.Payment {
	p := entity.Payment{ID: m.ID, TripID: m.TripID, From: m.FromMemberID, To: m.ToMemberID, AmountVnd: m.AmountVnd,
		Status: entity.PaymentStatus(m.Status), Note: m.Note, CreatedAt: m.CreatedAt, ConfirmedAt: m.ConfirmedAt}
	if m.CreatedByMemberID != nil {
		p.CreatedBy = *m.CreatedByMemberID
	}
	return p
}

func (r *GroupRepository) ListPayments(ctx context.Context, tripID string) ([]entity.Payment, error) {
	var rows []models.TripPayment
	if err := r.conn(ctx).Where("trip_id = ?", tripID).Order("created_at").Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]entity.Payment, 0, len(rows))
	for i := range rows {
		out = append(out, paymentEntity(&rows[i]))
	}
	return out, nil
}

func (r *GroupRepository) FindPayment(ctx context.Context, tripID, paymentID string) (*entity.Payment, error) {
	var row models.TripPayment
	err := r.conn(ctx).Where("trip_id = ? AND id = ?", tripID, paymentID).First(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	p := paymentEntity(&row)
	return &p, nil
}

func (r *GroupRepository) AddPayment(ctx context.Context, p *entity.Payment) error {
	row := models.TripPayment{TripID: p.TripID, FromMemberID: p.From, ToMemberID: p.To, AmountVnd: p.AmountVnd,
		Status: string(p.Status), Note: p.Note, ConfirmedAt: p.ConfirmedAt}
	if p.CreatedBy != "" {
		row.CreatedByMemberID = &p.CreatedBy
	}
	if err := r.conn(ctx).Create(&row).Error; err != nil {
		return err
	}
	p.ID, p.CreatedAt = row.ID, row.CreatedAt
	return nil
}

func (r *GroupRepository) ConfirmPayment(ctx context.Context, tripID, paymentID string, at time.Time) error {
	return r.conn(ctx).Model(&models.TripPayment{}).Where("trip_id = ? AND id = ?", tripID, paymentID).
		Updates(map[string]any{"status": string(entity.PaymentConfirmed), "confirmed_at": at}).Error
}

func (r *GroupRepository) DeletePayment(ctx context.Context, tripID, paymentID string) error {
	return r.conn(ctx).Where("trip_id = ? AND id = ?", tripID, paymentID).Delete(&models.TripPayment{}).Error
}
