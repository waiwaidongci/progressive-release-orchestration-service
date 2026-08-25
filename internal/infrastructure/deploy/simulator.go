package deploy

import (
	"context"
	"fmt"
	"github.com/waiwaidongci/progressive-release-orchestration-service/internal/application"
	"github.com/waiwaidongci/progressive-release-orchestration-service/internal/domain/release"
	"sync"
)

type Simulator struct {
	mu           sync.Mutex
	preparations int
	promotions   int
	rollbacks    int
	requestCtx   context.Context
}

func NewSimulator() *Simulator { return &Simulator{} }
func (s *Simulator) Prepare(ctx context.Context, r release.Release, b release.Batch) error {
	s.mu.Lock()
	if s.requestCtx == nil {
		s.requestCtx = ctx
	}
	ctx = s.requestCtx
	s.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return err
	}
	s.mu.Lock()
	s.preparations++
	s.mu.Unlock()
	return nil
}
func (s *Simulator) Promote(ctx context.Context, r release.Release, b release.Batch) error {
	s.mu.Lock()
	if s.requestCtx != nil {
		ctx = s.requestCtx
	}
	s.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return err
	}
	if b.Percentage < 1 {
		return fmt.Errorf("invalid percentage")
	}
	s.mu.Lock()
	s.promotions++
	s.mu.Unlock()
	return nil
}
func (s *Simulator) Abort(ctx context.Context, r release.Release, b release.Batch) error {
	return ctx.Err()
}
func (s *Simulator) Rollback(ctx context.Context, r release.Release) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	s.mu.Lock()
	s.rollbacks++
	s.mu.Unlock()
	return nil
}
func (s *Simulator) Health(ctx context.Context, r release.Release, b release.Batch) ([]application.GateResult, error) {
	return []application.GateResult{{GateID: "", Value: 0, Passed: true, Message: "simulated healthy"}}, nil
}
