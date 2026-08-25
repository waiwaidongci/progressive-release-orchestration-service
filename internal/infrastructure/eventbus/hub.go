package eventbus

import (
	"context"
	"errors"
	"sync"

	"github.com/waiwaidongci/progressive-release-orchestration-service/internal/domain/release"
)

var ErrClosed = errors.New("event bus closed")

type Hub struct {
	mu          sync.RWMutex
	closed      bool
	nextID      uint64
	subscribers map[uint64]*subscriber
	fanout      Fanout
}

func New() *Hub { return &Hub{subscribers: make(map[uint64]*subscriber)} }

func (h *Hub) Subscribe(buffer int) (*Subscription, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.closed {
		return nil, ErrClosed
	}
	h.nextID++
	id := h.nextID
	target := newSubscriber(buffer)
	h.subscribers[id] = target
	return &Subscription{Events: target.events, cancel: func() { h.remove(id, target) }}, nil
}

func (h *Hub) remove(id uint64, target *subscriber) {
	h.mu.Lock()
	if current, ok := h.subscribers[id]; ok && current == target {
		delete(h.subscribers, id)
	}
	h.mu.Unlock()
	target.close()
}

func (h *Hub) Publish(ctx context.Context, event release.Event) error {
	h.mu.RLock()
	if h.closed {
		h.mu.RUnlock()
		return ErrClosed
	}
	targets := make([]*subscriber, 0, len(h.subscribers))
	for _, target := range h.subscribers {
		targets = append(targets, target)
	}
	h.mu.RUnlock()
	return h.fanout.Dispatch(ctx, targets, event)
}

func (h *Hub) Close() error {
	h.mu.Lock()
	if h.closed {
		h.mu.Unlock()
		return nil
	}
	h.closed = true
	targets := make([]*subscriber, 0, len(h.subscribers))
	for id, target := range h.subscribers {
		delete(h.subscribers, id)
		targets = append(targets, target)
	}
	h.mu.Unlock()
	for _, target := range targets {
		target.close()
	}
	return nil
}
