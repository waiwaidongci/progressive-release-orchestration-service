package memory

import (
	"context"
	"github.com/waiwaidongci/progressive-release-orchestration-service/internal/domain/release"
	"time"
)

func (s *Store) ResetGates(_ context.Context, id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	arr := s.gates[id]
	for i := range arr {
		arr[i].Passed = false
		arr[i].EvaluatedAt = nil
	}
	s.gates[id] = arr
	return nil
}
func (s *Store) PassAllGates(_ context.Context, id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	arr := s.gates[id]
	now := time.Now().UTC()
	for i := range arr {
		arr[i].Passed = true
		arr[i].EvaluatedAt = &now
	}
	s.gates[id] = arr
	return nil
}
func (s *Store) GateStatus(_ context.Context, id string) (bool, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	arr, ok := s.gates[id]
	if !ok {
		return false, release.ErrNotFound
	}
	for _, g := range arr {
		if g.Required && !g.Passed {
			return false, nil
		}
	}
	return true, nil
}
