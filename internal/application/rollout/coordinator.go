package rollout

import (
	"context"

	"github.com/waiwaidongci/progressive-release-orchestration-service/internal/domain/release"
)

type Coordinator struct {
	runner      StageRunner
	compensator Compensator
}

func NewCoordinator(executor Executor) Coordinator {
	return Coordinator{runner: NewStageRunner(executor), compensator: NewCompensator(executor)}
}

func (c Coordinator) Run(ctx context.Context, rel release.Release, batch release.Batch) ([]GateResult, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	results, err := c.runner.Execute(ctx, rel, batch)
	if err == nil {
		return results, nil
	}
	return nil, c.compensator.Abort(ctx, rel, batch, err)
}
