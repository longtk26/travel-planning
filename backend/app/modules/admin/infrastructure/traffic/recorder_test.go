package traffic

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/longtk26/travel-planning/backend/app/modules/admin/domain/entity"
)

type fakeRepo struct {
	err  error
	rows []entity.RequestStat
}

func (f *fakeRepo) Add(_ context.Context, rows []entity.RequestStat) error {
	if f.err == nil {
		f.rows = append(f.rows, rows...)
	}
	return f.err
}

func (f *fakeRepo) Purge(context.Context, time.Time, time.Time) error { return nil }

func TestRecorderAddsUpAndKeepsCountsWhenSavingFails(t *testing.T) {
	repo := &fakeRepo{err: errors.New("database down")}
	r := NewRecorder(repo)
	r.now = func() time.Time { return time.Date(2026, 12, 1, 10, 59, 0, 0, time.UTC) }
	var wg sync.WaitGroup
	for i := range 100 {
		wg.Go(func() { r.Record("GET", "/a", 200, time.Duration(i)*time.Millisecond) })
	}
	wg.Wait()
	if r.Flush(context.Background()) == nil {
		t.Fatal("the failure is reported")
	}
	r.Record("GET", "/a", 200, 500*time.Millisecond)
	r.Record("GET", "/a", 500, time.Millisecond)
	repo.err = nil
	for range 2 { // the second flush has nothing left to save
		if err := r.Flush(context.Background()); err != nil {
			t.Fatal(err)
		}
	}
	if len(repo.rows) != 2 {
		t.Fatalf("rows = %+v", repo.rows)
	}
	for _, s := range repo.rows {
		if s.Status == 200 && (s.Requests != 101 || s.TotalMs != 4950+500 || s.MaxMs != 500 || s.Hour.Minute() != 0) {
			t.Fatalf("row = %+v", s)
		}
	}
}
