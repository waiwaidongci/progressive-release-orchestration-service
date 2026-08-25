package application

import (
	"context"
	"github.com/waiwaidongci/progressive-release-orchestration-service/internal/domain/release"
	"time"
)

type ServiceRepository interface {
	Save(context.Context, release.Service) error
	Get(context.Context, string) (release.Service, error)
	List(context.Context) ([]release.Service, error)
}
type VersionRepository interface {
	Save(context.Context, release.Version) error
	Get(context.Context, string) (release.Version, error)
	ListByService(context.Context, string) ([]release.Version, error)
}
type ReleaseRepository interface {
	Save(context.Context, release.Release) error
	Get(context.Context, string) (release.Release, error)
	List(context.Context, release.ReleaseFilter) ([]release.Release, error)
	Delete(context.Context, string) error
}
type BatchRepository interface {
	Save(context.Context, release.Batch) error
	List(context.Context, string) ([]release.Batch, error)
	Replace(context.Context, string, []release.Batch) error
}
type GateRepository interface {
	Save(context.Context, release.HealthGate) error
	List(context.Context, string) ([]release.HealthGate, error)
	Update(context.Context, release.HealthGate) error
}
type EventRepository interface {
	Append(context.Context, release.Event) error
	List(context.Context, string) ([]release.Event, error)
}
type EventPublisher interface {
	Publish(context.Context, release.Event) error
}
type ReleasePreflight interface {
	Check(context.Context, string, string, string, release.Strategy) error
}
type Clock interface{ Now() time.Time }
type IDGenerator interface{ NewID(prefix string) string }
type DeploymentExecutor interface {
	Prepare(context.Context, release.Release, release.Batch) error
	Promote(context.Context, release.Release, release.Batch) error
	Abort(context.Context, release.Release, release.Batch) error
	Rollback(context.Context, release.Release) error
	Health(context.Context, release.Release, release.Batch) ([]GateResult, error)
}
type GateResult struct {
	GateID  string
	Value   float64
	Passed  bool
	Message string
}
type Logger interface {
	Info(context.Context, string, map[string]any)
	Error(context.Context, string, error, map[string]any)
}
