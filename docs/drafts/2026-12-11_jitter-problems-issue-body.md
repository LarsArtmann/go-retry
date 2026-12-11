## Problem

Checked whether a first-party consumer could replace its hand-rolled retry pacing with go-retry. It could not, and the reasons are three gaps in the jitter code. All at v0.9.0 (`b392900`; `retry.go` and `options.go` are byte-identical at `e8347d1`), measured through the public API with 20,000 samples per row.

### 1. Jitter collapses onto `MaxDelay`

`computeDelay` draws jitter on top of the already-capped delay and caps the sum again (`retry.go:344`, `retry.go:352-358`):

```go
half := int64(delay) / 2
...
jitter := time.Duration(jitterValue(half, src))

delayed := delay + jitter
if delayed < delay || delayed > maxDelay {
	// Overflow wrap or cap exceeded: saturate at the cap.
	return maxDelay
}
```

Once the exponential term reaches `MaxDelay` every sample saturates, so the draw is discarded. `ComputeDelay` with the `DefaultConfig()` values (100ms, x2, 5s cap):

```console
attempt  6 base  3.2s min 3.200041877s mean 4.000261893s max 4.799958763s  exactly MaxDelay   0.00%  distinct values 20000
attempt  7 base     5s min        5s mean        5s max        5s  exactly MaxDelay 100.00%  distinct values 1
attempt 10 base     5s min        5s mean        5s max        5s  exactly MaxDelay 100.00%  distinct values 1
```

The mass starts below the cap: for `base` between `2/3 * MaxDelay` and `MaxDelay`, `P(result == MaxDelay) = 3 - 2 * MaxDelay / base` (measured 50.20% at base 4s against a 5s cap). The long waits, the ones where lockstep hurts most, are the deterministic ones.

`ExampleComputeDelay` (`retry_test.go:2584`) already depends on it: "once the exponential delay reaches MaxDelay, the result is MaxDelay". The documented range `[base, min(base * 1.5, MaxDelay)]` (`docs/engineering-notes.md:94`) is true and hides it: at `base == MaxDelay` it is a single point.

### 2. `DelayFunc` overrides get no jitter

`nextDelay` computes the jittered backoff and then replaces it wholesale (`retry.go:208-216`):

```go
delay := computeDelay(config.InitialDelay, config.MaxDelay, config.Multiplier, attempt,
	config.jitterStrategy, config.randSource)

if config.DelayFunc != nil {
	if d := config.DelayFunc(attempt, err); d > 0 {
		delay = d
	}
}
```

Every rate-limited caller receives the same `Retry-After`, so a server delay is the one most likely to put a fleet in lockstep, and it is the one delay that is never jittered. Measured through `Do` with a canceled context, so `OnRetry` reports without sleeping: with `DelayFunc` returning 2s, `OnRetry` received 2s in all 20,000 runs (1 distinct value). Without the override: 19,995 distinct values in [100ms, 150ms).

### 3. Additive only: `base` is a floor and the mean is `1.25 * base`

`JitterAdditive` draws `U[0, base/2)` on top (`options.go:58`). Waits never fall below `base` and average `1.25 * base` (measured 125.00ms, 249.94ms, 500.01ms, 1.0005s). Nothing expresses "around X": no equal jitter (`base/2 + U[0, base/2)`), no full jitter (`U[0, base)`), no symmetric fraction.

The consumer case that raised all three: a recovery loop paces with the delay the provider sent and spreads every wait ±20% around it. That is a 9-line private helper today; go-retry cannot host it. `ROADMAP.md` holds `Full`/`Equal`/`Decorrelated` as follow-ups, "Revisit when a consumer asks" (2026-09-16). A consumer asks.

Side effect: `Backoff` and `ComputeDelay` always preview `JitterAdditive` with the global source (`retry.go:275`, `retry.go:298`). A `JitterNone` loop has no preview, and neither function is usable in an exact assertion.

## Ask

- [ ] **Ship `JitterEqual` (`U[base/2, base]`) and `JitterFull` (`U[0, base]`)**, the ROADMAP constants. Both are bounded by the cap by construction and never degenerate. Leave `JitterAdditive` byte-identical and document that it turns deterministic once `base` reaches `MaxDelay`.
- [ ] Apply the strategy to `DelayFunc` results too, so a server delay is the base and not the final value. Additive jitter only lengthens a wait, so `Retry-After` stays respected; callers who need the exact value pass `WithJitter(JitterNone)`. This changes behavior for existing `DelayFunc` users and needs a changelog entry.
- [ ] Add a symmetric strategy (`JitterSymmetric`, ±fraction) for the pacing described above.
- [ ] Let previews take the strategy and the source, for example `ComputeDelayWith(initial, maxDelay, multiplier, attempt, strategy, src)`.

## To verify

- `ComputeDelay` at attempt 7 under `JitterEqual`: more than 1 distinct value over 20,000 samples, never above `MaxDelay`.
- `Do` with `DelayFunc` returning 2s: `OnRetry` delays spread with the default strategy and are exactly 2s with `WithJitter(JitterNone)`.
- `TestComputeDelay_NeverExceedsMaxDelay` unchanged. `ExampleComputeDelay` keeps its output while `JitterAdditive` stays as is.

💘 Generated with Crush
