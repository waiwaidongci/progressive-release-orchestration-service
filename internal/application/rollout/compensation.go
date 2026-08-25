package rollout

import (
	"context"
	"errors"
	"fmt"

	"github.com/waiwaidongci/progressive-release-orchestration-service/internal/domain/release"
)

type Compensator struct{ executor Executor }

func NewCompensator(executor Executor) Compensator { return Compensator{executor: executor} }

func (c Compensator) Abort(ctx context.Context, rel release.Release, batch release.Batch, primary error) error {
	cleanupCtx := context.WithoutCancel(ctx)
	cleanupErr := c.executor.Abort(cleanupCtx, rel, batch)
	if cleanupErr == nil {
		return primary
	}
	if primary == nil {
		return fmt.Errorf("abort rollout: %w", cleanupErr)
	}
	return errors.Join(primary, fmt.Errorf("abort rollout: %w", cleanupErr))
}
