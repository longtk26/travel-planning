package persistence

import (
	"context"
	"strings"
	"time"

	"github.com/longtk26/travel-planning/backend/app/modules/admin/domain"
	"github.com/longtk26/travel-planning/backend/app/modules/admin/domain/entity"
	"github.com/longtk26/travel-planning/backend/pkg/vntime"
	"gorm.io/gorm"
)

const (
	dateLayout = "2006-01-02"
	// vnDay turns a timestamp column into its calendar day in Vietnam.
	vnZone = "Asia/Ho_Chi_Minh"
)

// ReportRepository reads every module's tables for the admin pages; it never writes.
type ReportRepository struct{ db *gorm.DB }

func NewReportRepository(db *gorm.DB) domain.IReportRepository { return &ReportRepository{db: db} }

func (r *ReportRepository) scan(ctx context.Context, dst any, sql string, args ...any) error {
	return r.db.WithContext(ctx).Raw(sql, args...).Scan(dst).Error
}

func (r *ReportRepository) UserStats(ctx context.Context, now time.Time) (entity.UserStats, error) {
	var out entity.UserStats
	week, month := now.AddDate(0, 0, -7), now.AddDate(0, 0, -30)
	err := r.scan(ctx, &out, `
		SELECT COUNT(*) AS total,
		       COUNT(*) FILTER (WHERE created_at >= ?) AS "new7d",
		       COUNT(*) FILTER (WHERE created_at >= ?) AS "new30d",
		       COUNT(*) FILTER (WHERE last_seen_at >= ?) AS active_today,
		       COUNT(*) FILTER (WHERE last_seen_at >= ?) AS "active7d",
		       COUNT(*) FILTER (WHERE last_seen_at >= ?) AS "active30d"
		FROM users`, week, month, vntime.Today(now), week, month)
	return out, err
}

var userOrder = map[string]string{
	"last_seen": "last_seen_at DESC NULLS LAST, id",
	"created":   "created_at DESC, id",
	"trips":     "trips DESC, last_seen_at DESC NULLS LAST, id",
	"google":    "google_calls DESC, last_seen_at DESC NULLS LAST, id",
}

func (r *ReportRepository) Users(ctx context.Context, q entity.UserQuery, now time.Time) ([]entity.UserRow, int, error) {
	// The search is the admin's text, not a pattern.
	pattern := "%" + strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(q.Q) + "%"
	var total int
	if err := r.scan(ctx, &total, "SELECT COUNT(*) FROM users WHERE name ILIKE ? OR email ILIKE ?", pattern, pattern); err != nil {
		return nil, 0, err
	}
	order, ok := userOrder[q.Sort]
	if !ok {
		order = userOrder["last_seen"]
	}
	var out []entity.UserRow
	err := r.scan(ctx, &out, `
		SELECT u.id, u.name, u.email, u.avatar_url, u.created_at, u.last_seen_at,
		       (SELECT COUNT(*) FROM user_sessions s WHERE s.user_id = u.id AND s.revoked_at IS NULL AND s.expires_at > ?) AS sessions,
		       (SELECT COUNT(*) FROM trips t WHERE t.owner_id = u.id) AS trips,
		       (SELECT COUNT(*) FROM trip_members m WHERE m.user_id = u.id AND m.status = 'joined') AS groups,
		       (SELECT COUNT(*) FROM destination_requests d WHERE d.requested_by = u.id) AS requested,
		       (SELECT COALESCE(SUM(c.attempts), 0) FROM google_api_calls c WHERE c.user_id = u.id AND c.called_at >= ?) AS google_calls
		FROM users u WHERE u.name ILIKE ? OR u.email ILIKE ?
		ORDER BY `+order+` LIMIT ? OFFSET ?`, now, q.CallsSince, pattern, pattern, q.Limit, q.Offset)
	return out, total, err
}

// byDay counts per Vietnamese day, with a row for every day in between.
func (r *ReportRepository) byDay(ctx context.Context, table, dayExpr string, from, to time.Time, args ...any) ([]entity.DayCount, error) {
	out := []entity.DayCount{}
	args = append(args, from.Format(dateLayout), to.Format(dateLayout))
	err := r.scan(ctx, &out, `
		WITH counts AS (SELECT `+dayExpr+` AS day, COUNT(*) AS n FROM `+table+` GROUP BY 1)
		SELECT to_char(d, 'YYYY-MM-DD') AS day, COALESCE(c.n, 0) AS count
		FROM generate_series(?::date, ?::date, INTERVAL '1 day') d LEFT JOIN counts c ON c.day = d::date ORDER BY d`, args...)
	return out, err
}

const createdDay = "(created_at AT TIME ZONE '" + vnZone + "')::date"

func (r *ReportRepository) NewUsersByDay(ctx context.Context, from, to time.Time) ([]entity.DayCount, error) {
	return r.byDay(ctx, "users WHERE created_at >= ?", createdDay, from, to, from)
}

func (r *ReportRepository) ActiveUsersByDay(ctx context.Context, from, to time.Time) ([]entity.DayCount, error) {
	return r.byDay(ctx, "user_active_days WHERE day >= ?::date", "day", from, to, from.Format(dateLayout))
}

func (r *ReportRepository) TripsByDay(ctx context.Context, from, to time.Time) ([]entity.DayCount, error) {
	return r.byDay(ctx, "trips WHERE created_at >= ?", createdDay, from, to, from)
}

func (r *ReportRepository) GoogleUsers(ctx context.Context, since time.Time, limit int) ([]entity.GoogleUser, error) {
	var out []entity.GoogleUser
	err := r.scan(ctx, &out, `
		SELECT u.id, u.name, u.email, SUM(c.attempts) AS calls FROM google_api_calls c JOIN users u ON u.id = c.user_id
		WHERE c.called_at >= ? GROUP BY u.id ORDER BY calls DESC, u.id LIMIT ?`, since, limit)
	return out, err
}

func (r *ReportRepository) TripStats(ctx context.Context, since time.Time) (entity.TripStats, error) {
	var out entity.TripStats
	err := r.scan(ctx, &out, `
		SELECT (SELECT COUNT(*) FROM trips WHERE created_at >= @since) AS created,
		       (SELECT COUNT(*) FROM trips WHERE created_at >= @since AND owner_id IS NULL) AS anonymous,
		       (SELECT COUNT(*) FROM trip_groups WHERE created_at >= @since) AS groups,
		       (SELECT COUNT(*) FROM cost_notes WHERE created_at >= @since) AS cost_notes,
		       (SELECT COUNT(*) FROM trip_payments WHERE created_at >= @since) AS payments`, map[string]any{"since": since})
	return out, err
}

func (r *ReportRepository) Generations(ctx context.Context, since time.Time) ([]entity.GenerationGroup, error) {
	var out []entity.GenerationGroup
	err := r.scan(ctx, &out, `
		SELECT source, COUNT(*) AS attempts, COUNT(*) FILTER (WHERE accepted) AS accepted, ROUND(AVG(duration_ms)) AS avg_ms,
		       SUM(input_tokens) AS input_tokens, SUM(output_tokens) AS output_tokens, SUM(cost_usd)::float8 AS "cost_usd"
		FROM itinerary_generations WHERE created_at >= ? GROUP BY source ORDER BY attempts DESC, source`, since)
	return out, err
}

func (r *ReportRepository) TopDestinations(ctx context.Context, since time.Time, limit int) ([]entity.DestinationRank, error) {
	var out []entity.DestinationRank
	err := r.scan(ctx, &out, `
		SELECT d.name_vi AS name, d.origin = 'requested' AS requested, COUNT(*) AS trips
		FROM trips t JOIN destinations d ON d.id = t.destination_id
		WHERE t.created_at >= ? GROUP BY d.id ORDER BY trips DESC, d.name_vi LIMIT ?`, since, limit)
	return out, err
}

func (r *ReportRepository) BookingClicks(ctx context.Context, since time.Time) ([]entity.NamedCount, error) {
	var out []entity.NamedCount
	err := r.scan(ctx, &out, "SELECT channel AS name, COUNT(*) AS count FROM accommodation_clicks WHERE created_at >= ? GROUP BY channel ORDER BY count DESC, channel", since)
	return out, err
}

func (r *ReportRepository) RequestQueue(ctx context.Context, monthStart time.Time) (entity.RequestQueue, error) {
	var out entity.RequestQueue
	err := r.scan(ctx, &out, `
		SELECT COUNT(*) FILTER (WHERE prep_state = 'queued') AS queued, COUNT(*) FILTER (WHERE prep_state = 'running') AS running,
		       COUNT(*) FILTER (WHERE prep_state = 'ready') AS ready, COUNT(*) FILTER (WHERE prep_state = 'failed') AS failed,
		       MIN(updated_at) FILTER (WHERE prep_state = 'queued') AS oldest_queued_at,
		       COUNT(*) FILTER (WHERE created_at >= ?) AS this_month
		FROM destination_requests`, monthStart)
	return out, err
}

func (r *ReportRepository) TrafficByDay(ctx context.Context, from, to time.Time) ([]entity.TrafficDay, error) {
	out := []entity.TrafficDay{}
	err := r.scan(ctx, &out, `
		WITH counts AS (
			SELECT (hour AT TIME ZONE '`+vnZone+`')::date AS day, SUM(requests) AS requests,
			       SUM(requests) FILTER (WHERE status BETWEEN 400 AND 499) AS client_errors,
			       SUM(requests) FILTER (WHERE status >= 500) AS server_errors
			FROM api_request_stats WHERE hour >= ? GROUP BY 1)
		SELECT to_char(d, 'YYYY-MM-DD') AS day, COALESCE(c.requests, 0) AS requests,
		       COALESCE(c.client_errors, 0) AS client_errors, COALESCE(c.server_errors, 0) AS server_errors
		FROM generate_series(?::date, ?::date, INTERVAL '1 day') d LEFT JOIN counts c ON c.day = d::date ORDER BY d`,
		from, from.Format(dateLayout), to.Format(dateLayout))
	return out, err
}

func (r *ReportRepository) Routes(ctx context.Context, since time.Time, limit int) ([]entity.RouteStats, error) {
	var out []entity.RouteStats
	err := r.scan(ctx, &out, `
		SELECT method, route, SUM(requests) AS requests,
		       COALESCE(SUM(requests) FILTER (WHERE status BETWEEN 400 AND 499), 0) AS client_errors,
		       COALESCE(SUM(requests) FILTER (WHERE status >= 500), 0) AS server_errors,
		       ROUND(SUM(total_ms)::numeric / SUM(requests)) AS avg_ms, MAX(max_ms) AS max_ms
		FROM api_request_stats WHERE hour >= ? GROUP BY method, route
		ORDER BY server_errors DESC, requests DESC, route, method LIMIT ?`, since, limit)
	return out, err
}

func (r *ReportRepository) ServerErrorsSince(ctx context.Context, since time.Time) (int, int, error) {
	var out struct{ Requests, Errors int }
	err := r.scan(ctx, &out, `
		SELECT COALESCE(SUM(requests), 0) AS requests, COALESCE(SUM(requests) FILTER (WHERE status >= 500), 0) AS errors
		FROM api_request_stats WHERE hour >= date_trunc('hour', ?::timestamptz)`, since)
	return out.Requests, out.Errors, err
}

func (r *ReportRepository) DataHealth(ctx context.Context, now time.Time) (entity.DataHealth, error) {
	var out entity.DataHealth
	err := r.scan(ctx, &out, `
		SELECT (SELECT COUNT(*) FROM destinations WHERE status = 'published' AND origin = 'curated') AS curated,
		       (SELECT COUNT(*) FROM destinations WHERE status = 'published' AND origin = 'curated'
		           AND (places_discovered_at IS NULL OR places_discovered_at < CAST(@now AS timestamptz) - INTERVAL '30 days')) AS stale_curated,
		       (SELECT COUNT(*) FROM places WHERE NOT hidden) AS places,
		       (SELECT COUNT(*) FROM place_google_snapshots s JOIN places p ON p.id = s.place_id
		           WHERE NOT p.hidden AND s.expires_at > @now) AS places_with_google,
		       (SELECT COUNT(*) FROM place_google_snapshots WHERE expires_at <= @now) AS expired_snapshots,
		       (SELECT COUNT(*) FROM places WHERE needs_review) AS needs_review,
		       pg_database_size(current_database()) AS database_bytes`, map[string]any{"now": now})
	return out, err
}
