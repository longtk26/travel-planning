package persistence

import (
	"context"
	"fmt"
	"time"

	"github.com/longtk26/travel-planning/backend/app/modules/discovery/domain"
	"github.com/longtk26/travel-planning/backend/app/modules/discovery/domain/entity"
	"gorm.io/gorm"
)

var _ domain.IGoogleUsageRepository = (*GoogleUsageRepository)(nil)

const (
	dateLayout = "2006-01-02"
	// App-wide advisory lock that serialises reservations, so concurrent requests cannot overshoot a cap.
	googleUsageLockKey int64 = 7_420_260_001
)

type GoogleUsageRepository struct {
	db *gorm.DB
}

func NewGoogleUsageRepository(db *gorm.DB) domain.IGoogleUsageRepository {
	return &GoogleUsageRepository{db: db}
}

// TryReserve deliberately uses its own transaction (not the context one): a call made to Google is
// billed even if the caller's write rolls back. The daily budget counts the SKUs of the same family (the part before
// the first "."): Places calls share one budget, Geocoding has its own.
func (r *GoogleUsageRepository) TryReserve(ctx context.Context, billingDay time.Time, sku string, limits domain.GoogleUsageLimits) error {
	date := billingDay.Format(dateLayout)
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec("SELECT pg_advisory_xact_lock(?)", googleUsageLockKey).Error; err != nil {
			return err
		}

		var monthCalls, dayCalls int
		err := tx.Raw(`
			SELECT COALESCE(SUM(calls) FILTER (WHERE sku = ?), 0),
			       COALESCE(SUM(calls) FILTER (WHERE usage_date = ?::date AND split_part(sku, '.', 1) = split_part(?, '.', 1)), 0)
			FROM google_api_usage
			WHERE usage_date BETWEEN date_trunc('month', ?::date)::date AND ?::date`,
			sku, date, sku, date, date).Row().Scan(&monthCalls, &dayCalls)
		if err != nil {
			return err
		}
		if limits.MonthlyCap > 0 && monthCalls >= limits.MonthlyCap {
			return fmt.Errorf("%w: %s used %d of %d this month", domain.ErrMonthlyFreeCapReached, sku, monthCalls, limits.MonthlyCap)
		}
		if limits.DailyCallBudget > 0 && dayCalls >= limits.DailyCallBudget {
			return fmt.Errorf("%w: %d of %d calls today", domain.ErrDailyBudgetReached, dayCalls, limits.DailyCallBudget)
		}

		return tx.Exec(`
			INSERT INTO google_api_usage (usage_date, sku, calls, updated_at) VALUES (?::date, ?, 1, now())
			ON CONFLICT (usage_date, sku) DO UPDATE
			SET calls = google_api_usage.calls + 1, updated_at = now()`,
			date, sku).Error
	})
}

func (r *GoogleUsageRepository) MonthUsage(ctx context.Context, billingDay time.Time) ([]domain.GoogleSKUUsage, error) {
	date := billingDay.Format(dateLayout)
	var rows []struct {
		Sku          string
		MonthCalls   int
		DayCalls     int
		MonthRefused int
		DayRefused   int
	}
	err := r.db.WithContext(ctx).Raw(`
		SELECT sku,
		       SUM(calls) AS month_calls,
		       COALESCE(SUM(calls) FILTER (WHERE usage_date = ?::date), 0) AS day_calls,
		       SUM(refused) AS month_refused,
		       COALESCE(SUM(refused) FILTER (WHERE usage_date = ?::date), 0) AS day_refused
		FROM google_api_usage
		WHERE usage_date BETWEEN date_trunc('month', ?::date)::date AND ?::date
		GROUP BY sku
		ORDER BY sku`, date, date, date, date).Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	out := make([]domain.GoogleSKUUsage, 0, len(rows))
	for _, row := range rows {
		out = append(out, domain.GoogleSKUUsage{
			SKU: row.Sku, MonthCalls: row.MonthCalls, DayCalls: row.DayCalls, MonthRefused: row.MonthRefused, DayRefused: row.DayRefused,
		})
	}
	return out, nil
}

func (r *GoogleUsageRepository) CountRefusal(ctx context.Context, billingDay time.Time, sku string) error {
	return r.db.WithContext(ctx).Exec(`
		INSERT INTO google_api_usage (usage_date, sku, calls, refused, updated_at) VALUES (?::date, ?, 0, 1, now())
		ON CONFLICT (usage_date, sku) DO UPDATE SET refused = google_api_usage.refused + 1, updated_at = now()`,
		billingDay.Format(dateLayout), sku).Error
}

func (r *GoogleUsageRepository) LogCall(ctx context.Context, c *entity.GoogleCall) error {
	return r.db.WithContext(ctx).Exec(`
		INSERT INTO google_api_calls (called_at, sku, purpose, outcome, error_code, attempts, duration_ms, user_id)
		VALUES (?, ?, ?, ?, ?, ?, ?, NULLIF(?, '')::uuid)`,
		c.CalledAt, c.SKU, c.Purpose, string(c.Outcome), c.ErrorCode, c.Attempts, c.Duration.Milliseconds(), c.UserID).Error
}

func (r *GoogleUsageRepository) PurgeCalls(ctx context.Context, before time.Time) error {
	return r.db.WithContext(ctx).Exec("DELETE FROM google_api_calls WHERE called_at < ?", before).Error
}

func (r *GoogleUsageRepository) History(ctx context.Context, from, to time.Time) ([]domain.GoogleDayUsage, error) {
	var out []domain.GoogleDayUsage
	err := r.db.WithContext(ctx).Raw(`
		SELECT to_char(usage_date, 'YYYY-MM-DD') AS day, sku, calls, refused FROM google_api_usage
		WHERE usage_date BETWEEN ?::date AND ?::date ORDER BY usage_date, sku`,
		from.Format(dateLayout), to.Format(dateLayout)).Scan(&out).Error
	return out, err
}

func (r *GoogleUsageRepository) CallGroups(ctx context.Context, since time.Time) ([]domain.GoogleCallGroup, error) {
	var out []domain.GoogleCallGroup
	err := r.db.WithContext(ctx).Raw(`
		SELECT purpose, sku, SUM(attempts) AS calls, COUNT(*) FILTER (WHERE outcome IN ('error', 'limited')) AS failed,
		       ROUND(AVG(duration_ms)) AS avg_ms
		FROM google_api_calls WHERE called_at >= ? GROUP BY purpose, sku ORDER BY calls DESC, purpose, sku`, since).Scan(&out).Error
	return out, err
}

func (r *GoogleUsageRepository) Failures(ctx context.Context, since time.Time, limit int) ([]domain.GoogleFailure, error) {
	var out []domain.GoogleFailure
	err := r.db.WithContext(ctx).Raw(`
		SELECT sku, purpose, outcome, error_code, COUNT(*) AS count, MAX(called_at) AS last_at
		FROM google_api_calls WHERE called_at >= ? AND outcome IN ('error', 'limited')
		GROUP BY sku, purpose, outcome, error_code ORDER BY last_at DESC LIMIT ?`, since, limit).Scan(&out).Error
	return out, err
}
