// Package refresh keeps a value up to date by re-fetching it in the
// background. Requests then read the cached value instantly, and a failing
// external API never slows down or breaks the page: the last good value stays.
package refresh

import (
	"context"
	"log"
	"sync"
	"time"
)

// Value holds the latest successfully fetched T. Safe for concurrent use.
type Value[T any] struct {
	mu    sync.RWMutex
	value T
	ok    bool
}

// Start fetches immediately and then every interval, in a background
// goroutine, until ctx is cancelled. After a failure it tries again after
// retry, keeping the previous value.
func Start[T any](ctx context.Context, name string, interval, retry time.Duration,
	fetch func(context.Context) (T, error)) *Value[T] {

	v := &Value[T]{}
	go func() {
		for {
			wait := interval
			if value, err := fetch(ctx); err != nil {
				log.Printf("%s: %v (retrying in %s)", name, err, retry)
				wait = retry
			} else {
				v.mu.Lock()
				v.value, v.ok = value, true
				v.mu.Unlock()
			}

			select {
			case <-ctx.Done():
				return
			case <-time.After(wait):
			}
		}
	}()
	return v
}

// Get returns the latest value, and false if nothing has been fetched yet.
func (v *Value[T]) Get() (T, bool) {
	v.mu.RLock()
	defer v.mu.RUnlock()
	return v.value, v.ok
}
