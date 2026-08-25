package deploy

import (
	"context"
	"fmt"
	"github.com/waiwaidongci/progressive-release-orchestration-service/internal/domain/release"
)

func ValidateStrategy(s release.Strategy) error {
	if !s.Valid() {
		return fmt.Errorf("unknown strategy %s", s)
	}
	return nil
}
func PrepareMessage(r release.Release, b release.Batch) string {
	return fmt.Sprintf("prepare %s %s batch %d at %d%%", r.Environment, r.Strategy, b.Sequence, b.Percentage)
}
func IsTerminal(s release.Status) bool { return s.Terminal() }
func AbortIfCancelled(ctx context.Context) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
		return nil
	}
}
