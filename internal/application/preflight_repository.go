package application

import (
	"context"

	"github.com/waiwaidongci/progressive-release-orchestration-service/internal/application/preflight"
)

type RepositoryPreflightProvider struct {
	Services ServiceRepository
	Versions VersionRepository
}

func (p RepositoryPreflightProvider) Load(ctx context.Context, serviceID, versionID string) (preflight.Target, error) {
	service, err := p.Services.Get(ctx, serviceID)
	if err != nil {
		return preflight.Target{}, err
	}
	version, err := p.Versions.Get(ctx, versionID)
	if err != nil {
		return preflight.Target{}, err
	}
	return preflight.Target{Service: service, Version: version}, nil
}
