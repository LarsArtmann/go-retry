package retry_test

import (
	"context"
	"math"
	"testing"
	"time"

	errorfamily "github.com/larsartmann/go-error-family"
	retry "github.com/larsartmann/go-retry"
)

func TestBackoff_RespectsMaxDelay(t *testing.T) {
	t.Parallel()

	cfg := retry.Config{
		MaxAttempts:  3,
		InitialDelay: 100 * time.Millisecond,
		MaxDelay:     200 * time.Millisecond,
		Multiplier:   10.0,
	}

	delay, err := retry.Backoff(cfg, 5) // attempt 5 would be 100ms * 10^4 = huge
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if delay > 200*time.Millisecond { // cap is strict, jitter included
		t.Fatalf("expected delay <= 200ms (capped), got %v", delay)
	}
}

func TestBackoff_InvalidAttemptReturnsError(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		attempt int
	}{
		{name: "zero", attempt: 0},
		{name: "negative", attempt: -1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			cfg := retry.Config{
				MaxAttempts:  3,
				InitialDelay: 10 * time.Millisecond,
				MaxDelay:     1 * time.Second,
				Multiplier:   2.0,
			}

			_, err := retry.Backoff(cfg, tt.attempt)

			if errorfamily.Classify(err) != errorfamily.Rejection {
				t.Fatalf("expected Rejection for attempt %d, got %v (family: %s)",
					tt.attempt, err, errorfamily.Classify(err))
			}
		})
	}
}

// TestComputeDelay_NeverExceedsMaxDelay pins the documented contract that the
// returned delay — jitter included — never exceeds maxDelay. The cap used to be
// applied before jitter was added, letting sampled delays reach 1.5× maxDelay
// (observed: ~300ms against a declared 200ms cap). Sampling attempt 10 forces
// the exponential term far past the cap so every sample exercises the
// cap-then-jitter path.
func TestComputeDelay_NeverExceedsMaxDelay(t *testing.T) {
	t.Parallel()

	const (
		initial  = 100 * time.Millisecond
		maxDelay = 200 * time.Millisecond
	)

	for sample := range 20000 {
		delay, err := retry.ComputeDelay(initial, maxDelay, 2.0, 10)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if delay > maxDelay {
			t.Fatalf("delay %v exceeds MaxDelay cap %v (sample %d)", delay, maxDelay, sample)
		}
	}
}

func TestComputeDelay_InvalidAttemptReturnsError(t *testing.T) {
	t.Parallel()

	_, err := retry.ComputeDelay(10*time.Millisecond, 1*time.Second, 2.0, 0)

	if errorfamily.Classify(err) != errorfamily.Rejection {
		t.Fatalf("expected Rejection for attempt 0, got %v (family: %s)",
			err, errorfamily.Classify(err))
	}
}

// TestComputeDelay_NeverPanicsOnExtremeInputs guards against the three
// reproduced Int64N panics (B1: omitted MaxDelay, B2: sub-2ns delay,
// B3: math.Pow overflow). A retry loop sits on the failure path, so no input
// combination may crash the process. Each case must return a non-negative
// duration without panicking.
func TestComputeDelay_NeverPanicsOnExtremeInputs(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		initial    time.Duration
		maxDelay   time.Duration
		multiplier float64
		attempt    int
	}{
		{"B1 omitted maxDelay", 100 * time.Millisecond, 0, 2.0, 1},
		{"B2 sub-2ns delay", 1, 5 * time.Second, 2.0, 1},
		{"B3 default config overflow at 38", 100 * time.Millisecond, 5 * time.Second, 2.0, 38},
		{"B3 large multiplier fast overflow", time.Millisecond, 5 * time.Second, 10.0, 15},
		{"B3 attempt 1000", 100 * time.Millisecond, 5 * time.Second, 2.0, 1000},
		{"zero initial", 0, 5 * time.Second, 2.0, 5},
		{"maxDelay below initial", time.Second, time.Millisecond, 2.0, 5},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			delay, err := retry.ComputeDelay(tt.initial, tt.maxDelay, tt.multiplier, tt.attempt)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if delay < 0 {
				t.Fatalf("delay must never be negative, got %v", delay)
			}
			// The effective cap is maxDelay when set, else initial (B1 path).
			effectiveCap := tt.maxDelay
			if effectiveCap <= 0 {
				effectiveCap = tt.initial
			}
			// The cap applies after jitter, so the delay never exceeds it.
			if effectiveCap > 0 && delay > effectiveCap {
				t.Fatalf("delay %v exceeds cap %v", delay, effectiveCap)
			}
		})
	}
}

// TestComputeDelay_NeverPanicsAcrossMatrix sweeps a broad input domain to prove
// computeDelay cannot panic or return a negative duration for any reachable
// combination. Statement coverage could not catch B1/B2/B3 because the
// panicking lines were already exercised with benign inputs; this property
// test covers the input domain instead.
func TestComputeDelay_NeverPanicsAcrossMatrix(t *testing.T) {
	t.Parallel()

	initials := []time.Duration{0, 1, 2, time.Millisecond, 100 * time.Millisecond, time.Second}
	maxDelays := []time.Duration{0, 1, time.Millisecond, 5 * time.Second}
	multipliers := []float64{0.5, 1.0, 1.5, 2.0, 10.0}
	attempts := []int{1, 2, 5, 38, 50, 100, 1000}

	for _, initial := range initials {
		for _, maxDelay := range maxDelays {
			for _, multiplier := range multipliers {
				for _, attempt := range attempts {
					delay, err := retry.ComputeDelay(initial, maxDelay, multiplier, attempt)
					if err != nil {
						t.Fatalf("unexpected error for initial=%v maxDelay=%v mult=%v attempt=%d: %v",
							initial, maxDelay, multiplier, attempt, err)
					}

					if delay < 0 {
						t.Fatalf("negative delay for initial=%v maxDelay=%v mult=%v attempt=%d: %v",
							initial, maxDelay, multiplier, attempt, delay)
					}
				}
			}
		}
	}
}

// TestComputeDelay_SaturatesNearMaxInt64 covers the overflow-saturation path:
// when the capped delay is near math.MaxInt64, adding jitter must saturate to
// math.MaxInt64 rather than wrapping negative. No panic, never exceeds MaxInt64.
func TestComputeDelay_SaturatesNearMaxInt64(t *testing.T) {
	t.Parallel()

	const nearMax = time.Duration(math.MaxInt64)

	for range 100 {
		delay, err := retry.ComputeDelay(nearMax, nearMax, 2.0, 1)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if delay < 0 {
			t.Fatalf("delay must never be negative near MaxInt64, got %v", delay)
		}

		if delay > nearMax {
			t.Fatalf("delay must not exceed MaxInt64, got %v", delay)
		}
	}
}

func TestBackoff_IncreasesExponentially(t *testing.T) {
	t.Parallel()

	cfg := retry.Config{
		MaxAttempts:  5,
		InitialDelay: 10 * time.Millisecond,
		MaxDelay:     1 * time.Hour, // effectively uncapped
		Multiplier:   2.0,
	}

	// JitterNone makes delays deterministic, so the exponential formula is
	// verified against real computed delays through the public API (no more
	// re-deriving the formula inside the test).
	var delays []time.Duration

	retry.Do(context.Background(), cfg, func(_ context.Context, _ int) error {
		return errorfamily.NewTransient("test.transient", "fail")
	}, retry.WithJitter(retry.JitterNone), retry.WithOnRetry(func(_ int, d time.Duration, _ error) {
		delays = append(delays, d)
	}))

	// Four sleeps between five attempts: 10ms, 20ms, 40ms, 80ms exactly.
	want := []time.Duration{
		10 * time.Millisecond,
		20 * time.Millisecond,
		40 * time.Millisecond,
		80 * time.Millisecond,
	}
	if len(delays) != len(want) {
		t.Fatalf("got %d delays (%v), want %v", len(delays), delays, want)
	}

	for i := range want {
		if delays[i] != want[i] {
			t.Fatalf("delay[%d] = %s, want exactly %s", i, delays[i], want[i])
		}
	}
}

func BenchmarkComputeDelay(b *testing.B) {
	const (
		initial    = 100 * time.Millisecond
		maxDelay   = 5 * time.Second
		multiplier = 2.0
		attempt    = 5
	)

	for b.Loop() { // b.Loop auto-resets the timer and reports allocations
		_, _ = retry.ComputeDelay(initial, maxDelay, multiplier, attempt)
	}
}
