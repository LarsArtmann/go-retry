# Domain Language

The ubiquitous vocabulary of `go-retry`. Terms are used consistently across
code, doc comments, errors, and docs; use them verbatim rather than inventing
synonyms. Code is the source of truth — this glossary mirrors it.

## Retry vocabulary

- **Attempt** — one execution of the caller's `AttemptFunc(ctx, attempt)`. The
  counter **starts at 1** (the first call), not 0 (`retry.go` `AttemptFunc`;
  `Do`). The value-returning `DoWithValue` uses
  `ResultFunc[T]` with the same counter (`retry.go` `ResultFunc`).
- **`MaxAttempts`** — the **total** number of attempts, _including the first
  call_. `MaxAttempts: 3` means 1 call + 2 retries = 3 invocations, not 3
  retries on top of the first call (`config.go` `Config`).
- **Backoff** — the delay inserted _before_ a retry. Computed as
  `InitialDelay * Multiplier^(attempt-1)`, capped at `MaxDelay`
  (`backoff.go` `Backoff`; `ComputeDelay`).
- **`DelayFunc`** — an optional callback that overrides the backoff delay for a
  single attempt. Receives the attempt number and the error from the failed
  attempt, so callers can honor server-provided delays (e.g. HTTP `Retry-After`)
  or implement custom strategies. A return `> 0` overrides; `0` means "use the
  default exponential backoff." (`config.go` `DelayFunc`).
- **Jitter** — random noise added _on top of_ the capped backoff delay, up to
  50% of it. **Additive, not symmetric**: the actual wait lands in
  `[delay, min(delay * 1.5, MaxDelay)]`, never below the base delay and never
  above the cap (`backoff.go` `computeDelay`).
- **Exhaustion** — the state where all `MaxAttempts` have been spent without a
  success. `Do` then fires `OnExhausted` and returns an error wrapping
  `ErrExhausted` (`retry.go` `Do`).
- **Cancellation** — the caller's `context.Context` is canceled _during_ a
  backoff delay. `Do` returns an error wrapping `ErrCanceled` (with the last
  operation error as its cause), distinct from a bare `context.Canceled`
  (`retry.go` `contextEnded`).
- **Deadline** — the caller's context deadline expires _during_ a backoff
  delay. `Do` returns an error wrapping `ErrDeadlineExceeded` (also
  unwrapping to `context.DeadlineExceeded`), deliberately distinct from
  cancellation: a deadline means the operation was too slow, a cancel means
  the caller shut down (`retry.go` `contextEnded`).
- **Retryable** — an error qualifies for another attempt. Decided by
  `Config.IsRetryable`; when `nil`, `errorfamily.IsRetryable` is used
  (`retry.go` `Do`). Non-retryable errors short-circuit out of `Do`
  immediately.

## The `error-family` vocabulary (load-bearing)

`go-retry` borrows its entire error model from
[`go-error-family`](https://github.com/larsartmann/go-error-family) (version
pinned in `go.mod`).
Every error carries a behavioral **Family** and a stable string **code**.

- **Family** — an error's behavioral profile, used here to answer "should I
  retry?" and "whose fault is it?". Defined as `errorfamily.Family` (an `int`
  enum). `go-retry` uses three of the six families:

  | Family             | Meaning in `go-retry`                             | Retryable? | Used for                                                       |
  | ------------------ | ------------------------------------------------- | ---------- | -------------------------------------------------------------- |
  | **Transient**      | Temporary failure; system's fault.                | **Yes**    | The default retryable error (tests, ops).                      |
  | **Rejection**      | Bad caller input; user's fault. No state changed. | No         | `Config.Validate()` failures.                                  |
  | **Infrastructure** | The system cannot serve / downstream problem.     | No         | `ErrExhausted`, `ErrCanceled`, `ErrDeadlineExceeded` outcomes. |

- **`IsRetryable(err) bool`** — the default retry predicate. Returns `true` iff
  `Classify(err) == Transient`. Substituted by `Do` when
  `Config.IsRetryable` is `nil`.
- **`Classify(err) Family`** — returns an error's family, defaulting to
  `Transient` for unknown errors (fail-open for retry) and `Rejection` for
  `nil`. Used in tests to assert the family of validation
  errors.
- **`NewTransient / NewRejection / NewInfrastructure(code, msg)`** — construct
  a fresh error of that family (constructors.go in the `go-error-family`
  dependency). `go-retry`'s sentinels are
  built with `NewInfrastructure`; validation errors with `NewRejection`.
- **`WrapInfrastructure(sentinel, code, msg).WithCause(err)`** — chains the
  last operation error behind a sentinel so `errors.Is(err, sentinel)` **and**
  `errors.Is(err, lastFnErr)` both hold. This is how exhaustion/cancellation
  preserve the original cause (`retry.go` `Do`; `contextEnded`).

## Error code convention

Every error carries a machine-readable string code. `go-retry`'s codes follow
`retry.<snake_case_event>`:

| Code                          | Family         | Message                                        | Source                             |
| ----------------------------- | -------------- | ---------------------------------------------- | ---------------------------------- |
| `retry.exhausted`             | Infrastructure | `all retry attempts failed`                    | `retry.go` (`ErrExhausted`)        |
| `retry.canceled`              | Infrastructure | `retry canceled during backoff delay`          | `retry.go` (`ErrCanceled`)         |
| `retry.deadline`              | Infrastructure | `retry deadline exceeded during backoff delay` | `retry.go` (`ErrDeadlineExceeded`) |
| `retry.invalid_max_attempts`  | Rejection      | `MaxAttempts must be >= 1, got <n>`            | `config.go` (`Validate`)           |
| `retry.invalid_initial_delay` | Rejection      | `InitialDelay must be positive, got <d>`       | `config.go` (`Validate`)           |
| `retry.invalid_max_delay`     | Rejection      | `MaxDelay must be positive, got <d>`           | `config.go` (`Validate`)           |
| `retry.invalid_multiplier`    | Rejection      | `Multiplier must be > 1, got <f>`              | `config.go` (`Validate`)           |
| `retry.invalid_attempt`       | Rejection      | `attempt must be >= 1, got <n>`                | `backoff.go` (`ComputeDelay`)        |

Messages are single-sourced constants for the three terminal sentinels
(`retry.go` const block) and formatted strings in `Validate`/`ComputeDelay`;
like the codes, they are part of the observable error output.

These codes are part of the public contract — callers may switch on them. New
codes must follow the `retry.<event>` pattern.

## Out of scope (deliberately not in this vocabulary)

These terms do **not** belong to `go-retry`'s domain. They live in
`go-cqrs-lite/middleware/v4` and are intentionally absent here (`doc.go`):
**Command**, **Event**, **StreamID**, **MessageAdapter**, **dead-letter entry**,
**OpenTelemetry span**. If a concept needs any of these, it does not belong in
this package.

## Anti-Language (words this repo deliberately does NOT use)

Transformed from the "Out of scope" list above. The qualifier in parentheses
narrows a ban to one context; unqualified rows also flag near-miss identifiers
and doc comments.

| Banned                                                | Say instead                                                               | Why                                                                                                                                               |
| ----------------------------------------------------- | ------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------- |
| `command`                                             | `Attempt` (the caller's `AttemptFunc`)                                    | "Out of scope" above: CQRS vocabulary lives in go-cqrs-lite/middleware/v4; "if a concept needs any of these, it does not belong in this package". |
| `event`                                               | a terminal outcome (`ErrExhausted`, `ErrCanceled`, `ErrDeadlineExceeded`) | "Out of scope" above: go-retry ends in terminal outcomes, not events.                                                                             |
| `streamid`/`messageadapter` (go-cqrs-lite middleware) | go-cqrs-lite/middleware/v4 (the CQRS-wrapped retry)                       | "Out of scope" above and doc.go: the wrapped version is the middleware package, never this one.                                                   |
| `dead-letter entry`                                   | `OnExhausted` (the exhaustion outcome)                                    | "Out of scope" above; OnExhausted in config.go is the retry-native equivalent, defined "without CQRS-specific types".                             |
| `opentelemetry span`                                  | `OnRetry` (logging/metrics hook)                                          | "Out of scope" above; config.go: OnRetry exists for "structured logging or metrics without OTel".                                                 |
