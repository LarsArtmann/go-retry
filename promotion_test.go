package retry_test

import (
	"context"
	"errors"
	"testing"

	errorfamily "github.com/larsartmann/go-error-family"
	retry "github.com/larsartmann/go-retry"
)

func TestDo_ExhaustedSurfacesLastAttemptCodeOutermost(t *testing.T) {
	t.Parallel()

	transient := errorfamily.NewTransient("test.rate_limited", "rate limited by provider")

	err := retry.Do(
		context.Background(),
		fastConfig(),
		func(_ context.Context, _ int) error {
			return transient
		},
	)

	if code := errorfamily.Code(err); code != "test.rate_limited" {
		t.Fatalf("expected the last attempt's code %q outermost, got %q", "test.rate_limited", code)
	}

	if family := errorfamily.Classify(err); family != errorfamily.Infrastructure {
		t.Fatalf("exhaustion must stay Infrastructure for fail-closed nesting, got %s", family)
	}

	if !errors.Is(err, retry.ErrExhausted) {
		t.Fatalf("expected ErrExhausted to stay answerable, got %v", err)
	}

	if !errors.Is(err, transient) {
		t.Fatalf("expected the last attempt error to stay reachable, got %v", err)
	}
}

func TestDo_ExhaustedSurfacesCustomCodedError(t *testing.T) {
	t.Parallel()

	err := retry.Do(
		context.Background(),
		fastConfig(),
		func(_ context.Context, _ int) error {
			return quotaError{}
		},
	)

	if code := errorfamily.Code(err); code != "test.quota_exceeded" {
		t.Fatalf("expected any Coded error's code %q outermost, got %q", "test.quota_exceeded", code)
	}

	if _, ok := errors.AsType[quotaError](err); !ok {
		t.Fatalf("expected errors.AsType to reach the typed cause, got %v", err)
	}

	if !errors.Is(err, retry.ErrExhausted) {
		t.Fatalf("expected ErrExhausted to stay answerable, got %v", err)
	}
}

func TestDo_ExhaustedWithUncodedErrorKeepsRetryCodeOutermost(t *testing.T) {
	t.Parallel()

	plain := errors.New("plain uncoded failure")

	err := retry.Do(
		context.Background(),
		fastConfig(),
		func(_ context.Context, _ int) error {
			return plain
		},
	)

	if code := errorfamily.Code(err); code != "retry.exhausted" {
		t.Fatalf("expected %q outermost for an uncoded last error, got %q", "retry.exhausted", code)
	}

	if !errors.Is(err, retry.ErrExhausted) {
		t.Fatalf("expected ErrExhausted, got %v", err)
	}

	if !errors.Is(err, plain) {
		t.Fatalf("expected the last attempt error to stay reachable, got %v", err)
	}
}

func TestDo_ContextEndSurfacesLastAttemptCode(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		setup    func() (context.Context, context.CancelFunc)
		sentinel error
		ctxErr   error
	}{
		{
			name:     "cancel",
			setup:    contextCanceledDuringBackoff,
			sentinel: retry.ErrCanceled,
			ctxErr:   context.Canceled,
		},
		{
			name:     "deadline",
			setup:    contextDeadlineDuringBackoff,
			sentinel: retry.ErrDeadlineExceeded,
			ctxErr:   context.DeadlineExceeded,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			ctx, cancel := tt.setup()
			defer cancel()

			transient := errorfamily.NewTransient("test.rate_limited", "fail")

			err := runAlwaysFailing(ctx, longBackoffConfig(), transient)

			if code := errorfamily.Code(err); code != "test.rate_limited" {
				t.Fatalf("expected the last attempt's code %q outermost, got %q", "test.rate_limited", code)
			}

			if family := errorfamily.Classify(err); family != errorfamily.Infrastructure {
				t.Fatalf("context endings must stay Infrastructure for fail-closed nesting, got %s", family)
			}

			if !errors.Is(err, tt.sentinel) {
				t.Fatalf("expected %v to stay answerable, got %v", tt.sentinel, err)
			}

			if !errors.Is(err, tt.ctxErr) {
				t.Fatalf("expected %v to stay reachable, got %v", tt.ctxErr, err)
			}

			if !errors.Is(err, transient) {
				t.Fatalf("expected the last attempt error to stay reachable, got %v", err)
			}
		})
	}
}

// quotaError is a plain error type carrying an error-family code without
// being an errorfamily.Error, proving that code promotion honors any Coded
// implementation and that errors.AsType still reaches the typed cause.
type quotaError struct{}

func (quotaError) Error() string { return "provider quota exceeded" }

func (quotaError) ErrorCode() string { return "test.quota_exceeded" }
