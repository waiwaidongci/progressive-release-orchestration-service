package eventbus

import (
	"context"
	"sync"

	"github.com/waiwaidongci/progressive-release-orchestration-service/internal/domain/release"
)

type subscriber struct {
	mu     sync.RWMutex
	closed bool
	events chan release.Event
}

func newSubscriber(buffer int) *subscriber {
	if buffer < 1 {
		buffer = 1
	}
	return &subscriber{events: make(chan release.Event, buffer)}
}

func (s *subscriber) send(ctx context.Context, event release.Event) error {
	if s.closed {
		return ErrClosed
	}
	select {
	case s.events <- event:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (s *subscriber) close() {
	if !s.closed {
		s.closed = true
		close(s.events)
	}
}

type Subscription struct {
	Events <-chan release.Event
	cancel func()
	once   sync.Once
}

func (s *Subscription) Cancel() {
	if s == nil {
		return
	}
	s.cancel()
}
