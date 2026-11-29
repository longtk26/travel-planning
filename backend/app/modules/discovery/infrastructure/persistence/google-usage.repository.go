package persistence

import (
	"context"
	"fmt"
	"time"

	"github.com/longtk26/travel-planning/backend/app/modules/discovery/domain"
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
		Sku        string
		MonthCalls int
		DayCalls   int
	}
	err := r.db.WithContext(ctx).Raw(`
		SELECT sku,
		       SUM(calls) AS month_calls,
		       COALESCE(SUM(calls) FILTER (WHERE usage_date = ?::date), 0) AS day_calls
		FROM google_api_usage
		WHERE usage_date BETWEEN date_trunc('month', ?::date)::date AND ?::date
		GROUP BY sku
		ORDER BY sku`, date, date, date).Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	out := make([]domain.GoogleSKUUsage, 0, len(rows))
	for _, row := range rows {
		out = append(out, domain.GoogleSKUUsage{SKU: row.Sku, MonthCalls: row.MonthCalls, DayCalls: row.DayCalls})
	}
	return out, nil
}
