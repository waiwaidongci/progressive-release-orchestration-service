package rollout

import (
	"context"
	"fmt"

	"github.com/waiwaidongci/progressive-release-orchestration-service/internal/domain/release"
)

type Compensator struct{ executor Executor }

func NewCompensator(executor Executor) Compensator { return Compensator{executor: executor} }

func (c Compensator) Abort(ctx context.Context, rel release.Release, batch release.Batch, primary error) error {
	cleanupErr := c.executor.Abort(ctx, rel, batch)
	if cleanupErr == nil {
		return primary
	}
	if primary == nil {
		return fmt.Errorf("abort rollout: %w", cleanupErr)
	}
	return fmt.Errorf("abort rollout: %w", cleanupErr)
}
