# Features

Honest inventory of what `go-retry` does, by status. Code is the source of
truth — every entry cites where it lives. Status vocabulary: `FULLY_FUNCTIONAL`
(works, exercised by passing tests), `PARTIALLY_FUNCTIONAL` (ships with known
gaps), `BROKEN` (present but failing), `PLANNED` (no code yet), and
`WORTH_CONSIDERING` (idea, not committed).

_Test status: `go test ./... -race` is green; statement coverage is 100%
(`go test -cover ./...` — read the `coverage: 100.0% of statements` line)._

---

## FULLY_FUNCTIONAL

### Core retry loop

- **Retry with configurable max attempts** — `Do` calls `AttemptFunc` up to
  `Config.MaxAttempts` times, returning immediately on the first `nil`.
  `retry.go` (`Do`).
- **Value-returning retries (`DoWithValue[T]`)** — generic companion to `Do`
  for retries that produce a value: returns the successful attempt's result
  with a nil error, and the zero value with the same error `Do` would produce
  on any failure (non-retryable, exhaustion, context end). `retry.go`
  (`DoWithValue`), `value_test.go`.
- **Per-call options (`Option` tail)** — `Do` and `DoWithValue` accept a
  variadic `opts ...Option` tail applied left-to-right after the caller's
  `Config` and before `Validate`; nil options are ignored; the passed `Config`
  is never modified. Struct-literal callers keep compiling forever.
  `options.go`, `retry.go` (`Do`, `DoWithValue`).
- **Callback mirror options** — `WithIsRetryable`, `WithDelayFunc`,
  `WithOnRetry`, `WithExhausted` override Config's four callbacks for one
  call; fields keep working unchanged. `options.go`.
- **Jitter strategy (`WithJitter`)** — `JitterAdditive` (zero value, the
  historical default: up to +50%, hard-capped at `MaxDelay`) and `JitterNone`
  (pure capped exponential, deterministic). Unknown strategy values fall back
  to additive without panicking. Exported `Backoff`/`ComputeDelay` always
  preview the additive default. `options.go`, `backoff.go` (`computeDelay`).
- **Deterministic RNG (`WithRandomSource`)** — inject a `math/rand/v2`
  `Source` (e.g. seeded `rand.NewPCG`) to reproduce exact jittered delay
  sequences; nil keeps the goroutine-safe global generator.
  `options.go`, `backoff.go` (`jitterValue`).
- **Exponential backoff with additive jitter, hard-capped** — delay for
  attempt `n` is `min(InitialDelay * Multiplier^(n-1) + jitter, MaxDelay)`
  where jitter is up to 50% of the capped exponential delay; the returned
  value never exceeds `MaxDelay` (20 000-sample regression test).
  `backoff.go` (`Backoff`, `ComputeDelay`), `backoff_test.go`.
- **Backoff is previewable without running the loop** — `Backoff(config, n)` and
  the dependency-free `ComputeDelay(...)` are exported (both return
  `(time.Duration, error)`; an `attempt < 1` yields a `Rejection` error) so
  callers can log/preview the planned delay. The two doc comments cross-link
  to each other. `backoff.go` (`Backoff`, `ComputeDelay`).
- **Custom delay override (`DelayFunc`)** — `Config.DelayFunc` optionally
  overrides the exponential backoff for a single attempt. It receives the
  attempt number and the error from the failed attempt, so callers can honor
  server-provided delays (e.g. HTTP `Retry-After`) or implement custom backoff
  strategies. A return `> 0` overrides; `0` means "use the default exponential
  backoff." `config.go` (`DelayFunc` field), `retry.go` (`Do`).
- **Retry-policy interoperability** — `FromPolicy` maps an
  `errorfamily.RetryPolicy` into this package's `Config`, preserving the
  dependency's advisory attempt and delay defaults while retaining this
  package's multiplier and hooks. `config.go` (`FromPolicy`).
- **Panic-proof delay computation** — the internal `computeDelay`
  (`backoff.go`) is hardened so no input combination can panic or return a
  negative duration: zero/unset `MaxDelay` degrades to "no growth
  beyond initial", sub-2ns delays skip jitter, and `math.Pow` overflow
  saturates to `MaxDelay` instead of wrapping. Proven by a matrix property test
  and a fuzz target.
- **Context endings distinguished during backoff** — if the context ends
  while waiting, `Do` branches on `ctx.Err()`: an expired deadline returns
  an error matching `ErrDeadlineExceeded` (also unwrapping to
  `context.DeadlineExceeded`), an explicit cancel returns `ErrCanceled`
  (unwrapping to `context.Canceled`). Both keep the last `fn` error in the
  chain. `retry.go` (`awaitBackoff`, `contextEnded`).

### Configuration

- **`Config` with sensible defaults** — `MaxAttempts: 3`, `InitialDelay: 100ms`,
  `MaxDelay: 5s`, `Multiplier: 2.0`. `config.go` (defaults;
  `DefaultConfig`).
- **Config validation** — `Validate()` rejects `MaxAttempts < 1`,
  `InitialDelay <= 0`, `MaxDelay <= 0`, and `Multiplier <= 1` with
  `Rejection`-family errors. `config.go` (`Validate`).
- **Pluggable retryable predicate** — `Config.IsRetryable func(error) bool`;
  when `nil`, `Do` substitutes `errorfamily.IsRetryable`. `config.go`
  (`IsRetryable` field), `retry.go` (`Do`).

### Observability hooks

- **Per-attempt callback** — `Config.OnRetry(attempt, delay, err)` fires after a
  failed attempt, before sleeping, only when more attempts remain. When
  `DelayFunc` is set, `OnRetry` receives the `DelayFunc`-computed delay, not
  the exponential one. `config.go` (`OnRetry` field), `retry.go`
  (`awaitBackoff`).
- **Exhaustion callback** — `Config.OnExhausted(attempts, err)` fires once after
  all attempts fail, receiving the exact last error by identity — and never
  when a context end terminates the loop. `config.go` (`OnExhausted` field),
  `retry.go` (`Do`).

### Error model (`error-family` integration)

- **Classified sentinel errors** — `ErrExhausted`, `ErrCanceled`, and
  `ErrDeadlineExceeded` are `Infrastructure`-family (retry exhaustion /
  context endings = downstream concern); validation failures are
  `Rejection`-family (bad caller input). `retry.go` (`ErrExhausted`,
  `ErrCanceled`, `ErrDeadlineExceeded`), `config.go` (`Validate`).
- **Cause chaining** — the exhaustion error wraps the last `fn` error via
  `WithCause`, so `errors.Is(err, lastFnErr)` holds; cancel/deadline errors
  wrap both the context error and the last `fn` error (Go 1.20 multi-`%w`).
  Nested loops are fail-closed: `ErrExhausted` is `Infrastructure`, which
  the default `IsRetryable` predicate does not retry, so an outer loop
  treats an inner loop's exhaustion as terminal. `retry.go` (`Do`,
  `contextEnded`).
- **Last-attempt code promotion** — when the final attempt error carries an
  error-family code, the terminal error adopts it outermost:
  `errorfamily.Code(err)` answers with the last attempt's code instead of
  the retry bookkeeping code, while the family stays `Infrastructure` and
  the retry sentinel stays answerable via `errors.Is`. Uncoded last errors
  keep the plain `retry.*` surface. Applies to exhaustion and both context
  endings. `retry.go` (`promoteLastAttemptCode`).
- **Stable error codes** — `retry.exhausted`, `retry.canceled`,
  `retry.deadline`, `retry.invalid_max_attempts`,
  `retry.invalid_initial_delay`, `retry.invalid_max_delay`,
  `retry.invalid_multiplier`, `retry.invalid_attempt`. `retry.go` (the three
  terminal codes), `backoff.go` (`ComputeDelay`); `config.go` (`Validate`).

### Testing guarantees

- **100% statement coverage** — every line of `retry.go`, `backoff.go` and
  `config.go` is exercised by the test suite, which is split into themed
  files (map: `docs/engineering-notes.md`). `retry_test.go`, `backoff_test.go`.
- **Concurrent isolation** — 100-goroutine test proves `Do` invocations share
  no mutable state (`-race` clean). `retry_test.go`
  (`TestDo_ConcurrentInvocationsShareNoMutableState`).
- **No-panic property test** — sweeps the `initial`, `maxDelay`, `multiplier`
  and `attempt` inputs to prove `computeDelay` cannot panic or return a
  negative delay for any reachable input. `backoff_test.go`
  (`TestComputeDelay_NeverPanicsAcrossMatrix`).
- **Nested loops are fail-closed (pinned, both directions)** — an outer `Do`
  makes exactly one attempt when an inner loop returns `ErrExhausted`, because
  `Infrastructure` is not retryable by default
  (`TestDo_NestedRetriesAreFailClosed`); a deliberate `IsRetryable` override
  re-enables amplification, pinned as `outer(3) × inner(3) = 9` attempts
  (`TestDo_NestedRetriesAmplifyWhenOverridden`). `context_test.go`.
- **`OnExhausted` never fires on context end (pinned)** — cancellation and
  deadline termination return without the exhaustion callback.
  `callbacks_test.go` (`TestDo_OnExhaustedNotCalledOnCancel`,
  `TestDo_OnExhaustedNotCalledOnDeadline`).
- **Last-attempt code promotion (pinned)** — exhaustion surfaces a coded last
  attempt's code outermost (errorfamily-typed or any `Coded` implementation,
  with `errors.AsType` still reaching the typed cause) while staying
  `Infrastructure` and sentinel-answerable; uncoded last errors keep
  `retry.exhausted` outermost; both context endings promote the same way.
  `promotion_test.go` (`TestDo_ExhaustedSurfacesLastAttemptCodeOutermost`,
  `TestDo_ExhaustedSurfacesCustomCodedError`,
  `TestDo_ExhaustedWithUncodedErrorKeepsRetryCodeOutermost`,
  `TestDo_ContextEndSurfacesLastAttemptCode`). Nested loops stay fail-closed
  under promotion. `context_test.go`
  (`TestDo_NestedExhaustionWithPromotedCodeStaysTerminal`).
- **Fuzz target** — `FuzzComputeDelayNeverPanics` with seeds for ordinary,
  zero-cap, overflow, and near-`MaxInt64` inputs. The seed corpus is also
  committed in `testdata/fuzz/FuzzComputeDelayNeverPanics/`, and a scheduled
  CI workflow fuzzes daily for 30 minutes (schedule-trigger runs verified
  green through 2026-10-27). `fuzz_test.go`, `testdata/fuzz/`,
  `.github/workflows/fuzz.yml`.
- **Fuzz failure path is runner-proven** — a deliberate panic injected on a
  throwaway branch made the dispatch-triggered fuzz job fail as designed,
  uploaded the SHA-named `fuzz-crash-corpus-<sha>` artifact with real
  crashers, and kept crash minimization inside the job's timeout budget.
  `.github/workflows/fuzz.yml`.
- **Corpus↔seeds mirror is machine-checked** — `TestFuzzCorpusMirrorsSeeds`
  parses every `f.Add` seed in the package's test files and the committed
  corpus files, normalizes both (including constant expressions), and fails
  naming the offender when either
  side drifts (drift-fail proven in both directions).
  `fuzz_test.go` (`TestFuzzCorpusMirrorsSeeds`).
- **The Go pin is guarded on three sides (proven-failing)** — `go.mod`
  declares exactly the pinned version (`TestModuleGoDirectiveStaysPinned`),
  the go-error-family floor stays within it
  (`TestErrorFamilyFloorStaysWithinGoPin`), and every living doc states the
  same version (`TestLivingDocsStateThePinnedGoVersion`): it anchors to the
  relaxed `go 1.27` that the living docs state, so a doc that states another
  version, or no longer states one, fails. All three read one constant, so
  external tooling cannot re-pin silently. Each was proven failing on
  injected drift. `dispositions_test.go`.
- **Tooling dispositions are guarded (proven-failing)** —
  `dispositions_test.go` pins the deliberate dispositions: the terminal
  sentinels stay declared with the `error` interface type, and `lychee.toml`
  keeps the private-namespace exclude. (The former
  `.buildflow.yml` go-pin dispositions were removed with the file on
  2026-10-27 — owner decision, no repo-level BuildFlow config; the
  BuildFlow-side behaviors are filed upstream, see `ROADMAP.md`.) Each
  names its consequence and was proven failing on injected drift.
  `dispositions_test.go`.
- **Remote-action inputs are allowlist-guarded (proven-failing)** —
  `TestRemoteActionInputsAreAllowlisted` checks every `with:` key of every
  pinned `uses:` step against allowlists verified from each action's
  `action.yml` at the exact pinned SHA (catching the typo'd-input class
  actionlint cannot see; drift-fail proven with an injected `namee:` probe).
  The allowlist is keyed by `action@SHA`, so re-pinning an action fails the
  test until its inputs are re-verified (re-pin drift-fail proven too), the
  fail-closed parser aborts on YAML shapes it cannot attribute, and one run
  reports every offending line.
  `workflows_test.go` (`TestRemoteActionInputsAreAllowlisted`).
- **Stress harness for the timer-vs-cancel class** —
  `TestDo_StressInterleavedCancellation` drives 8 concurrent Do loops x 30
  iterations with cancellations interleaved at seeded points inside the
  backoff sleeps (deterministic PCG seeding): every delay report must sit
  within its attempt's formula-derived bound, `OnExhausted` never fires on a
  context end, `DoWithValue` never leaks a partial value, and the hard cap
  is exercised at attempts 4+. Proven catching an uncapped delay via a
  remove-the-cap mutation drill (172 named failures, restored green).
  Skipped under `-short`; repetition is swept nightly by the stress
  workflow. `stress_test.go` (`TestDo_StressInterleavedCancellation`).
- **Behavioral guarantees** — `OnRetry` not called after the final failure;
  `OnExhausted` receives the exact last error by identity; `DelayFunc`
  receives the error and its delay propagates to `OnRetry`
  (`callbacks_test.go`); a pre-canceled context yields `ErrCanceled`, and a
  deadline exceeded during backoff yields `ErrDeadlineExceeded` matching
  `context.DeadlineExceeded` and not `ErrCanceled` (`context_test.go`).

### Documentation & developer experience

- **Runnable godoc examples** — `ExampleDo` (success path),
  `ExampleDo_customIsRetryable` (custom predicate), `ExampleDo_delayFunc`
  (server-provided Retry-After), `ExampleDo_withOptions` (options tail with
  deterministic `JitterNone` delays), `ExampleFromPolicy` (error-family
  policy → `Config`), `ExampleDoWithValue` (value-returning API),
  `ExampleBackoff` (the `Rejection` path for `attempt < 1`), and
  `ExampleComputeDelay` (hard-cap determinism), `ExampleWithJitter_additive`
  (seeded-RNG additive jitter), and `ExampleWithJitter_none` (deterministic
  backoff) are deterministic, carry `// Output:` comments, and render on
  `pkg.go.dev`. The last three landed after the v0.7.0 tag and shipped in
  v0.7.1; the two jitter examples landed 2026-10-08 and surface from the
  next cut (v0.9.0) onward. `examples_test.go`.
- **Backoff benchmark** — `BenchmarkComputeDelay` documents the hot-path cost
  (28–36 ns/op, measured 2026-12-12 on go1.27.4 with an AMD Ryzen AI Max+ 395;
  0 allocations — the jitter path
  allocates nothing). Re-check when the Go toolchain or the reference machine
  changes — the absolute number is hardware-bound, the 0-allocs claim is the
  invariant. `backoff_test.go` (`BenchmarkComputeDelay`).
- **Committed lint config** — `.golangci.yml` (v2) enables the standard
  defaults plus ~100 extra linters (`gosec`, `mnd`, `exhaustruct_v5` among
  them); the in-source `//nolint:` markers are verified live.
  `.golangci.yml`.
- **Committed formatter config** — `dprint.json` formats markdown, JSON, YAML,
  and Dockerfiles (markdown emphasis normalizes to `_underscores_`;
  `CHANGELOG.md` excluded); gated locally via
  `nix run nixpkgs#dprint -- check` and in CI via the SHA-pinned
  `dprint/check` step (`dprint-version: 0.57.4`, attestation-verified
  download). `dprint.json`, `.github/workflows/ci.yml`, `CONTRIBUTING.md`.
- **Pinned development-tools module** — the nested `tools/` module pins
  `actionlint` and `govulncheck` with Go `tool` directives (bumped via
  Dependabot's `/tools` gomod watcher); CI builds actionlint from the pin,
  and `tools/tools.go` documents usage plus the dprint reference.
  `tools/go.mod`, `tools/tools.go`.
- **Domain glossary** — `docs/DOMAIN_LANGUAGE.md` defines the retry and
  `error-family` vocabulary and the `retry.<event>` code table.
- **CI workflow** — `.github/workflows/ci.yml` runs `go vet`,
  `go test ./... -race -shuffle=on`, and a `govulncheck` vulnerability scan,
  lints via golangci-lint (version pinned in `.github/workflows/ci.yml`)
  behind an [actionlint](https://github.com/rhysd/actionlint)
  workflow-schema gate (built from the `tools/go.mod` pin), checks formatting
  with dprint, verifies every CHANGELOG compare-link tag pair against the
  fetched tags, and enforces a 95%
  coverage floor on every push to `master` and every pull request against
  it; each job carries a
  10-minute timeout and pushes to the same ref cancel superseded runs.
  Verified green on real runners for the v0.8.0 tag commit (runs 37836295244
  master and 37836297624 tag, 2026-10-08 — both exercising the tools-pinned
  actionlint and dprint steps). A separate nightly stress workflow
  (`.github/workflows/stress.yml`) re-runs the race suite at
  `-race -count=10 -shuffle=on` on a schedule (with manual dispatch) so the
  select-race flake class is swept within 24 h of its introduction.

## PARTIALLY_FUNCTIONAL

_None._

## BROKEN

_None._

## PLANNED

_None in code or docs._ (See `WORTH_CONSIDERING` below for candidate work, and
`TODO_LIST.md` for committed short-term work.)

## WORTH_CONSIDERING

These are uncommitted ideas — no design, no code. They are candidates for
graduation into `TODO_LIST.md` once scoped.

- **Deadline-aware attempt budgeting** — currently `MaxAttempts` is the only
  budget; a caller with a hard deadline cannot ask `Do` to stop retrying when
  the remaining context budget is too small for another attempt. Possibly out of
  scope (callers can cancel the context), but worth a decision.
  **Decided (2026-09-13): stay count-based** — deadline budgeting is
  documented as a `MaxDelay`-setting recipe, not new semantics; see the
  `ROADMAP.md` composition-primitives section.
- **Composable neighbors in this package?** — circuit-breaker / bulkhead
  primitives are intentionally NOT here (they belong closer to the caller or in
  `go-cqrs-lite/middleware`). Document the boundary explicitly in `doc.go` if
  asked again, rather than adding code.
