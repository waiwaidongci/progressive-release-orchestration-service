package application

import (
	"context"
	"fmt"
	"github.com/waiwaidongci/progressive-release-orchestration-service/internal/domain/release"
	"strings"
)

type Service struct {
	services  ServiceRepository
	versions  VersionRepository
	releases  ReleaseRepository
	batches   BatchRepository
	gates     GateRepository
	events    EventRepository
	publisher EventPublisher
	preflight ReleasePreflight
	exec      DeploymentExecutor
	clock     Clock
	ids       IDGenerator
	sm        release.StateMachine
}
type Dependencies struct {
	Services  ServiceRepository
	Versions  VersionRepository
	Releases  ReleaseRepository
	Batches   BatchRepository
	Gates     GateRepository
	Events    EventRepository
	Publisher EventPublisher
	Preflight ReleasePreflight
	Executor  DeploymentExecutor
	Clock     Clock
	IDs       IDGenerator
}

func New(d Dependencies) (*Service, error) {
	if d.Services == nil || d.Versions == nil || d.Releases == nil || d.Batches == nil || d.Gates == nil || d.Events == nil || d.Executor == nil || d.Clock == nil || d.IDs == nil {
		return nil, fmt.Errorf("missing application dependency")
	}
	return &Service{services: d.Services, versions: d.Versions, releases: d.Releases, batches: d.Batches, gates: d.Gates, events: d.Events, publisher: d.Publisher, preflight: d.Preflight, exec: d.Executor, clock: d.Clock, ids: d.IDs, sm: release.NewStateMachine()}, nil
}
func (s *Service) CreateService(ctx context.Context, name, description string) (release.Service, error) {
	now := s.clock.Now()
	x := release.Service{ID: s.ids.NewID("svc"), Name: strings.TrimSpace(name), Description: description, CreatedAt: now, UpdatedAt: now}
	if e := x.Validate(); e != nil {
		return x, e
	}
	if e := s.services.Save(ctx, x); e != nil {
		return x, fmt.Errorf("save service: %w", e)
	}
	return x, nil
}
func (s *Service) GetService(ctx context.Context, id string) (release.Service, error) {
	return s.services.Get(ctx, id)
}
func (s *Service) ListServices(ctx context.Context) ([]release.Service, error) {
	return s.services.List(ctx)
}
func (s *Service) CreateVersion(ctx context.Context, sid, version, artifact string, metadata map[string]string) (release.Version, error) {
	if _, e := s.services.Get(ctx, sid); e != nil {
		return release.Version{}, e
	}
	x := release.Version{ID: s.ids.NewID("ver"), ServiceID: sid, Version: strings.TrimSpace(version), Artifact: strings.TrimSpace(artifact), Metadata: metadata, CreatedAt: s.clock.Now()}
	if e := x.Validate(); e != nil {
		return x, e
	}
	if e := s.versions.Save(ctx, x); e != nil {
		return x, fmt.Errorf("save version: %w", e)
	}
	return x, nil
}
func (s *Service) ListVersions(ctx context.Context, sid string) ([]release.Version, error) {
	return s.versions.ListByService(ctx, sid)
}
func (s *Service) CreateRelease(ctx context.Context, sid, vid, env string, strategy release.Strategy, percentages []int) (release.Release, error) {
	if s.preflight != nil {
		if err := s.preflight.Check(ctx, sid, vid, env, strategy); err != nil {
			return release.Release{}, err
		}
	}
	if _, e := s.services.Get(ctx, sid); e != nil {
		return release.Release{}, e
	}
	v, e := s.versions.Get(ctx, vid)
	if e != nil {
		return release.Release{}, e
	}
	if v.ServiceID != sid {
		return release.Release{}, fmt.Errorf("version service mismatch: %w", release.ErrInvalid)
	}
	if len(percentages) == 0 {
		percentages = release.DefaultBatches(strategy)
	}
	now := s.clock.Now()
	x := release.Release{ID: s.ids.NewID("rel"), ServiceID: sid, VersionID: vid, Environment: strings.TrimSpace(env), Strategy: strategy, Status: release.StatusDraft, BatchPercentages: percentages, CreatedAt: &now}
	if e := x.Validate(); e != nil {
		return x, e
	}
	if e := s.releases.Save(ctx, x); e != nil {
		return x, e
	}
	for i, p := range percentages {
		b := release.Batch{ID: s.ids.NewID("batch"), ReleaseID: x.ID, Sequence: i + 1, Percentage: p, Status: release.BatchPending}
		if e := s.batches.Save(ctx, b); e != nil {
			return x, e
		}
	}
	g := release.HealthGate{ID: s.ids.NewID("gate"), ReleaseID: x.ID, Name: "error-rate", Metric: "error_rate", Operator: "<", Threshold: 5, Required: true}
	if e := s.gates.Save(ctx, g); e != nil {
		return x, e
	}
	_ = s.emit(ctx, x.ID, "release.created", "release created", nil)
	return x, nil
}
func (s *Service) GetRelease(ctx context.Context, id string) (release.Release, error) {
	return s.releases.Get(ctx, id)
}
func (s *Service) ListReleases(ctx context.Context, f release.ReleaseFilter) ([]release.Release, error) {
	return s.releases.List(ctx, f)
}
func (s *Service) transition(ctx context.Context, id string, fn func(*release.Release) error, typ string) (release.Release, error) {
	r, e := s.releases.Get(ctx, id)
	if e != nil {
		return r, e
	}
	if e = fn(&r); e != nil {
		return r, e
	}
	if r.Status == release.StatusRunning && r.StartedAt == nil {
		n := s.clock.Now()
		r.StartedAt = &n
	}
	if e = s.releases.Save(ctx, r); e != nil {
		return r, e
	}
	_ = s.emit(ctx, id, typ, typ, nil)
	return r, nil
}
func (s *Service) Start(ctx context.Context, id string) (release.Release, error) {
	return s.transition(ctx, id, s.sm.Start, "release.started")
}
func (s *Service) Pause(ctx context.Context, id string) (release.Release, error) {
	return s.transition(ctx, id, s.sm.Pause, "release.paused")
}
func (s *Service) Resume(ctx context.Context, id string) (release.Release, error) {
	return s.transition(ctx, id, s.sm.Resume, "release.resumed")
}
func (s *Service) Cancel(ctx context.Context, id string) (release.Release, error) {
	return s.transition(ctx, id, s.sm.Cancel, "release.cancelled")
}
func (s *Service) Advance(ctx context.Context, id string) (release.Release, error) {
	r, e := s.releases.Get(ctx, id)
	if e != nil {
		return r, e
	}
	if r.Status != release.StatusRunning {
		return r, fmt.Errorf("advance requires running: %w", release.ErrConflict)
	}
	bs, e := s.batches.List(ctx, id)
	if e != nil {
		return r, e
	}
	if r.CurrentBatch >= len(bs) {
		return r, fmt.Errorf("already complete: %w", release.ErrConflict)
	}
	b := bs[r.CurrentBatch]
	start := s.clock.Now()
	b.Status = release.BatchRunning
	b.StartedAt = &start
	bs[r.CurrentBatch] = b
	_ = s.batches.Replace(ctx, id, bs)
	stageCtx := context.Background()
	if e = s.exec.Prepare(stageCtx, r, b); e != nil {
		return r, s.fail(ctx, &r, e.Error())
	}
	if e = s.exec.Promote(stageCtx, r, b); e != nil {
		return r, s.fail(ctx, &r, e.Error())
	}
	results, e := s.exec.Health(stageCtx, r, b)
	if e != nil {
		return r, s.fail(ctx, &r, e.Error())
	}
	gs, _ := s.gates.List(ctx, id)
	for i := range gs {
		passed := true
		for _, result := range results {
			if result.GateID == gs[i].ID || result.GateID == "" {
				passed = passed && result.Passed
			}
		}
		gs[i].Passed = passed
		now := s.clock.Now()
		gs[i].EvaluatedAt = &now
		_ = s.gates.Update(ctx, gs[i])
	}
	for _, g := range gs {
		if g.Required && !g.Passed {
			return r, fmt.Errorf("gate %s: %w", g.Name, release.ErrGateFailed)
		}
	}
	n := s.clock.Now()
	b.Status = release.BatchSucceeded
	b.CompletedAt = &n
	bs[r.CurrentBatch] = b
	_ = s.batches.Replace(ctx, id, bs)
	r.CurrentBatch++
	if r.CurrentBatch >= len(bs) {
		if e = s.sm.Complete(&r); e != nil {
			return r, e
		}
		r.FinishedAt = &n
	}
	if e = s.releases.Save(ctx, r); e != nil {
		return r, e
	}
	_ = s.emit(ctx, id, "batch.completed", fmt.Sprintf("batch %d completed", b.Sequence), map[string]any{"percentage": b.Percentage})
	return r, nil
}
func (s *Service) fail(ctx context.Context, r *release.Release, reason string) error {
	if e := s.sm.Fail(r, reason); e != nil {
		return e
	}
	n := s.clock.Now()
	r.FinishedAt = &n
	_ = s.releases.Save(ctx, *r)
	_ = s.emit(ctx, r.ID, "release.failed", reason, nil)
	return nil
}
func (s *Service) Rollback(ctx context.Context, id string) (release.Release, error) {
	r, e := s.releases.Get(ctx, id)
	if e != nil {
		return r, e
	}
	if e = s.exec.Rollback(ctx, r); e != nil {
		return r, e
	}
	if e = s.sm.Rollback(&r); e != nil {
		return r, e
	}
	n := s.clock.Now()
	r.FinishedAt = &n
	if e = s.releases.Save(ctx, r); e != nil {
		return r, e
	}
	_ = s.emit(ctx, id, "release.rolled_back", "release rolled back", nil)
	return r, nil
}
func (s *Service) Events(ctx context.Context, id string) ([]release.Event, error) {
	return s.events.List(ctx, id)
}
func (s *Service) Batches(ctx context.Context, id string) ([]release.Batch, error) {
	return s.batches.List(ctx, id)
}
func (s *Service) Gates(ctx context.Context, id string) ([]release.HealthGate, error) {
	return s.gates.List(ctx, id)
}
func (s *Service) emit(ctx context.Context, id, typ, msg string, payload map[string]any) error {
	event := release.Event{ID: s.ids.NewID("evt"), ReleaseID: id, Type: typ, Message: msg, Payload: payload, CreatedAt: s.clock.Now()}
	if err := s.events.Append(ctx, event); err != nil {
		return err
	}
	if s.publisher != nil {
		return s.publisher.Publish(ctx, event)
	}
	return nil
}
