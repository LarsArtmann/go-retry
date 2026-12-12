package retry

import (
	"context"
	"errors"
	"fmt"
	"time"

	errorfamily "github.com/larsartmann/go-error-family"
)

const (
	codeExhausted = "retry.exhausted"
	msgExhausted  = "all retry attempts failed"

	codeCanceled = "retry.canceled"
	msgCanceled  = "retry canceled during backoff delay"

	codeDeadline = "retry.deadline"
	msgDeadline  = "retry deadline exceeded during backoff delay"
)

// ErrExhausted is returned by [Do] when all retry attempts have failed.
// It is classified as Infrastructure because retry exhaustion typically
// indicates a downstream system problem.
//
// The returned error also unwraps to the last attempt's error, so
// errors.Is and errors.AsType reach the original cause without manual
// unwrapping:
//
//	if errors.Is(err, ErrExhausted) && errors.Is(err, errQuotaExceeded) { ... }
//
// When the last attempt error carries an error-family code, that code is
// surfaced outermost: errorfamily.Code(err) answers with the last attempt's
// code (e.g. "provider.rate_limited") instead of "retry.exhausted", so
// code-switching alerting and routing work without digging through the
// chain. ErrExhausted itself stays answerable via errors.Is.
//
// Nesting is fail-closed: ErrExhausted is Infrastructure, and the default
// IsRetryable predicate retries only Transient errors, so an outer retry
// loop treats an inner loop's exhaustion as terminal rather than
// multiplying attempts.
var ErrExhausted error = errorfamily.NewInfrastructure(
	codeExhausted,
	msgExhausted,
)

// ErrCanceled is returned by [Do] when the context is canceled during
// a retry delay. Errors matching it also unwrap to [context.Canceled],
// and the last attempt error remains in the chain. When that last attempt
// error carries an error-family code, errorfamily.Code surfaces it
// outermost instead of the retry bookkeeping code (see [ErrExhausted]).
var ErrCanceled error = errorfamily.NewInfrastructure(
	codeCanceled,
	msgCanceled,
)

// ErrDeadlineExceeded is returned by [Do] when the context deadline is
// exceeded during a retry delay. Errors matching it also unwrap to
// [context.DeadlineExceeded], and the last attempt error remains in the
// chain. When that last attempt error carries an error-family code,
// errorfamily.Code surfaces it outermost instead of the retry bookkeeping
// code (see [ErrExhausted]). The distinction from [ErrCanceled] matters
// operationally: a deadline means the operation was too slow, a cancel
// means the caller shut down — the two are debugged differently.
var ErrDeadlineExceeded error = errorfamily.NewInfrastructure(
	codeDeadline,
	msgDeadline,
)

// AttemptFunc is the function retried by [Do]. The attempt argument
// starts at 1 (the first attempt) and increments with each retry.
type AttemptFunc func(ctx context.Context, attempt int) error

// Do executes fn with retry logic according to config. It calls fn at
// most config.MaxAttempts times, sleeping with exponential backoff + jitter
// between attempts. If fn returns nil, Do returns nil immediately.
//
// If config.IsRetryable returns false for an error, that error is returned
// immediately without further attempts.
//
// If the context is canceled during a backoff delay, Do returns an error
// wrapping [ErrCanceled] that also unwraps to [context.Canceled]. If the
// context deadline is exceeded instead, the returned error wraps
// [ErrDeadlineExceeded] and unwraps to [context.DeadlineExceeded]. In both
// cases the last attempt error stays in the chain.
//
// If all attempts fail, Do calls config.OnExhausted (if set) and returns
// an error wrapping [ErrExhausted] with the last error as its cause, so
// errors.Is and errors.AsType reach the final attempt's error. When that
// final error carries an error-family code, errorfamily.Code reports the
// code outermost; the retry sentinel stays answerable via errors.Is
// (see [ErrExhausted]).
//
// The optional opts tail overrides Config fields for this call only — the
// passed Config is not modified. See [Option].
func Do(ctx context.Context, config Config, fn AttemptFunc, opts ...Option) error {
	applyOptions(&config, opts)

	if err := config.Validate(); err != nil {
		return err
	}

	isRetryable := config.IsRetryable
	if isRetryable == nil {
		isRetryable = errorfamily.IsRetryable
	}

	var err error

	for attempt := 1; attempt <= config.MaxAttempts; attempt++ {
		err = fn(ctx, attempt)
		if err == nil {
			return nil
		}

		if !isRetryable(err) {
			return err
		}

		if attempt == config.MaxAttempts {
			break
		}

		if waitErr := awaitBackoff(ctx, config, attempt, err); waitErr != nil {
			return waitErr
		}
	}

	if config.OnExhausted != nil {
		config.OnExhausted(config.MaxAttempts, err)
	}

	terminal := errorfamily.WrapInfrastructure(ErrExhausted, codeExhausted,
		msgExhausted).WithCause(err)

	return promoteLastAttemptCode(terminal, err, msgExhausted)
}

// ResultFunc is the function retried by [DoWithValue]. The attempt
// argument starts at 1 (the first attempt) and increments with each
// retry. The result is only meaningful when the error is nil.
type ResultFunc[T any] func(ctx context.Context, attempt int) (T, error)

// DoWithValue executes fn with the same retry semantics as [Do] and
// returns fn's result alongside the error. Use it whenever the retried
// call produces a value — it removes the closure-plus-variable dance
// callers otherwise write around [Do] to smuggle the result out.
//
// On success the value from the successful attempt is returned with a nil
// error. On any failure (non-retryable error, exhaustion, or a context
// end during backoff) the zero T is returned with the same error [Do]
// would produce.
//
// Like [Do], DoWithValue accepts an optional opts tail that overrides
// Config fields for this call only. See [Option].
func DoWithValue[T any](ctx context.Context, config Config, fn ResultFunc[T], opts ...Option) (T, error) {
	var zero T

	var out T

	err := Do(ctx, config, func(ctx context.Context, attempt int) error {
		v, attemptErr := fn(ctx, attempt)
		if attemptErr == nil {
			out = v
		}

		return attemptErr
	}, opts...)
	if err != nil {
		return zero, err
	}

	return out, nil
}

// awaitBackoff sleeps for the next backoff delay, notifying config.OnRetry
// before sleeping. It returns nil once the delay has elapsed, or the terminal
// context error ([ErrDeadlineExceeded] or [ErrCanceled], see [contextEnded])
// if the context ends first.
func awaitBackoff(ctx context.Context, config Config, attempt int, lastErr error) error {
	delay := nextDelay(config, attempt, lastErr)

	if config.OnRetry != nil {
		config.OnRetry(attempt, delay, lastErr)
	}

	timer := time.NewTimer(delay)

	select {
	case <-timer.C:
		timer.Stop()

		return nil
	case <-ctx.Done():
		timer.Stop()

		return contextEnded(ctx, lastErr)
	}
}

// nextDelay computes the delay before the next attempt: exponential backoff
// with the configured jitter strategy, unless config.DelayFunc returns a
// positive override (e.g. a server-provided Retry-After). A DelayFunc return
// of 0 keeps the computed backoff.
func nextDelay(config Config, attempt int, err error) time.Duration {
	delay := computeDelay(config.InitialDelay, config.MaxDelay, config.Multiplier, attempt,
		config.jitterStrategy, config.randSource)

	if config.DelayFunc != nil {
		if d := config.DelayFunc(attempt, err); d > 0 {
			delay = d
		}
	}

	return delay
}

// contextEnded classifies why the context ended — deadline exceeded or
// explicit cancel — and builds the matching terminal error. The cause chain
// carries both the context error and the last attempt error (Go 1.20 multi-%w),
// so errors.Is reaches either one without losing the other. A coded last
// attempt error gets its code surfaced outermost via [promoteLastAttemptCode].
func contextEnded(ctx context.Context, lastErr error) error {
	chain := fmt.Errorf("%w; last attempt: %w", ctx.Err(), lastErr)

	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		terminal := errorfamily.WrapInfrastructure(ErrDeadlineExceeded, codeDeadline,
			msgDeadline).WithCause(chain)

		return promoteLastAttemptCode(terminal, lastErr, msgDeadline)
	}

	terminal := errorfamily.WrapInfrastructure(ErrCanceled, codeCanceled,
		msgCanceled).WithCause(chain)

	return promoteLastAttemptCode(terminal, lastErr, msgCanceled)
}

// promoteLastAttemptCode wraps terminal in an outermost Infrastructure layer
// that adopts lastErr's error-family code, so errorfamily.Code answers with
// the operationally relevant code of the final attempt (e.g. a provider
// quota code) instead of the retry bookkeeping code. The wrapped terminal
// keeps the retry sentinel answerable (errors.Is still matches
// [ErrExhausted], [ErrCanceled], or [ErrDeadlineExceeded]) and the last
// attempt error stays reachable through the chain. The outer family stays
// Infrastructure, preserving fail-closed nesting: an outer retry loop must
// never treat an inner loop's terminal error as retryable, whatever the
// inner attempts failed with. A lastErr carrying no code returns terminal
// unchanged.
func promoteLastAttemptCode(terminal, lastErr error, msg string) error {
	code := errorfamily.Code(lastErr)
	if code == "" {
		return terminal
	}

	return errorfamily.WrapInfrastructure(terminal, code, msg)
}
