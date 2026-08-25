package application

import (
	"context"
	"github.com/waiwaidongci/progressive-release-orchestration-service/internal/domain/release"
	"sort"
	"time"
)

type ReleaseSummary struct {
	ID, ServiceID, VersionID, Environment, Strategy, Status string
	CurrentBatch, TotalBatches, CurrentPercentage           int
	CreatedAt                                               *time.Time
}

func (s *Service) Summaries(ctx context.Context, f release.ReleaseFilter) ([]ReleaseSummary, error) {
	rs, e := s.ListReleases(ctx, f)
	if e != nil {
		return nil, e
	}
	out := make([]ReleaseSummary, 0, len(rs))
	for _, r := range rs {
		out = append(out, ReleaseSummary{ID: r.ID, ServiceID: r.ServiceID, VersionID: r.VersionID, Environment: r.Environment, Strategy: r.Strategy.String(), Status: string(r.Status), CurrentBatch: r.CurrentBatch, TotalBatches: len(r.BatchPercentages), CurrentPercentage: r.CurrentPercentage(), CreatedAt: r.CreatedAt})
	}
	return out, nil
}
func SortSummariesByStatus(xs []ReleaseSummary) {
	sort.SliceStable(xs, func(i, j int) bool { return xs[i].Status < xs[j].Status })
}

type EventPage struct {
	Items []release.Event
	Next  string
}

func (s *Service) EventPage(ctx context.Context, id string, limit int) (EventPage, error) {
	es, e := s.Events(ctx, id)
	if e != nil {
		return EventPage{}, e
	}
	if limit <= 0 {
		limit = 50
	}
	if len(es) <= limit {
		return EventPage{Items: es}, nil
	}
	return EventPage{Items: es[:limit], Next: es[limit].ID}, nil
}
func (s *Service) ReleaseExists(ctx context.Context, id string) bool {
	_, e := s.GetRelease(ctx, id)
	return e == nil
}
func (s *Service) CanStart(ctx context.Context, id string) error {
	r, e := s.GetRelease(ctx, id)
	if e != nil {
		return e
	}
	if r.Status != release.StatusDraft {
		return release.ErrConflict
	}
	return nil
}
