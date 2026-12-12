package retry_test

import (
	"context"
	"sync/atomic"
	"time"

	retry "github.com/larsartmann/go-retry"
)

func fastConfig() retry.Config {
	return retry.Config{
		MaxAttempts:  3,
		InitialDelay: 1 * time.Millisecond,
		MaxDelay:     5 * time.Millisecond,
		Multiplier:   2.0,
	}
}

// countOnRetry installs an OnRetry callback into cfg that only counts
// invocations, and returns the counter.
func countOnRetry(cfg *retry.Config) *atomic.Int32 {
	var retryCalls atomic.Int32

	cfg.OnRetry = func(attempt int, delay time.Duration, err error) {
		retryCalls.Add(1)
	}

	return &retryCalls
}

// countOnExhausted installs an OnExhausted callback into cfg that only counts
// invocations, and returns the counter.
func countOnExhausted(cfg *retry.Config) *atomic.Int32 {
	var exhaustedCalls atomic.Int32

	cfg.OnExhausted = func(attempts int, err error) {
		exhaustedCalls.Add(1)
	}

	return &exhaustedCalls
}

// longBackoffConfig pairs with the context*DuringBackoff helpers: the 5s
// initial delay dwarfs the ~10ms a context takes to end, so the ending fires
// during the backoff sleep, never during an attempt.
func longBackoffConfig() retry.Config {
	return retry.Config{
		MaxAttempts:  10,
		InitialDelay: 5 * time.Second,
		MaxDelay:     10 * time.Second,
		Multiplier:   2.0,
	}
}

// runAlwaysFailing runs retry.Do with a fn that fails every attempt with
// failWith, and returns Do's result.
func runAlwaysFailing(ctx context.Context, cfg retry.Config, failWith error) error {
	return retry.Do(ctx, cfg, func(_ context.Context, _ int) error {
		return failWith
	})
}

// contextCanceledDuringBackoff returns a context canceled ~10ms in, while
// the first backoff sleep of longBackoffConfig is still running.
func contextCanceledDuringBackoff() (context.Context, context.CancelFunc) {
	ctx, cancel := context.WithCancel(context.Background())

	go func() {
		time.Sleep(10 * time.Millisecond) // let the first attempt fail
		cancel()
	}()

	return ctx, cancel
}

// contextDeadlineDuringBackoff returns a context whose ~10ms deadline fires
// while the first backoff sleep of longBackoffConfig is still running.
func contextDeadlineDuringBackoff() (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), 10*time.Millisecond)
}
