package retry_test

import (
	"context"
	"errors"
	"testing"
	"time"

	errorfamily "github.com/larsartmann/go-error-family"
	retry "github.com/larsartmann/go-retry"
)

func TestDo_OnRetryCalledBetweenAttempts(t *testing.T) {
	t.Parallel()

	cfg := fastConfig()
	retryCalls := countOnRetry(&cfg)

	transient := errorfamily.NewTransient("test.transient", "fail")
	_ = retry.Do(context.Background(), cfg, func(ctx context.Context, attempt int) error {
		if attempt < 3 {
			return transient
		}

		return nil
	})

	// OnRetry is called after attempts 1 and 2 (before attempts 2 and 3)
	if retryCalls.Load() != 2 {
		t.Fatalf("expected 2 OnRetry calls, got %d", retryCalls.Load())
	}
}

func TestDo_OnExhaustedCalledAfterAllAttemptsFail(t *testing.T) {
	t.Parallel()

	var (
		exhaustedAttempts int
		exhaustedErr      error
	)

	cfg := fastConfig()
	cfg.OnExhausted = func(attempts int, err error) {
		exhaustedAttempts = attempts
		exhaustedErr = err
	}

	transient := errorfamily.NewTransient("test.transient", "fail")
	err := retry.Do(context.Background(), cfg, func(ctx context.Context, attempt int) error {
		return transient
	})

	_ = err

	if exhaustedAttempts != 3 {
		t.Fatalf("expected OnExhausted attempts=3, got %d", exhaustedAttempts)
	}

	if !errors.Is(exhaustedErr, transient) {
		t.Fatalf("expected OnExhausted err to be the transient error, got %v", exhaustedErr)
	}
}

func TestDo_OnExhaustedNotCalledOnCancel(t *testing.T) {
	// Setup intentionally mirrors TestDo_OnExhaustedNotCalledOnDeadline: only
	// the ending kind differs (cancel vs deadline stay parallel pins).
	// art-dupl:accept 7d45cdfa9d182cdb
	t.Parallel()

	ctx, cancel := contextCanceledDuringBackoff()
	defer cancel()

	transient := errorfamily.NewTransient("test.transient", "fail")

	cfg := longBackoffConfig()

	exhaustedCalls := countOnExhausted(&cfg)

	err := runAlwaysFailing(ctx, cfg, transient)

	if !errors.Is(err, retry.ErrCanceled) {
		t.Fatalf("expected ErrCanceled, got %v", err)
	}

	if exhaustedCalls.Load() != 0 {
		t.Fatalf("OnExhausted must not fire when cancellation ends the loop, got %d calls", exhaustedCalls.Load())
	}
}

func TestDo_OnExhaustedNotCalledOnDeadline(t *testing.T) {
	t.Parallel()

	ctx, cancel := contextDeadlineDuringBackoff()
	defer cancel()

	transient := errorfamily.NewTransient("test.transient", "fail")

	cfg := longBackoffConfig()

	exhaustedCalls := countOnExhausted(&cfg)

	err := runAlwaysFailing(ctx, cfg, transient)

	if !errors.Is(err, retry.ErrDeadlineExceeded) {
		t.Fatalf("expected ErrDeadlineExceeded, got %v", err)
	}

	if exhaustedCalls.Load() != 0 {
		t.Fatalf("OnExhausted must not fire when a deadline ends the loop, got %d calls", exhaustedCalls.Load())
	}
}

func TestDo_OnRetryNotCalledAfterFinalAttempt(t *testing.T) {
	t.Parallel()

	cfg := fastConfig()
	retryCalls := countOnRetry(&cfg)

	transient := errorfamily.NewTransient("test.transient", "always fail")
	_ = retry.Do(context.Background(), cfg, func(ctx context.Context, attempt int) error {
		return transient
	})

	// 3 attempts, but OnRetry fires only *between* them (after 1 and 2), never
	// after the final failure.
	if got, want := retryCalls.Load(), int32(2); got != want {
		t.Fatalf("expected %d OnRetry calls (MaxAttempts-1), got %d", want, got)
	}
}

func TestDo_OnExhaustedReceivesExactLastError(t *testing.T) {
	t.Parallel()

	transient := errorfamily.NewTransient("test.transient", "the last failure")

	var received error

	cfg := fastConfig()
	cfg.OnExhausted = func(attempts int, err error) {
		received = err
	}

	_ = retry.Do(context.Background(), cfg, func(ctx context.Context, attempt int) error {
		return transient
	})

	// Identity, not just errors.Is: OnExhausted must receive the exact last error.
	if !errors.Is(received, transient) {
		t.Fatalf("expected OnExhausted to receive the exact last error %v, got %v",
			transient, received)
	}
}

func TestDo_DelayFuncOverridesExponentialBackoff(t *testing.T) {
	t.Parallel()

	var delays []time.Duration

	cfg := fastConfig()
	cfg.DelayFunc = func(attempt int, _ error) time.Duration {
		d := time.Duration(attempt) * time.Microsecond
		delays = append(delays, d)

		return d
	}

	transient := errorfamily.NewTransient("test.transient", "fail")

	_ = retry.Do(context.Background(), cfg, func(_ context.Context, _ int) error {
		return transient
	})

	// DelayFunc is called after attempts 1 and 2 (not after the final attempt 3).
	if len(delays) != 2 {
		t.Fatalf("expected 2 DelayFunc calls, got %d", len(delays))
	}

	if delays[0] != 1*time.Microsecond || delays[1] != 2*time.Microsecond {
		t.Fatalf("expected delays [1us, 2us], got %v", delays)
	}
}

func TestDo_DelayFuncReceivesError(t *testing.T) {
	t.Parallel()

	sentinel := errorfamily.NewTransient("test.transient", "honor retry-after")

	var receivedErr error

	cfg := fastConfig()
	cfg.DelayFunc = func(_ int, err error) time.Duration {
		receivedErr = err

		return 0
	}

	_ = retry.Do(context.Background(), cfg, func(_ context.Context, _ int) error {
		return sentinel
	})

	if !errors.Is(receivedErr, sentinel) {
		t.Fatalf("expected DelayFunc to receive the error, got %v", receivedErr)
	}
}

func TestDo_DelayFuncZeroFallsBackToExponential(t *testing.T) {
	t.Parallel()

	var delayFuncCalled bool

	cfg := fastConfig()
	cfg.DelayFunc = func(_ int, _ error) time.Duration {
		delayFuncCalled = true

		return 0 // 0 = use default exponential backoff
	}

	var totalBackoff time.Duration

	cfg.OnRetry = func(_ int, delay time.Duration, _ error) {
		totalBackoff += delay
	}

	transient := errorfamily.NewTransient("test.transient", "fail")

	_ = retry.Do(context.Background(), cfg, func(_ context.Context, _ int) error {
		return transient
	})

	if !delayFuncCalled {
		t.Fatal("expected DelayFunc to be called")
	}

	// With fastConfig (1ms initial, 5ms max, multiplier 2.0), returning 0
	// should fall back to exponential backoff, not skip the delay entirely.
	// Two retries → at least the initial delay should have been used.
	if totalBackoff <= 0 {
		t.Fatalf("expected positive backoff from default, got %v", totalBackoff)
	}
}

func TestDo_OnRetryReceivesDelayFuncDelay(t *testing.T) {
	t.Parallel()

	const customDelay = 42 * time.Microsecond

	var loggedDelay time.Duration

	cfg := fastConfig()
	cfg.DelayFunc = func(_ int, _ error) time.Duration { return customDelay }
	cfg.OnRetry = func(_ int, delay time.Duration, _ error) {
		loggedDelay = delay
	}

	transient := errorfamily.NewTransient("test.transient", "fail")

	_ = retry.Do(context.Background(), cfg, func(_ context.Context, _ int) error {
		return transient
	})

	// OnRetry must receive the DelayFunc-computed delay, not the exponential one.
	if loggedDelay != customDelay {
		t.Fatalf("expected OnRetry delay=%v, got %v", customDelay, loggedDelay)
	}
}
