package preflight

import (
	"context"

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
	return f(ctx, serviceID, versionID)
}
