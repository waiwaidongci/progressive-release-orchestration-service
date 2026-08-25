package application

import (
	"context"

	"github.com/waiwaidongci/progressive-release-orchestration-service/internal/application/preflight"
	"github.com/waiwaidongci/progressive-release-orchestration-service/internal/domain/release"
)

type PreflightAdapter struct{ Checker *preflight.Checker }

func (a PreflightAdapter) Check(ctx context.Context, serviceID, versionID, environment string, strategy release.Strategy) error {
	return a.Checker.Check(ctx, preflight.Request{ServiceID: serviceID, VersionID: versionID, Environment: environment, Strategy: strategy})
}
