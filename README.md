# go-retry

[![CI](https://github.com/LarsArtmann/go-retry/actions/workflows/ci.yml/badge.svg)](https://github.com/LarsArtmann/go-retry/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/larsartmann/go-retry.svg)](https://pkg.go.dev/github.com/larsartmann/go-retry)
[![Latest release](https://img.shields.io/github/v/tag/LarsArtmann/go-retry?label=release&sort=semver)](https://github.com/LarsArtmann/go-retry/releases)

> A dependency-light Go retry loop with exponential backoff and jitter, built on
> [`go-error-family`](https://github.com/larsartmann/go-error-family).

## Why

Most retry libraries either pull in a heavy framework or reinvent error
classification. `go-retry` is the small core: a retry loop, exponential backoff
with additive jitter, and a pluggable retryable predicate — nothing more. It
intentionally has **no CQRS message types and no OpenTelemetry SDK dependency**
(`doc.go`), so CLIs, batch jobs, and simple services can retry an operation
without importing an entire platform. For the CQRS-wrapped variant (message
adapter, OTel spans, dead-letter entries) use
[`go-cqrs-lite/middleware/v4`](https://github.com/larsartmann/go-cqrs-lite).

## Installation

Requires **Go 1.27** or later.

```bash
go get github.com/larsartmann/go-retry@latest
```

## Quick start

```go
package main

import (
	"context"
	"fmt"

	errorfamily "github.com/larsartmann/go-error-family"
	retry "github.com/larsartmann/go-retry"
)

func main() {
	var attempt int
	err := retry.Do(context.Background(), retry.DefaultConfig(),
		func(ctx context.Context, n int) error {
			attempt = n
			if n < 3 {
				// a Transient error is retryable by default
				return errorfamily.NewTransient("db.timeout", "database unavailable")
			}
			return nil
		},
	)
	if err != nil {
		fmt.Println("failed:", err)
		return
	}
	fmt.Printf("succeeded on attempt %d\n", attempt)
}
```

```text
succeeded on attempt 3
```

## Retries that produce a value

When the retried call returns a value, `DoWithValue` removes the
closure-plus-variable dance — the successful attempt's result comes straight
back:

```go
cfg := retry.DefaultConfig()
cfg.MaxAttempts = 3
cfg.InitialDelay = time.Millisecond

user, err := retry.DoWithValue(ctx, cfg,
	func(ctx context.Context, attempt int) (string, error) {
		if attempt < 3 {
			return "", errorfamily.NewTransient("db.timeout", "lookup failed")
		}
		return "ada", nil
	},
)
// success (attempt 3): user == "ada", err == nil
// failure: user is the zero value, err is what Do would have returned
```

A runnable, output-pinned version lives in `ExampleDoWithValue`
(`examples_test.go`).

## Configuration

`retry.DefaultConfig()` returns sensible defaults; override only what you need.

| Field          | Default                   | Description                                                                                                                          |
| -------------- | ------------------------- | ------------------------------------------------------------------------------------------------------------------------------------ |
| `MaxAttempts`  | `3`                       | Total attempts **including the first call** (not retries on top).                                                                    |
| `InitialDelay` | `100ms`                   | Delay before the second attempt.                                                                                                     |
| `MaxDelay`     | `5s`                      | Cap on the backoff delay.                                                                                                            |
| `Multiplier`   | `2.0`                     | Exponential backoff factor. Delay for attempt _n_ is `Initial * Mult^(n-1)`.                                                         |
| `IsRetryable`  | `errorfamily.IsRetryable` | Decides whether an error triggers a retry. Set `nil` for the default.                                                                |
| `DelayFunc`    | `nil`                     | Overrides the backoff delay per attempt. Return `> 0` to use that delay; return `0` to fall back to the default exponential backoff. |
| `OnRetry`      | `nil`                     | Called after each failed attempt, before sleeping.                                                                                   |
| `OnExhausted`  | `nil`                     | Called once after all attempts have failed, with the last error as the function returned it (unwrapped, unpromoted).                 |

When `DelayFunc` is set, it is called after each failed retryable attempt with the
attempt number and the last error. A return greater than 0 overrides the
computed backoff entirely; a return of 0 means "use the default exponential
backoff" (see [`Backoff`](backoff.go) / [`ComputeDelay`](backoff.go)). This lets
callers honor server-provided delays (e.g. HTTP "Retry-After") only when present.
Both exported helpers return `(time.Duration, error)` and reject attempts below 1.

### Deadline budgets

Budgeting is count-based: `MaxAttempts` is the whole contract, and a deadline
only terminates the loop (`ErrDeadlineExceeded`). If you need the retries to
fit inside a remaining time budget, set `MaxDelay` below that budget — then
the worst case per wait is bounded and an over-deadline run fails fast with
`ErrDeadlineExceeded` instead of sleeping past your cutoff.

### Custom retryable predicate and observability hooks

```go
cfg := retry.DefaultConfig()
cfg.MaxAttempts = 5
cfg.IsRetryable = func(err error) bool {
	// only retry your own sentinel, not every Transient error
	return errors.Is(err, errServiceOverloaded)
}
cfg.OnRetry = func(attempt int, delay time.Duration, err error) {
	log.Printf("attempt %d failed (%v); retrying in %s", attempt, err, delay)
}
cfg.OnExhausted = func(attempts int, err error) {
	log.Printf("gave up after %d attempts: %v", attempts, err)
}
```

### Server-provided delays (`DelayFunc`)

`DelayFunc` lets you override the backoff delay per attempt — e.g. to honor an
HTTP `Retry-After` header. Return `0` when no server delay is available and the
default exponential backoff is used instead:

```go
cfg.DelayFunc = func(attempt int, err error) time.Duration {
	var h *httpError
	if errors.As(err, &h) && h.RetryAfter > 0 {
		return h.RetryAfter
	}
	return 0 // fall back to exponential backoff
}
```

### Per-call options

`Do` and `DoWithValue` accept an optional options tail that overrides the
`Config` for that call only — the struct you passed is never modified, and
the fields keep working forever:

```go
err := retry.Do(ctx, cfg, fetch,
	retry.WithOnRetry(func(attempt int, delay time.Duration, err error) {
		log.Printf("attempt %d failed: %v", attempt, err)
	}),
	retry.WithJitter(retry.JitterNone), // deterministic backoff for this call
)
```

Available options: `WithIsRetryable`, `WithDelayFunc`, `WithOnRetry`, and
`WithExhausted` mirror the four `Config` callbacks; `WithJitter` picks the
jitter strategy (`JitterAdditive` — the default, or `JitterNone`), and
`WithRandomSource` injects a `math/rand/v2` source so delays become fully
reproducible in tests. Options compose left-to-right, a later option wins,
and a nil option is ignored.

## Errors

`Do` never returns a bare `context.Canceled`. On exhaustion it returns an
`error-family` `Infrastructure` error wrapping a stable sentinel, with the
last operation error chained as its cause; on a context ending during
backoff it chains both the context error and the last attempt error:

| Situation                        | Sentinel                    | Also unwraps to                       |
| -------------------------------- | --------------------------- | ------------------------------------- |
| All attempts failed              | `retry.ErrExhausted`        | the last attempt's error              |
| Context canceled during backoff  | `retry.ErrCanceled`         | `context.Canceled` + last err         |
| Deadline exceeded during backoff | `retry.ErrDeadlineExceeded` | `context.DeadlineExceeded` + last err |

Detect them with `errors.Is`:

```go
if errors.Is(err, retry.ErrExhausted) { /* gave up */ }
if errors.Is(err, retry.ErrDeadlineExceeded) { /* too slow, not shut down */ }
if errors.Is(err, retry.ErrCanceled) { /* caller shut down */ }
```

### Exhaustion and nesting

When every attempt fails, the returned error matches `retry.ErrExhausted`
**and** unwraps to the last attempt's error — no hand-unwrapping to recover
the typed cause:

```go
err := retry.Do(ctx, cfg, fetch)
if errors.Is(err, retry.ErrExhausted) && errors.Is(err, errQuotaExceeded) {
	// the FINAL attempt failed on the quota, after every retry
}
```

Nesting is fail-closed. `ErrExhausted` is `Infrastructure`, and the default
`IsRetryable` predicate retries only `Transient` errors, so an outer retry
loop treats an inner loop's exhaustion as terminal instead of multiplying
attempts (`outer(3) × inner(3)` runs 3 inner attempts, not 9). Override
`IsRetryable` deliberately if you actually want nested amplification.

### The last attempt's code is surfaced outermost

When the final attempt error carries an error-family code, the terminal error
adopts it outermost: `errorfamily.Code(err)` answers with the last attempt's
code (say `provider.rate_limited`) instead of `retry.exhausted` — exactly
after all attempts burned, which is when code-switching alerting and routing
care most. Nothing else moves: the family stays `Infrastructure` (nesting
stays fail-closed), the retry sentinel stays answerable, and the last attempt
error stays reachable through the chain.

```go
err := retry.Do(ctx, cfg, fetch)
if errorfamily.Code(err) == "provider.rate_limited" { /* route on the quota */ }
if errors.Is(err, retry.ErrExhausted) { /* still the exhaustion check */ }
```

Context endings promote the last attempt's code the same way. An uncoded last
attempt error keeps the plain surface: `errorfamily.Code(err)` answers
`retry.exhausted` (or `retry.canceled` / `retry.deadline`). One rendering
cost to expect: the promoted outer layer repeats the terminal's message, so
the exhaustion sentence appears twice in the error string — accepted so every
chain layer stays a native `error-family` error.

Invalid `Config` returns a `Rejection`-family error (`retry.invalid_*` codes)
before the first attempt runs. See [`FEATURES.md`](FEATURES.md) for the full
inventory.

## Development

```bash
go test ./... -race        # tests (always with -race; backoff uses math/rand/v2)
golangci-lint run ./...    # lint
go vet ./...               # vet
go test -run '^FuzzComputeDelayNeverPanics$' .   # exercise the committed fuzz corpus (no fuzzing)
# Development tools (actionlint, govulncheck) are version-pinned in the
# nested tools module — install them once per bump, then run by name:
go -C tools install github.com/rhysd/actionlint/cmd/actionlint golang.org/x/vuln/cmd/govulncheck
actionlint -verbose        # workflow schema check
go test -cover ./...       # coverage (currently 100%)
./scripts/check-docs.sh    # doc battery: guard tests + dprint + compare-links
```

CI (`.github/workflows/ci.yml`) runs on every push to `master` and every pull
request against it: `go vet` and the race-detector tests (shuffled with
`-shuffle=on`), lints — including an
[actionlint](https://github.com/rhysd/actionlint) workflow-schema gate — a
`govulncheck` vulnerability scan, a check that every CHANGELOG compare link
resolves to a real tag, and a **95% coverage
floor** — local coverage sits at 100%, the floor leaves deliberate room for
hard-to-test edges. A separate daily workflow (`.github/workflows/fuzz.yml`)
fuzzes `FuzzComputeDelayNeverPanics` for 30 minutes and uploads any crash
corpus it finds, and a second nightly (`.github/workflows/stress.yml`) sweeps
the race-detector suite at `-race -count=10 -shuffle=on` so timer-race-class
flakes surface within 24 h instead of never at `-count=1`.

There is no `justfile`, `Makefile`, or `flake.nix` — `go` and `golangci-lint`
are the only tools. See [`CONTRIBUTING.md`](CONTRIBUTING.md).

## License

MIT — see [`LICENSE`](LICENSE).
