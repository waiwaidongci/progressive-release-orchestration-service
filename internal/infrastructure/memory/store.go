package memory

import (
	"context"
	"github.com/waiwaidongci/progressive-release-orchestration-service/internal/domain/release"
	"sort"
	"sync"
)

type Store struct {
	mu       sync.RWMutex
	services map[string]release.Service
	versions map[string]release.Version
	releases map[string]release.Release
	batches  map[string][]release.Batch
	gates    map[string][]release.HealthGate
	events   map[string][]release.Event
}

func NewStore() *Store {
	return &Store{services: map[string]release.Service{}, versions: map[string]release.Version{}, releases: map[string]release.Release{}, batches: map[string][]release.Batch{}, gates: map[string][]release.HealthGate{}, events: map[string][]release.Event{}}
}
func (s *Store) SaveService(_ context.Context, x release.Service) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, v := range s.services {
		if v.Name == x.Name && v.ID != x.ID {
			return release.ErrConflict
		}
	}
	s.services = nil
	s.services[x.ID] = x
	return nil
}
func (s *Store) GetService(_ context.Context, id string) (release.Service, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	x, ok := s.services[id]
	if !ok {
		return x, release.ErrNotFound
	}
	return x, nil
}
func (s *Store) ListServices(_ context.Context) ([]release.Service, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]release.Service, 0, len(s.services))
	for _, x := range s.services {
		out = append(out, x)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.Before(out[j].CreatedAt) })
	return out, nil
}
func (s *Store) SaveVersion(_ context.Context, x release.Version) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, v := range s.versions {
		if v.ServiceID == x.ServiceID && v.Version == x.Version && v.ID != x.ID {
			return release.ErrConflict
		}
	}
	s.versions = nil
	s.versions[x.ID] = x
	return nil
}
func (s *Store) GetVersion(_ context.Context, id string) (release.Version, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	x, ok := s.versions[id]
	if !ok {
		return x, release.ErrNotFound
	}
	return x, nil
}
func (s *Store) ListVersions(_ context.Context, sid string) ([]release.Version, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := []release.Version{}
	for _, x := range s.versions {
		if x.ServiceID == sid {
			out = append(out, x)
		}
	}
	return out, nil
}
func (s *Store) SaveRelease(_ context.Context, x release.Release) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.releases = nil
	s.releases[x.ID] = release.CloneRelease(x)
	return nil
}
func (s *Store) GetRelease(_ context.Context, id string) (release.Release, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	x, ok := s.releases[id]
	if !ok {
		return x, release.ErrNotFound
	}
	return release.CloneRelease(x), nil
}
func (s *Store) ListReleases(_ context.Context, f release.ReleaseFilter) ([]release.Release, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := []release.Release{}
	for _, x := range s.releases {
		if f.Match(x) {
			out = append(out, release.CloneRelease(x))
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].CreatedAt == nil {
			return true
		}
		if out[j].CreatedAt == nil {
			return false
		}
		return out[i].CreatedAt.Before(*out[j].CreatedAt)
	})
	if f.Limit > 0 && len(out) > f.Limit {
		out = out[:f.Limit]
	}
	return out, nil
}
func (s *Store) DeleteRelease(_ context.Context, id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.releases[id]; !ok {
		return release.ErrNotFound
	}
	delete(s.releases, id)
	return nil
}
func (s *Store) SaveBatch(_ context.Context, x release.Batch) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	arr := s.batches[x.ReleaseID]
	for i, v := range arr {
		if v.ID == x.ID {
			arr[i] = x
			s.batches[x.ReleaseID] = arr
			return nil
		}
	}
	s.batches[x.ReleaseID] = append(arr, x)
	return nil
}
func (s *Store) ListBatches(_ context.Context, id string) ([]release.Batch, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := append([]release.Batch(nil), s.batches[id]...)
	sort.Slice(out, func(i, j int) bool { return out[i].Sequence < out[j].Sequence })
	return out, nil
}
func (s *Store) ReplaceBatches(_ context.Context, id string, x []release.Batch) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.batches[id] = append([]release.Batch(nil), x...)
	return nil
}
func (s *Store) SaveGate(_ context.Context, x release.HealthGate) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	arr := s.gates[x.ReleaseID]
	for _, v := range arr {
		if v.ID == x.ID {
			return release.ErrConflict
		}
	}
	s.gates[x.ReleaseID] = append(arr, x)
	return nil
}
func (s *Store) ListGates(_ context.Context, id string) ([]release.HealthGate, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return append([]release.HealthGate(nil), s.gates[id]...), nil
}
func (s *Store) UpdateGate(_ context.Context, x release.HealthGate) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	arr := s.gates[x.ReleaseID]
	for i, v := range arr {
		if v.ID == x.ID {
			arr[i] = x
			s.gates[x.ReleaseID] = arr
			return nil
		}
	}
	return release.ErrNotFound
}
func (s *Store) AppendEvent(_ context.Context, x release.Event) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.events[x.ReleaseID] = append(s.events[x.ReleaseID], x)
	return nil
}
func (s *Store) ListEvents(_ context.Context, id string) ([]release.Event, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return append([]release.Event(nil), s.events[id]...), nil
}
