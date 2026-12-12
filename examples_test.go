package retry_test

import (
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"time"

	errorfamily "github.com/larsartmann/go-error-family"
	retry "github.com/larsartmann/go-retry"
)

func ExampleDo() {
	cfg := retry.Config{
		MaxAttempts:  5,
		InitialDelay: 10 * time.Millisecond,
		MaxDelay:     50 * time.Millisecond,
		Multiplier:   2.0,
	}

	var attempt int

	err := retry.Do(context.Background(), cfg, func(ctx context.Context, n int) error {
		attempt = n
		if n < 3 {
			// A Transient error is retryable by the default predicate.
			return errorfamily.NewTransient("example.transient", "service unavailable")
		}

		return nil
	})

	fmt.Println("attempt:", attempt)
	fmt.Println("error:", err)
	// Output:
	// attempt: 3
	// error: <nil>
}

func ExampleDo_customIsRetryable() {
	sentinel := errors.New("service overloaded")

	cfg := retry.DefaultConfig()
	cfg.MaxAttempts = 4
	cfg.InitialDelay = time.Millisecond
	// Retry only our own sentinel; other errors (even Transient ones) are not retried.
	cfg.IsRetryable = func(err error) bool {
		return errors.Is(err, sentinel)
	}

	var attempt int

	err := retry.Do(context.Background(), cfg, func(ctx context.Context, n int) error {
		attempt = n
		if n < 2 {
			return sentinel
		}

		return nil
	})

	fmt.Println("attempt:", attempt)
	fmt.Println("error:", err)
	// Output:
	// attempt: 2
	// error: <nil>
}

// ExampleDo_delayFunc honors a server-provided delay (e.g. an HTTP
// "Retry-After" header carried by the attempt's error) instead of the
// computed exponential backoff.
func ExampleDo_delayFunc() {
	cfg := retry.DefaultConfig()
	cfg.MaxAttempts = 2
	cfg.InitialDelay = time.Millisecond
	cfg.MaxDelay = 5 * time.Millisecond
	cfg.DelayFunc = func(attempt int, err error) time.Duration {
		_ = err // in practice: parse Retry-After out of err here

		return 2 * time.Millisecond // return 0 to fall back to exponential backoff
	}

	var delays []time.Duration

	cfg.OnRetry = func(attempt int, delay time.Duration, err error) {
		delays = append(delays, delay)
	}

	err := retry.Do(context.Background(), cfg, func(ctx context.Context, n int) error {
		return errorfamily.NewTransient("example.rate_limited", "too many requests")
	})

	fmt.Println("delays:", delays)
	fmt.Println("error:", err)
	// Output:
	// delays: [2ms]
	// error: [infrastructure:example.rate_limited] all retry attempts failed: [infrastructure:retry.exhausted] all retry attempts failed: [transient:example.rate_limited] too many requests
}

// ExampleDo_withOptions customizes one call through the options tail: the
// Config itself is never modified, so callers sharing it are unaffected.
// WithJitter(JitterNone) makes the backoff the pure capped exponential, so
// the observed delays are deterministic.
func ExampleDo_withOptions() {
	cfg := retry.DefaultConfig()
	cfg.InitialDelay = time.Millisecond
	cfg.MaxDelay = 4 * time.Millisecond

	var retried []string

	err := retry.Do(
		context.Background(),
		cfg,
		func(ctx context.Context, n int) error {
			return errorfamily.NewTransient("example.transient", "still failing")
		},
		retry.WithOnRetry(func(attempt int, delay time.Duration, err error) {
			retried = append(retried, fmt.Sprintf("%d:%v", attempt, delay))
		}),
		retry.WithJitter(retry.JitterNone),
	)

	fmt.Println("retried:", retried)
	fmt.Println("exhausted:", errors.Is(err, retry.ErrExhausted))
	// Output:
	// retried: [1:1ms 2:2ms]
	// exhausted: true
}

// ExampleWithJitter_additive shows the default additive strategy (the zero
// value, byte-identical to omitting WithJitter): the delay for each attempt
// is the capped exponential plus a random 0-50% on top. A seeded random
// source makes the output reproducible for the example while keeping the
// jitter behavior real.
func ExampleWithJitter_additive() {
	cfg := retry.DefaultConfig()
	cfg.InitialDelay = time.Millisecond
	cfg.MaxDelay = 4 * time.Millisecond

	err := retry.Do(
		context.Background(),
		cfg,
		func(context.Context, int) error {
			return errorfamily.NewTransient("example.transient", "still failing")
		},
		retry.WithJitter(retry.JitterAdditive),
		retry.WithRandomSource(rand.NewPCG(1, 2)),
		retry.WithOnRetry(func(attempt int, delay time.Duration, _ error) {
			fmt.Printf("attempt %d retried after %v\n", attempt, delay)
		}),
	)

	fmt.Println("exhausted:", errors.Is(err, retry.ErrExhausted))
	// Output:
	// attempt 1 retried after 1.384686ms
	// attempt 2 retried after 2.616436ms
	// exhausted: true
}

// ExampleWithJitter_none shows the deterministic strategy: pure capped
// exponential backoff with no randomness, for tests and callers that need
// reproducible timing.
func ExampleWithJitter_none() {
	cfg := retry.DefaultConfig()
	cfg.InitialDelay = time.Millisecond
	cfg.MaxDelay = 4 * time.Millisecond

	err := retry.Do(
		context.Background(),
		cfg,
		func(context.Context, int) error {
			return errorfamily.NewTransient("example.transient", "still failing")
		},
		retry.WithJitter(retry.JitterNone),
		retry.WithOnRetry(func(attempt int, delay time.Duration, _ error) {
			fmt.Printf("attempt %d retried after %v\n", attempt, delay)
		}),
	)

	fmt.Println("exhausted:", errors.Is(err, retry.ErrExhausted))
	// Output:
	// attempt 1 retried after 1ms
	// attempt 2 retried after 2ms
	// exhausted: true
}

// ExampleFromPolicy converts an error-family retry policy — the advisory
// defaults for Transient errors — into a Config.
func ExampleFromPolicy() {
	policy := errorfamily.Transient.RetryPolicy()

	cfg := retry.FromPolicy(policy)
	cfg.InitialDelay = time.Millisecond // shrunk so the example runs instantly
	cfg.MaxDelay = 2 * time.Millisecond

	var attempt int

	err := retry.Do(context.Background(), cfg, func(ctx context.Context, n int) error {
		attempt = n

		return errorfamily.NewTransient("example.transient", "still down")
	})

	fmt.Println("policy attempts:", policy.MaxAttempts)
	fmt.Println("ran attempts:", attempt)
	fmt.Println("exhausted:", errors.Is(err, retry.ErrExhausted))
	// Output:
	// policy attempts: 3
	// ran attempts: 3
	// exhausted: true
}

// ExampleDoWithValue retries a call that produces a value: the successful
// attempt's result comes straight back, and any failure yields the zero
// value with the same error [Do] would produce.
func ExampleDoWithValue() {
	cfg := retry.DefaultConfig()
	cfg.MaxAttempts = 3
	cfg.InitialDelay = time.Millisecond

	user, err := retry.DoWithValue(context.Background(), cfg, func(ctx context.Context, attempt int) (string, error) {
		if attempt < 3 {
			// A Transient error is retryable by the default predicate.
			return "", errorfamily.NewTransient("example.transient", "lookup failed")
		}

		return "ada", nil
	})

	fmt.Println("user:", user)
	fmt.Println("error:", err)
	// Output:
	// user: ada
	// error: <nil>
}

func ExampleBackoff() {
	// Backoff rejects attempts below 1 with a Rejection-family error
	// before any delay math runs.
	_, err := retry.Backoff(retry.DefaultConfig(), 0)
	fmt.Println(err)
	// Output: [rejection:retry.invalid_attempt] attempt must be >= 1, got 0
}

func ExampleComputeDelay() {
	// The hard cap holds exactly: once the exponential delay reaches
	// MaxDelay, the result is MaxDelay — never above it, jitter included.
	initial := 2 * time.Millisecond

	delay, err := retry.ComputeDelay(initial, initial, 2.0, 10) // 2ms * 2^9 >> 2ms
	if err != nil {
		fmt.Println("unexpected error:", err)

		return
	}

	fmt.Println("delay:", delay)
	// Output: delay: 2ms
}
