package retry

import (
	"fmt"
	"math"
	"math/rand/v2"
	"time"

	errorfamily "github.com/larsartmann/go-error-family"
)

// Backoff calculates the delay before the next attempt using exponential
// backoff with additive jitter. The delay for attempt n is:
//
//	min(InitialDelay * Multiplier^(n-1) + jitter, MaxDelay)
//
// where jitter is a random value of up to 50% of the capped exponential
// delay. The cap applies to the jittered sum, so the returned value never
// exceeds MaxDelay. Exported so callers can preview or log the planned delay
// without executing the retry loop. Backoff always previews the additive
// default; a [WithJitter] strategy applies to the retry loop itself, not to
// this preview. See [ComputeDelay] for the raw-parameter variant.
//
// attempt must be >= 1; passing a lower value returns a Rejection error.
func Backoff(config Config, attempt int) (time.Duration, error) {
	return ComputeDelay(config.InitialDelay, config.MaxDelay, config.Multiplier, attempt)
}

// ComputeDelay calculates the exponential backoff delay with jitter from raw
// parameters, without requiring a [Config]. The delay for attempt n is:
//
//	min(initial * multiplier^(n-1) + jitter, maxDelay)
//
// where jitter is a random value of up to 50% of the capped exponential
// delay. The cap applies to the jittered sum, so the returned value never
// exceeds maxDelay. ComputeDelay always applies the additive default; a
// [WithJitter] strategy applies to the retry loop itself, not to this
// preview. attempt must be >= 1; passing a lower value returns a Rejection
// error. See [Backoff] for the Config-based variant.
func ComputeDelay(initial, maxDelay time.Duration, multiplier float64, attempt int) (time.Duration, error) {
	if attempt < 1 {
		return 0, errorfamily.NewRejection(
			"retry.invalid_attempt",
			fmt.Sprintf("attempt must be >= 1, got %d", attempt),
		)
	}

	return computeDelay(initial, maxDelay, multiplier, attempt, JitterAdditive, nil), nil
}

// computeDelay is the trusted internal computation. It is hardened so that no
// combination of inputs can panic: a retry loop sits on the failure path, so a
// panic here converts a recoverable downstream blip into a process crash.
// Callers must guarantee attempt >= 1; no attempt validation is performed.
// An unknown strategy falls back to the additive default rather than
// panicking.
func computeDelay(
	initial, maxDelay time.Duration,
	multiplier float64,
	attempt int,
	strategy JitterStrategy,
	src rand.Source,
) time.Duration {
	if initial <= 0 {
		return 0
	}
	// B1: treat an unset cap as "no growth beyond initial" so a missing
	// MaxDelay can never collapse the delay to zero.
	if maxDelay <= 0 {
		maxDelay = initial
	}

	scaled := float64(initial) * math.Pow(multiplier, float64(attempt-1))

	// B3: compare in float space before converting, so an out-of-range value
	// saturates to maxDelay instead of wrapping to INT64_MIN.
	var delay time.Duration
	if scaled >= float64(maxDelay) || math.IsInf(scaled, 1) || math.IsNaN(scaled) {
		delay = maxDelay
	} else {
		delay = min(time.Duration(scaled), maxDelay)
	}

	if delay <= 0 {
		return 0
	}

	if strategy == JitterNone {
		return delay
	}

	// B2: a delay under 2ns has no room for jitter (half == 0); return as-is
	// rather than calling Int64N(0), which panics.
	half := int64(delay) / 2
	if half <= 0 {
		return delay
	}

	// Jitter is added to the capped exponential delay and the sum is capped
	// again: capping before jitter would let real sleeps reach 1.5x MaxDelay
	// while the docs promise a hard cap.
	jitter := time.Duration(jitterValue(half, src))

	delayed := delay + jitter
	if delayed < delay || delayed > maxDelay {
		// Overflow wrap or cap exceeded: saturate at the cap.
		return maxDelay
	}

	return delayed
}

// jitterValue draws one uniform value in [0, half) from the given source,
// falling back to the goroutine-safe package-global generator when src is
// nil. Kept separate so the jitter cap math above stays readable.
func jitterValue(half int64, src rand.Source) int64 {
	if src == nil {
		return rand.Int64N(half) //nolint:gosec // jitter divisor; weak rand fine
	}

	return rand.New(src).Int64N(half) //nolint:gosec // jitter divisor; weak rand fine
}
