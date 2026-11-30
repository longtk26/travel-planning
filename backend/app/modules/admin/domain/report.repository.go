package domain

import (
	"context"
	"time"

	"github.com/longtk26/travel-planning/backend/app/modules/admin/domain/entity"
)

// IReportRepository reads across every module's tables. It is a read model for the admin pages only: it never writes
// to them, and no other module may use it.
type IReportRepository interface {
	UserStats(ctx context.Context, now time.Time) (entity.UserStats, error)
	Users(ctx context.Context, q entity.UserQuery, now time.Time) (rows []entity.UserRow, total int, err error)
	NewUsersByDay(ctx context.Context, from, to time.Time) ([]entity.DayCount, error)
	ActiveUsersByDay(ctx context.Context, from, to time.Time) ([]entity.DayCount, error)
	GoogleUsers(ctx context.Context, since time.Time, limit int) ([]entity.GoogleUser, error)

	TripStats(ctx context.Context, since time.Time) (entity.TripStats, error)
	TripsByDay(ctx context.Context, from, to time.Time) ([]entity.DayCount, error)
	Generations(ctx context.Context, since time.Time) ([]entity.GenerationGroup, error)
	TopDestinations(ctx context.Context, since time.Time, limit int) ([]entity.DestinationRank, error)
	BookingClicks(ctx context.Context, since time.Time) ([]entity.NamedCount, error)
	RequestQueue(ctx context.Context, monthStart time.Time) (entity.RequestQueue, error)

	TrafficByDay(ctx context.Context, from, to time.Time) ([]entity.TrafficDay, error)
	Routes(ctx context.Context, since time.Time, limit int) ([]entity.RouteStats, error)
	ServerErrorsSince(ctx context.Context, since time.Time) (requests, serverErrors int, err error)
	DataHealth(ctx context.Context, now time.Time) (entity.DataHealth, error)
}

// IRequestStatsRepository stores the API's own traffic counters.
type IRequestStatsRepository interface {
	Add(ctx context.Context, rows []entity.RequestStat) error
	// Purge deletes request stats and activity days past their retention.
	Purge(ctx context.Context, statsBefore, activityBefore time.Time) error
}
