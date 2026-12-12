package retry_test

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	errorfamily "github.com/larsartmann/go-error-family"
	retry "github.com/larsartmann/go-retry"
)

func TestDo_ContextCancellationDuringBackoff(t *testing.T) {
	// Setup intentionally mirrors TestDo_OnExhaustedNotCalledOnCancel: same
	// cancel-mid-backoff scenario, different pinned behavior.
	// art-dupl:accept 1c7e182f8fd72922
	t.Parallel()

	ctx, cancel := contextCanceledDuringBackoff()
	defer cancel()

	transient := errorfamily.NewTransient("test.transient", "fail")

	cfg := longBackoffConfig()

	err := runAlwaysFailing(ctx, cfg, transient)

	if !errors.Is(err, retry.ErrCanceled) {
		t.Fatalf("expected ErrCanceled, got %v", err)
	}

	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled in chain, got %v", err)
	}

	if errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("cancel must not match DeadlineExceeded, got %v", err)
	}
}

func TestDo_DeadlineExceededDuringBackoff(t *testing.T) {
	// Setup intentionally mirrors TestDo_OnExhaustedNotCalledOnDeadline: same
	// deadline-mid-backoff scenario, different pinned behavior.
	// art-dupl:accept 3cf304f8e1f9a926
	t.Parallel()

	ctx, cancel := contextDeadlineDuringBackoff()
	defer cancel()

	transient := errorfamily.NewTransient("test.transient", "fail")

	cfg := longBackoffConfig()

	err := runAlwaysFailing(ctx, cfg, transient)

	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected context.DeadlineExceeded in chain, got %v", err)
	}

	if !errors.Is(err, retry.ErrDeadlineExceeded) {
		t.Fatalf("expected ErrDeadlineExceeded, got %v", err)
	}

	if errors.Is(err, retry.ErrCanceled) {
		t.Fatalf("deadline must not match ErrCanceled, got %v", err)
	}

	if !errors.Is(err, transient) {
		t.Fatalf("expected last attempt error in chain, got %v", err)
	}
}

func TestDo_NestedRetriesAreFailClosed(t *testing.T) {
	t.Parallel()

	var innerCalls atomic.Int32

	var outerCalls atomic.Int32

	err := retry.Do(context.Background(), fastConfig(), func(ctx context.Context, attempt int) error {
		outerCalls.Add(1)

		return retry.Do(ctx, fastConfig(), func(ctx context.Context, innerAttempt int) error {
			innerCalls.Add(1)

			return errorfamily.NewTransient("inner.always.fails", "inner always fails")
		})
	})

	if !errors.Is(err, retry.ErrExhausted) {
		t.Fatalf("expected ErrExhausted, got %v", err)
	}

	if outerCalls.Load() != 1 {
		t.Fatalf("outer loop must make exactly 1 attempt on inner exhaustion (fail-closed), got %d", outerCalls.Load())
	}

	if innerCalls.Load() != 3 {
		t.Fatalf("inner loop must make its own 3 attempts, got %d", innerCalls.Load())
	}
}

func TestDo_NestedRetriesAmplifyWhenOverridden(t *testing.T) {
	t.Parallel()

	var outerCalls atomic.Int32

	var innerCalls atomic.Int32

	cfg := fastConfig()
	// Deliberate override: retry everything except caller-input rejections —
	// including the Infrastructure-family exhaustion the inner loop returns,
	// which the default predicate treats as terminal.
	cfg.IsRetryable = func(err error) bool {
		return errorfamily.Classify(err) != errorfamily.Rejection
	}

	err := retry.Do(context.Background(), cfg, func(ctx context.Context, attempt int) error {
		outerCalls.Add(1)

		return retry.Do(ctx, fastConfig(), func(ctx context.Context, innerAttempt int) error {
			innerCalls.Add(1)

			return errorfamily.NewTransient("inner.always.fails", "inner always fails")
		})
	})

	if !errors.Is(err, retry.ErrExhausted) {
		t.Fatalf("expected ErrExhausted, got %v", err)
	}

	if outerCalls.Load() != 3 {
		t.Fatalf("overridden predicate must re-enable amplification: expected 3 outer attempts, got %d",
			outerCalls.Load())
	}

	if innerCalls.Load() != 9 {
		t.Fatalf("each outer attempt must run a full inner loop: expected 9 inner attempts, got %d", innerCalls.Load())
	}
}

func TestDo_NestedExhaustionWithPromotedCodeStaysTerminal(t *testing.T) {
	t.Parallel()

	transient := errorfamily.NewTransient("test.rate_limited", "inner always fails")

	var outerCalls atomic.Int32

	err := retry.Do(context.Background(), fastConfig(), func(ctx context.Context, _ int) error {
		outerCalls.Add(1)

		return retry.Do(ctx, fastConfig(), func(_ context.Context, _ int) error {
			return transient
		})
	})

	if !errors.Is(err, retry.ErrExhausted) {
		t.Fatalf("expected the inner loop's ErrExhausted, got %v", err)
	}

	if outerCalls.Load() != 1 {
		t.Fatalf("promoted code must not re-open inner exhaustion: expected 1 outer attempt, got %d",
			outerCalls.Load())
	}

	if code := errorfamily.Code(err); code != "test.rate_limited" {
		t.Fatalf("expected the promoted code %q to survive the outer return, got %q", "test.rate_limited", code)
	}

	if family := errorfamily.Classify(err); family != errorfamily.Infrastructure {
		t.Fatalf("inner exhaustion must stay Infrastructure to the outer loop, got %s", family)
	}
}

func TestDo_PreCanceledContextReturnsErrCanceled(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithCancel(context.Background())
	cancel() // canceled before Do starts

	// Hand-rolled on purpose, not longBackoffConfig(): the context is already
	// canceled, so one 5s initial delay makes the backoff select deterministic;
	// the helper's ten attempts and 10s cap serve contexts that end mid-sleep.
	cfg := retry.Config{
		MaxAttempts:  3,
		InitialDelay: 5 * time.Second, // long delay so the pre-cancel deterministically wins the select
		MaxDelay:     5 * time.Second,
		Multiplier:   2.0,
	}

	transient := errorfamily.NewTransient("test.transient", "fail")

	var calls atomic.Int32

	err := retry.Do(ctx, cfg, func(ctx context.Context, attempt int) error {
		calls.Add(1)

		return transient
	})

	// The first attempt runs; the backoff select then sees ctx.Done() immediately.
	if !errors.Is(err, retry.ErrCanceled) {
		t.Fatalf("expected ErrCanceled with a pre-canceled context, got %v", err)
	}

	if got, want := calls.Load(), int32(1); got != want {
		t.Fatalf("expected %d call (no real backoff after cancel), got %d", want, got)
	}
}
