package eventbus

import (
	"context"
	"errors"
	"sync"

	"github.com/waiwaidongci/progressive-release-orchestration-service/internal/domain/release"
)

type Fanout struct{}

func (Fanout) Dispatch(ctx context.Context, subscribers []*subscriber, event release.Event) error {
	var wg sync.WaitGroup
	errCh := make(chan error, len(subscribers))
	wg.Add(len(subscribers))
	for _, target := range subscribers {
		target := target
		go func() {
			defer wg.Done()
			if err := target.send(ctx, event); err != nil && !errors.Is(err, ErrClosed) {
				errCh <- err
			}
		}()
	}
	wg.Wait()
	close(errCh)
	var joined error
	for err := range errCh {
		joined = errors.Join(joined, err)
	}
	return joined
}
