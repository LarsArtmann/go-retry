package retry_test

import (
	"context"
	"errors"
	"fmt"
	"sync/atomic"
	"testing"
	"time"

	errorfamily "github.com/larsartmann/go-error-family"
	retry "github.com/larsartmann/go-retry"
)

func TestDo_SucceedsOnFirstAttempt(t *testing.T) {
	t.Parallel()

	var calls atomic.Int32

	err := retry.Do(
		context.Background(),
		fastConfig(),
		func(ctx context.Context, attempt int) error {
			calls.Add(1)

			return nil
		},
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if calls.Load() != 1 {
		t.Fatalf("expected 1 call, got %d", calls.Load())
	}
}

func TestDo_RetriesUntilSuccess(t *testing.T) {
	t.Parallel()

	var calls atomic.Int32

	err := retry.Do(
		context.Background(),
		fastConfig(),
		func(ctx context.Context, attempt int) error {
			calls.Add(1)

			if attempt < 3 {
				return errorfamily.NewTransient("test.transient", "fail")
			}

			return nil
		},
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if calls.Load() != 3 {
		t.Fatalf("expected 3 calls, got %d", calls.Load())
	}
}

func TestDo_ConcurrentInvocationsShareNoMutableState(t *testing.T) {
	t.Parallel()

	const invocationCount = 100

	results := make(chan error, invocationCount)

	for range invocationCount {
		go func() {
			var calls atomic.Int32

			err := retry.Do(context.Background(), fastConfig(), func(ctx context.Context, attempt int) error {
				calls.Add(1)

				if attempt == 1 {
					return errorfamily.NewTransient("test.transient", "retry once")
				}

				return nil
			})
			if err != nil {
				results <- err

				return
			}

			if calls.Load() != 2 {
				results <- fmt.Errorf("expected 2 calls, got %d", calls.Load())

				return
			}

			results <- nil
		}()
	}

	for range invocationCount {
		if err := <-results; err != nil {
			t.Fatalf("concurrent retry invocation failed: %v", err)
		}
	}
}

func TestDo_ReturnsErrExhaustedWhenAllAttemptsFail(t *testing.T) {
	t.Parallel()

	transient := errorfamily.NewTransient("test.transient", "always fail")

	var calls atomic.Int32

	err := retry.Do(
		context.Background(),
		fastConfig(),
		func(ctx context.Context, attempt int) error {
			calls.Add(1)

			return transient
		},
	)

	if !errors.Is(err, retry.ErrExhausted) {
		t.Fatalf("expected ErrExhausted, got %v", err)
	}

	if !errors.Is(err, transient) {
		t.Fatalf("expected cause to be wrapped, got %v", err)
	}

	if calls.Load() != 3 {
		t.Fatalf("expected 3 calls, got %d", calls.Load())
	}
}

func TestDo_DoesNotRetryNonRetryableError(t *testing.T) {
	t.Parallel()

	rejection := errorfamily.NewRejection("test.rejection", "non-retryable")

	var calls atomic.Int32

	err := retry.Do(
		context.Background(),
		fastConfig(),
		func(ctx context.Context, attempt int) error {
			calls.Add(1)

			return rejection
		},
	)

	if err != rejection { //nolint:errorlint // identity check is deliberate: the typed error must never be re-wrapped
		t.Fatalf("expected the typed rejection returned by identity, got %v", err)
	}

	if calls.Load() != 1 {
		t.Fatalf("expected 1 call (no retry), got %d", calls.Load())
	}
}

func TestDo_RespectsCustomIsRetryable(t *testing.T) {
	t.Parallel()

	sentinel := errors.New("custom sentinel")
	cfg := fastConfig()
	cfg.IsRetryable = func(err error) bool { return errors.Is(err, sentinel) }

	var calls atomic.Int32

	err := retry.Do(context.Background(), cfg, func(ctx context.Context, attempt int) error {
		calls.Add(1)

		return sentinel
	})

	if !errors.Is(err, retry.ErrExhausted) {
		t.Fatalf("expected ErrExhausted, got %v", err)
	}

	if calls.Load() != 3 {
		t.Fatalf("expected 3 calls, got %d", calls.Load())
	}
}

func TestDo_AttemptNumberStartsAt1(t *testing.T) {
	t.Parallel()

	var attempts []int

	_ = retry.Do(context.Background(), fastConfig(), func(ctx context.Context, attempt int) error {
		attempts = append(attempts, attempt)
		if attempt < 2 {
			return errorfamily.NewTransient("test.transient", "fail")
		}

		return nil
	})

	if len(attempts) != 2 || attempts[0] != 1 || attempts[1] != 2 {
		t.Fatalf("expected attempts [1,2], got %v", attempts)
	}
}

func TestDo_InvalidConfigReturnsError(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		config retry.Config
	}{
		{
			name:   "zero attempts",
			config: retry.Config{MaxAttempts: 0, InitialDelay: 1, MaxDelay: 1, Multiplier: 2},
		},
		{
			name:   "zero initial delay",
			config: retry.Config{MaxAttempts: 1, InitialDelay: 0, MaxDelay: 1, Multiplier: 2},
		},
		{
			name:   "zero max delay",
			config: retry.Config{MaxAttempts: 1, InitialDelay: 1, MaxDelay: 0, Multiplier: 2},
		},
		{
			name:   "multiplier <= 1",
			config: retry.Config{MaxAttempts: 1, InitialDelay: 1, MaxDelay: 1, Multiplier: 1},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := retry.Do(
				context.Background(),
				tt.config,
				func(ctx context.Context, attempt int) error {
					t.Fatal("fn should not be called with invalid config")

					return nil
				},
			)

			if errorfamily.Classify(err) != errorfamily.Rejection {
				t.Fatalf(
					"expected Rejection family, got %v (family: %s)",
					err,
					errorfamily.Classify(err),
				)
			}
		})
	}
}

func TestDo_NilIsRetryableDefaultsToErrorFamily(t *testing.T) {
	t.Parallel()

	cfg := retry.Config{
		MaxAttempts:  2,
		InitialDelay: 1 * time.Millisecond,
		MaxDelay:     1 * time.Millisecond,
		Multiplier:   2.0,
		IsRetryable:  nil, // should default to errorfamily.IsRetryable
	}

	var calls atomic.Int32

	_ = retry.Do(context.Background(), cfg, func(ctx context.Context, attempt int) error {
		calls.Add(1)

		return errorfamily.NewTransient("test.transient", "retryable")
	})

	if calls.Load() != 2 {
		t.Fatalf("expected 2 calls with default IsRetryable, got %d", calls.Load())
	}
}
