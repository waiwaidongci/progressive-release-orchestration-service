package config

import "sync"

type Snapshot struct {
	mu      sync.RWMutex
	current Config
}

func NewSnapshot(initial Config) *Snapshot { return &Snapshot{current: initial} }

func (s *Snapshot) Load() Config {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.current
}

func (s *Snapshot) Commit(next Config) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.current = next
}
