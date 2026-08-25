package idempotency

import "sync"

type Store interface {
	Get(string) (CachedResponse, bool)
	Put(string, CachedResponse)
}

type MemoryStore struct {
	mu      sync.RWMutex
	entries map[string]CachedResponse
}

func NewMemoryStore() *MemoryStore { return &MemoryStore{entries: make(map[string]CachedResponse)} }

func (s *MemoryStore) Get(key string) (CachedResponse, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	response, ok := s.entries[key]
	return response.Clone(), ok
}

func (s *MemoryStore) Put(key string, response CachedResponse) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.entries == nil {
		s.entries = make(map[string]CachedResponse)
	}
	s.entries[key] = response.Clone()
}
