package rollout

import (
	"context"

	"github.com/waiwaidongci/progressive-release-orchestration-service/internal/domain/release"
)

type GateResult struct {
	GateID  string
	Value   float64
	Passed  bool
	Message string
}

type Executor interface {
	Prepare(context.Context, release.Release, release.Batch) error
	Promote(context.Context, release.Release, release.Batch) error
	Abort(context.Context, release.Release, release.Batch) error
	Health(context.Context, release.Release, release.Batch) ([]GateResult, error)
}

type StageRunner struct{ executor Executor }

func NewStageRunner(executor Executor) StageRunner { return StageRunner{executor: executor} }

func (r StageRunner) Execute(ctx context.Context, rel release.Release, batch release.Batch) ([]GateResult, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if err := r.executor.Prepare(ctx, rel, batch); err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if err := r.executor.Promote(ctx, rel, batch); err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return r.executor.Health(ctx, rel, batch)
}
