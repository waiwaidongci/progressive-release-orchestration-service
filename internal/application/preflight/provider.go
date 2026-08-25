package preflight

import (
	"context"
	"fmt"

	"github.com/waiwaidongci/progressive-release-orchestration-service/internal/domain/release"
)

type Target struct {
	Service release.Service
	Version release.Version
}

type Provider interface {
	Load(context.Context, string, string) (Target, error)
}

type ProviderFunc func(context.Context, string, string) (Target, error)

func (f ProviderFunc) Load(ctx context.Context, serviceID, versionID string) (Target, error) {
	target, err := f(ctx, serviceID, versionID)
	if err != nil {
		return Target{}, fmt.Errorf("provider load: %v", err)
	}
	return target, nil
}
