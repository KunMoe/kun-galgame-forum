package push

import (
	"context"
	"time"
)

const (
	busyPause    = 250 * time.Millisecond
	idlePoll     = 5 * time.Second
	backoffStart = 5 * time.Second
	backoffCap   = 5 * time.Minute
	tickWait     = 2 * time.Minute
)

// drainLoop empties an outbox: again at once while there is work, slower while
// community refuses it.
func drainLoop(ctx context.Context, once func(context.Context) (bool, error)) {
	tick := func() (bool, error) {
		run, cancel := context.WithTimeout(ctx, tickWait)
		defer cancel()
		return once(run)
	}
	backoff := time.Duration(0)
	for {
		had, err := tick()
		wait := idlePoll
		switch {
		case err != nil:
			backoff = min(max(2*backoff, backoffStart), backoffCap)
			wait = backoff
		case had:
			backoff, wait = 0, busyPause
		default:
			backoff = 0
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(wait):
		}
	}
}
