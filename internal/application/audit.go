package application

import (
	"context"
	"fmt"
	"github.com/waiwaidongci/progressive-release-orchestration-service/internal/domain/release"
)

type AuditRecord struct {
	EventType, Message string
	Payload            map[string]any
}

func (s *Service) Audit(ctx context.Context, id string, record AuditRecord) error {
	return s.emit(ctx, id, record.EventType, record.Message, record.Payload)
}
func (s *Service) EnsureDraft(ctx context.Context, id string) (release.Release, error) {
	r, e := s.GetRelease(ctx, id)
	if e != nil {
		return r, e
	}
	if r.Status != release.StatusDraft {
		return r, fmt.Errorf("draft required: %w", release.ErrConflict)
	}
	return r, nil
}
func (s *Service) EnsureActive(ctx context.Context, id string) (release.Release, error) {
	r, e := s.GetRelease(ctx, id)
	if e != nil {
		return r, e
	}
	if r.Status != release.StatusRunning {
		return r, fmt.Errorf("active release required: %w", release.ErrConflict)
	}
	return r, nil
}
func (s *Service) MarkFailure(ctx context.Context, id, reason string) error {
	r, e := s.GetRelease(ctx, id)
	if e != nil {
		return e
	}
	return s.fail(ctx, &r, reason)
}
