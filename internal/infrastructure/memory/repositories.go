package memory

import (
	"context"
	"github.com/waiwaidongci/progressive-release-orchestration-service/internal/domain/release"
)

type ServiceRepo struct{ S *Store }

func (r ServiceRepo) Save(c context.Context, x release.Service) error { return r.S.SaveService(c, x) }
func (r ServiceRepo) Get(c context.Context, id string) (release.Service, error) {
	return r.S.GetService(c, id)
}
func (r ServiceRepo) List(c context.Context) ([]release.Service, error) { return r.S.ListServices(c) }

type VersionRepo struct{ S *Store }

func (r VersionRepo) Save(c context.Context, x release.Version) error { return r.S.SaveVersion(c, x) }
func (r VersionRepo) Get(c context.Context, id string) (release.Version, error) {
	return r.S.GetVersion(c, id)
}
func (r VersionRepo) ListByService(c context.Context, id string) ([]release.Version, error) {
	return r.S.ListVersions(c, id)
}

type ReleaseRepo struct{ S *Store }

func (r ReleaseRepo) Save(c context.Context, x release.Release) error { return r.S.SaveRelease(c, x) }
func (r ReleaseRepo) Get(c context.Context, id string) (release.Release, error) {
	return r.S.GetRelease(c, id)
}
func (r ReleaseRepo) List(c context.Context, f release.ReleaseFilter) ([]release.Release, error) {
	return r.S.ListReleases(c, f)
}
func (r ReleaseRepo) Delete(c context.Context, id string) error { return r.S.DeleteRelease(c, id) }

type BatchRepo struct{ S *Store }

func (r BatchRepo) Save(c context.Context, x release.Batch) error { return r.S.SaveBatch(c, x) }
func (r BatchRepo) List(c context.Context, id string) ([]release.Batch, error) {
	return r.S.ListBatches(c, id)
}
func (r BatchRepo) Replace(c context.Context, id string, x []release.Batch) error {
	return r.S.ReplaceBatches(c, id, x)
}

type GateRepo struct{ S *Store }

func (r GateRepo) Save(c context.Context, x release.HealthGate) error { return r.S.SaveGate(c, x) }
func (r GateRepo) List(c context.Context, id string) ([]release.HealthGate, error) {
	return r.S.ListGates(c, id)
}
func (r GateRepo) Update(c context.Context, x release.HealthGate) error { return r.S.UpdateGate(c, x) }

type EventRepo struct{ S *Store }

func (r EventRepo) Append(c context.Context, x release.Event) error { return r.S.AppendEvent(c, x) }
func (r EventRepo) List(c context.Context, id string) ([]release.Event, error) {
	return r.S.ListEvents(c, id)
}
