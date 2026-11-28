package refresh

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"
)

func TestRetriesAfterFailure(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	var calls atomic.Int32
	v := Start(ctx, "test", time.Hour, 10*time.Millisecond, func(context.Context) (string, error) {
		if calls.Add(1) == 1 {
			return "", errors.New("first call fails")
		}
		return "ok", nil
	})

	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if value, ok := v.Get(); ok {
			if value != "ok" {
				t.Fatalf("value = %q, want ok", value)
			}
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatal("no value after retry")
}
