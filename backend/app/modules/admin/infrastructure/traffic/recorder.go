// Package traffic counts API requests in memory and saves the totals every few seconds, so counting never slows a
// request down.
package traffic

import (
	"context"
	"sync"
	"time"

	"github.com/longtk26/travel-planning/backend/app/middlewares"
	"github.com/longtk26/travel-planning/backend/app/modules/admin/domain"
	"github.com/longtk26/travel-planning/backend/app/modules/admin/domain/entity"
)

var _ middlewares.RequestRecorder = (*Recorder)(nil)

type key struct {
	hour          time.Time
	method, route string
	status        int
}

type Recorder struct {
	repo domain.IRequestStatsRepository
	now  func() time.Time

	mu   sync.Mutex
	rows map[key]*entity.RequestStat
}

func NewRecorder(repo domain.IRequestStatsRepository) *Recorder {
	return &Recorder{repo: repo, now: time.Now, rows: map[key]*entity.RequestStat{}}
}

func (r *Recorder) Record(method, route string, status int, d time.Duration) {
	ms := d.Milliseconds()
	r.add(entity.RequestStat{
		Hour: r.now().UTC().Truncate(time.Hour), Method: method, Route: route, Status: status, Requests: 1, TotalMs: ms, MaxMs: int(ms),
	})
}

func (r *Recorder) add(s entity.RequestStat) {
	r.mu.Lock()
	defer r.mu.Unlock()
	k := key{s.Hour, s.Method, s.Route, s.Status}
	if cur := r.rows[k]; cur != nil {
		cur.Requests += s.Requests
		cur.TotalMs += s.TotalMs
		cur.MaxMs = max(cur.MaxMs, s.MaxMs)
		return
	}
	r.rows[k] = &s
}

// Flush saves what was counted since the last one; on failure the counts are kept for the next.
func (r *Recorder) Flush(ctx context.Context) error {
	r.mu.Lock()
	rows := make([]entity.RequestStat, 0, len(r.rows))
	for _, s := range r.rows {
		rows = append(rows, *s)
	}
	r.rows = map[key]*entity.RequestStat{}
	r.mu.Unlock()
	if len(rows) == 0 {
		return nil
	}
	if err := r.repo.Add(ctx, rows); err != nil {
		for _, s := range rows {
			r.add(s)
		}
		return err
	}
	return nil
}
