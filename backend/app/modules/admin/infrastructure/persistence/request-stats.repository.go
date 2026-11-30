package persistence

import (
	"context"
	"time"

	"github.com/longtk26/travel-planning/backend/app/modules/admin/domain"
	"github.com/longtk26/travel-planning/backend/app/modules/admin/domain/entity"
	"gorm.io/gorm"
)

type RequestStatsRepository struct{ db *gorm.DB }

func NewRequestStatsRepository(db *gorm.DB) domain.IRequestStatsRepository {
	return &RequestStatsRepository{db: db}
}

func (r *RequestStatsRepository) Add(ctx context.Context, rows []entity.RequestStat) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for _, s := range rows {
			err := tx.Exec(`
				INSERT INTO api_request_stats (hour, method, route, status, requests, total_ms, max_ms) VALUES (?, ?, left(?, 120), ?, ?, ?, ?)
				ON CONFLICT (hour, method, route, status) DO UPDATE SET
					requests = api_request_stats.requests + excluded.requests,
					total_ms = api_request_stats.total_ms + excluded.total_ms,
					max_ms = GREATEST(api_request_stats.max_ms, excluded.max_ms)`,
				s.Hour, s.Method, s.Route, s.Status, s.Requests, s.TotalMs, s.MaxMs).Error
			if err != nil {
				return err
			}
		}
		return nil
	})
}

func (r *RequestStatsRepository) Purge(ctx context.Context, statsBefore, activityBefore time.Time) error {
	if err := r.db.WithContext(ctx).Exec("DELETE FROM api_request_stats WHERE hour < ?", statsBefore).Error; err != nil {
		return err
	}
	return r.db.WithContext(ctx).Exec("DELETE FROM user_active_days WHERE day < ?::date", activityBefore.Format(dateLayout)).Error
}
