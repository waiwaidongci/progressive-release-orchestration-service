package application

import (
	"context"
	"fmt"
	"github.com/waiwaidongci/progressive-release-orchestration-service/internal/domain/release"
)

type OperationResult struct {
	Release release.Release
	Event   release.Event
}

func (s *Service) StartAndAdvance(ctx context.Context, id string) (OperationResult, error) {
	r, e := s.Start(ctx, id)
	if e != nil {
		return OperationResult{}, e
	}
	r, e = s.Advance(ctx, id)
	if e != nil {
		return OperationResult{Release: r}, e
	}
	es, e := s.Events(ctx, id)
	if e != nil {
		return OperationResult{Release: r}, e
	}
	if len(es) == 0 {
		return OperationResult{Release: r}, fmt.Errorf("event missing")
	}
	return OperationResult{Release: r, Event: es[len(es)-1]}, nil
}
func (s *Service) AdvanceAll(ctx context.Context, id string) (release.Release, error) {
	r, e := s.GetRelease(ctx, id)
	if e != nil {
		return r, e
	}
	for !r.IsComplete() {
		r, e = s.Advance(ctx, id)
		if e != nil {
			return r, e
		}
	}
	return r, nil
}
func (s *Service) PauseIfRunning(ctx context.Context, id string) (release.Release, error) {
	r, e := s.GetRelease(ctx, id)
	if e != nil {
		return r, e
	}
	if r.Status == release.StatusRunning {
		return s.Pause(ctx, id)
	}
	return r, nil
}
func (s *Service) ResumeIfPaused(ctx context.Context, id string) (release.Release, error) {
	r, e := s.GetRelease(ctx, id)
	if e != nil {
		return r, e
	}
	if r.Status == release.StatusPaused {
		return s.Resume(ctx, id)
	}
	return r, nil
}
func (s *Service) RollbackIfActive(ctx context.Context, id string) (release.Release, error) {
	r, e := s.GetRelease(ctx, id)
	if e != nil {
		return r, e
	}
	if !r.Status.Active() {
		return r, fmt.Errorf("release is not active: %w", release.ErrConflict)
	}
	return s.Rollback(ctx, id)
}
