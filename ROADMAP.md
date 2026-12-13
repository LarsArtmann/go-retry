# Roadmap

Long-term direction and **raw ideas** that are not yet refined into actionable
tasks. Anything bounded and estimable lives in `TODO_LIST.md` instead; this file
holds the bigger, fuzzier questions. Nothing here is a commitment — items
graduate to `TODO_LIST.md` when they get scoped, and to `CHANGELOG.md` when they
ship.

---

## Direction

`go-retry` is intentionally a **small, dependency-light core**: a retry loop
with exponential backoff and jitter, plus the `error-family` integration. Its
reason to exist is that consumers who only need retry (CLIs, batch jobs, simple
services) can import it **without** pulling in CQRS message types or the
OpenTelemetry SDK (`doc.go`). Every addition should be judged against that
boundary: if a feature needs CQRS or OTel types, it belongs in
`github.com/larsartmann/go-cqrs-lite/middleware/v4`, not here.

## v1.0 — what is the bar?

The current release is **v0.9.0** (tagged 2026-10-27). The next cut is **v0.10.0**, a minor bump: the `go 1.27` re-pin raises the module's minimum Go version (see "Known consumers" below). The path to v1.0 is an
**API-stability promise**, not a feature list. Open questions to resolve before
v1.0:

- **Is `Config`'s shape final?** The `WORTH_CONSIDERING` items in `FEATURES.md`
  (configurable jitter factor, deterministic RNG) would add fields. Decide
  before freezing, or commit to adding new behavior via options-style
  extension so the struct can stay compatible.

  **Decision (2026-08-08): defer configurable jitter.** The existing `DelayFunc`
  field already provides a full escape hatch — a caller who needs pure
  exponential (zero jitter) can compute `initial * mult^(n-1)` in the callback.
  The hardcoded additive jitter (up to 50%) is a sound default that prevents
  thundering-herd problems without requiring callers to opt in. Adding a
  `Jitter` field now would prematurely freeze the API shape before the planned
  options-pattern migration, and doing it properly requires deciding on jitter
  _strategy_ (none / additive / full / equal / decorrelated), not just a numeric
  factor. Defer until options-based configuration, where `WithJitter(...)` can
  land without breaking existing struct literals.

  **Scope call (2026-09-16, landing `WithJitter`):** `JitterAdditive` (zero
  value = the historical default) and `JitterNone` (pure capped exponential,
  the deterministic escape hatch) ship with the options migration.
  `Full`/`Equal`/`Decorrelated` are recorded as follow-ups — no constants are
  exported for unimplemented strategies (an unknown strategy value today
  falls back to additive, never panics). Revisit when a consumer asks.

- **Is `AttemptFunc(ctx, attempt)` the signature callers want?** Some retry
  libraries pass the previous error back into `fn`; this one does not. Worth a
  deliberate decision, not an accident.

  **Decision (2026-09-13): keep `AttemptFunc(ctx, attempt) error`.** Survey of
  the mainstream Go retry APIs (verified against source): avast/retry-go v5
  uses `RetryableFunc func()` (bare); cenkalti/backoff v5 uses `Operation[T]`
  and its own docs warn "the operation receives no context — capture ctx
  inside the operation if you want cancellation to abort an in-flight
  attempt"; sethvargo/go-retry uses `RetryFunc func(ctx) error`. Against that
  field, this package's signature is a deliberate small superset: passing
  `ctx` avoids cenkalti's documented gotcha entirely, and passing `attempt`
  (1-based) powers the common gate-on-try pattern (`if attempt == 1 { fast
  path }`, attempt-aware logging) without forcing every caller through
  closure counters. Passing the previous `err` into `fn` was considered and
  **rejected**: retryability is `Config.IsRetryable`'s job (single decision
  point), and `OnRetry`/`DelayFunc` already observe the error where it
  belongs. Revisit only if a concrete consumer demonstrates a need that
  `IsRetryable` + callbacks cannot express.
- **Public API surface audit — DONE (2026-09-13, v1.0 track).** Every exported
  symbol walked for purpose, leak-check, doc quality, and need (`go doc -all`
  matched the listed surface exactly — no undocumented exports):

  - [x] `Do` — core loop; doc covers attempt count, retryable semantics,
        context endings, exhaustion. Freeze.
  - [x] `DoWithValue[T]` — value wrapper; zero-value-on-failure guarantee
        documented and pinned. Freeze.
  - [x] `Config` — 8 fields, all domain-meaningful; no clock/rand/logger
        leaks. Struct-literal compat is the v1 promise. Freeze.
  - [x] `Config.Validate` — Rejection-family errors, codes glossary-synced.
        Freeze.
  - [x] `DefaultConfig` — value receiver, valid by construction. Freeze.
  - [x] `FromPolicy` — **flagged, accepted:** signature exposes
        `errorfamily.RetryPolicy` (the one intentional dependency-type leak,
        consistent with `doc.go`'s integration stance); v1 compat tracking
        must follow `RetryPolicy`'s shape. Freeze with note.
  - [x] `Backoff` — config-facing delay incl. `DelayFunc`; `(duration, error)`
        contract. Freeze.
  - [x] `ComputeDelay` — dependency-free pure function; deliberate export.
        Freeze.
  - [x] `AttemptFunc` — signature decision tracked separately (below). Freeze
        pending that record.
  - [x] `ResultFunc[T]` — generic counterpart to `AttemptFunc`. Freeze.
  - [x] `ErrExhausted` / `ErrCanceled` / `ErrDeadlineExceeded` —
        Infrastructure sentinels; code+family identity, unwrap semantics
        documented. Freeze.

  Verdict: **no symbol to remove, rename, or deprecate before v1.0**; the
  only tracked coupling is `FromPolicy`'s `RetryPolicy` parameter.

## Raw ideas (unscoped)

- **`OnSuccess(attempts)` hook.** Would fire once when the loop succeeds
  after retries, receiving the attempt count — the symmetric bookend to
  `OnExhausted` (metrics: an "attempts until success" histogram).
  **Deferred (2026-08-22):** no consumer has asked for it; every caller
  that needs the count can already derive it (`attempt == n` on the
  successful `fn` invocation, or a wrapper around `fn`); and each new
  `Config` hook widens the API surface that must survive the planned
  options-pattern migration. Revisit when a concrete consumer exists.
- **Options-based configuration.** Migrate optional `Config` behavior
  (`OnRetry`, `OnExhausted`, a future jitter config) to functional options
  (`WithOnRetry(...)`) so new capabilities don't break the struct literal
  callers already have. Large change; needs a concrete migration story.

  **Landed (2026-09-16, v0.7.0).** The `Option` tail, the four callback
  mirrors, `WithJitter` (`Additive`/`None`), and `WithRandomSource` shipped
  exactly per this design. Options live in `options.go`; follow-up strategies
  (`Full`/`Equal`/`Decorrelated` jitter) are recorded in the jitter scope
  call below.

  **Design (2026-09-13, v1.0 track).** Goals: grow behavior (jitter strategy,
  RNG source, future hooks) without ever breaking `Config` struct literals;
  keep zero-config usage idiomatic. Non-goals: replacing `Config`, runtime
  reconfiguration, builder chaining as the primary style. **Compat contract:
  the entry points grow a variadic tail — `Do(ctx, config, fn, opts ...Option)`
  and `DoWithValue(ctx, config, fn, opts ...Option)` — which is a purely
  additive, source-compatible change.** Options override the matching
  `Config` field for that call when set; the fields keep working forever, so
  nothing forces migration. Planned `With*` inventory: `WithIsRetryable`,
  `WithDelayFunc`, `WithOnRetry`, `WithExhausted` (mirrors of the four
  callbacks), plus options-only capabilities that never become fields:
  `WithJitter(strategy)` (none / additive / full / equal / decorrelated —
  closes the twice-deferred jitter question) and `WithRandomSource`
  (deterministic RNG seam, see below). New behavior lands options-only so
  `Config`'s 8-field shape survives v1.0 unchanged.

  **Type skeleton (proposed 2026-09-16, from the 2026-09-14 report §f.25 —
  removes the implementer's first decision; override here if a better shape
  emerges):**

  ```go
  // Option overrides one piece of Config for a single call. Mutator shape:
  // Config stays the single source of truth, options compose left-to-right,
  // and an option is a one-line method.
  type Option func(*Config)

  func WithIsRetryable(f func(error) bool) Option { return func(c *Config) { c.IsRetryable = f } }
  func WithDelayFunc(f func(attempt int, err error) time.Duration) Option { return func(c *Config) { c.DelayFunc = f } }
  func WithOnRetry(f func(attempt int, delay time.Duration, err error)) Option { return func(c *Config) { c.OnRetry = f } }
  func WithExhausted(f func(attempts int, err error)) Option { return func(c *Config) { c.OnExhausted = f } }

  // Options-only capabilities — never Config fields.
  type JitterStrategy int

  const (
  	JitterAdditive JitterStrategy = iota // today's hardcoded default
  	JitterNone
  	JitterFull
  	JitterEqual
  	JitterDecorrelated
  )

  func WithJitter(s JitterStrategy) Option        { return func(c *Config) { c.jitterStrategy = s } }
  func WithRandomSource(src rand.Source) Option   { return func(c *Config) { c.randSource = src } }
  ```

  The unexported fields (`jitterStrategy`, `randSource`) keep `Config`'s
  public 8-field shape frozen; `Do`/`DoWithValue` apply `opts` after the
  caller's `Config` and before `Validate`.

  **Deterministic RNG decision (2026-09-13) — LANDED 2026-09-16 as
  `WithRandomSource(rand.Source)` (math/rand/v2; nil = global generator).**
  Resolves the `WORTH_CONSIDERING` item: a pluggable randomness source lands as
  `WithRandomSource(rand.Source)` **with the options migration**, not as a
  `Config` field and not as a package-level test seam. A test seam (mutable
  package var) is rejected — it is shared mutable state under `-race` and
  parallel tests; "never" is rejected because jitter is the package's only
  nondeterminism and delay-comparison tests already paid for it (see
  `TestBackoff_IncreasesExponentially`'s formula-not-samples pattern).
- **Composition primitives (documented, not coded here).** Circuit-breaker,
  bulkhead, and deadline-budgeting are intentionally absent. The roadmap
  question is whether `go-retry` should ship thin **adapters** that compose
  with a caller-chosen breaker, or stay purely a loop and leave composition
  entirely to the caller / to `go-cqrs-lite`. Lean: stay pure, document the
  pattern.

  **Deadline-aware budgeting decision (2026-09-13).** Resolves the
  `WORTH_CONSIDERING` item: stay **count-based**, no time-budget semantics.
  Today a deadline only terminates the loop (`ErrDeadlineExceeded`, wait
  interrupted); attempts are not sized against the remaining ctx budget.
  Auto-fitting delays to the deadline would make the number of attempts
  environment- and clock-dependent, breaking the `MaxAttempts` contract
  ("exactly N calls" is documented and pinned by tests). Callers with a
  deadline budget should set `MaxDelay` below their remaining time — that
  recipe goes in the README instead of new semantics.
- **Version-compatibility matrix with `go-error-family`.** This package
  depends on `go-error-family` (version pinned in `go.mod`) and leans on
  `errorfamily.IsRetryable` as its default retry predicate. As that library
  evolves, document which `go-retry` versions support which `go-error-family`
  majors.

  **Matrix (2026-09-13; rows updated 2026-12-11).** The `go-error-family` API
  surface `go-retry` compiles against (extracted from the `go.mod` pin —
  v0.10.0 at audit time, v0.11.0 since the 2026-09-29 daemon bump, v0.12.0
  since the 2026-11-04 daemon bump; grep-verified unchanged at v0.11.0 during
  the 2026-10-08 harvest and diff-verified at v0.12.0 on 2026-12-11, where
  its only root source change is a nil-receiver `Unwrap` guard):
  `NewInfrastructure`, `NewRejection`, `NewTransient` (tests),
  `WrapInfrastructure`, `IsRetryable`, `Classify` (tests), the
  `Transient`/`Rejection` family constants (tests), and the `RetryPolicy`
  type consumed by `FromPolicy`.

  | go-retry      | go-error-family | Notes                                                                                                                           |
  | ------------- | --------------- | ------------------------------------------------------------------------------------------------------------------------------- |
  | v0.1.0–v0.3.1 | v0.9.x          | pre-audit; unverified                                                                                                           |
  | v0.4.0        | v0.10.0         | family/code contract settled                                                                                                    |
  | v0.5.0        | v0.10.0         | —                                                                                                                               |
  | v0.6.0        | v0.10.0         | surface above; minor bumps of go-error-family within v0.x are accepted ad hoc                                                   |
  | v0.6.1        | v0.10.1         | patch bump, no PR — daemon commit `9eb87ee` (see bump trace below); surface unchanged, gates green                              |
  | v0.7.0        | v0.10.1         | options surface added; consumes no new go-error-family symbol                                                                   |
  | v0.7.1        | v0.10.1         | docs/tooling patch; library code byte-identical to v0.7.0                                                                       |
  | v0.8.0        | v0.11.0         | minor bump via daemon `e3c0492` (2026-09-29); surface grep unchanged (verified 2026-10-08), gates green                         |
  | v0.9.0        | v0.11.0         | v0.12.0 (daemon, 2026-10-15) reverted: its `go 1.27` floor broke the `go 1.26` pin                                              |
  | Unreleased    | v0.12.0         | deliberate `go 1.27` re-pin (2026-12-11): v0.12.0 kept; the pin moved to its floor; next cut v0.10.0 (minor: raised minimum Go) |

  Rule: a go-error-family **major** (post-v1) or any change to the surface
  above requires a go-retry minor bump and a new matrix row; the `RetryPolicy`
  shape is the riskiest coupling (see the API-audit `FromPolicy` note).

  **Bump trace (audit trail, one line per bump — append at merge time):**

  | go-error-family | in go-retry | Mechanism                                                                                           | Verification evidence                                                                                                        |
  | --------------- | ----------- | --------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------- |
  | v0.10.0         | v0.4.0      | manual bump, 2026-08-22 hardening session                                                           | family/code contract settled that session; matrix row + `CHANGELOG.md` `[0.4.0]`                                             |
  | v0.10.1         | v0.6.1      | daemon auto-commit `9eb87ee` (2026-09-16) — **no Dependabot PR**; the gomod watcher had opened none | gates green + dependency surface grep unchanged, recorded in the 2026-09-17 05:53 v0.6.1 report; doc-currency pass `047f075` |
  | v0.11.0         | v0.8.0      | daemon auto-commit `e3c0492` (2026-09-29) — **no Dependabot PR**; gomod watcher silent again        | surface grep unchanged (2026-10-08 harvest pass); all 2026-10-08 gate batteries green                                        |
  | v0.12.0         | Unreleased  | daemon auto-commit `047d55a` (2026-11-04); Dependabot PR #4 closed unmerged; kept for the re-pin    | root source diff vs v0.11.0 is only a nil-receiver `Unwrap` guard (diffed 2026-12-11); race suite + lint green at v0.12.0    |

  Every future bump adds one line here when it merges, linking the Dependabot
  PR (or naming the mechanism when there is none) and the SHA-verification /
  gate evidence — no bump lands unrecorded again.

  Who bumps go-error-family (trace, 2026-09-16; corrected 2026-09-17):
  Dependabot's weekly gomod watcher (now covering `/` and `/tools`) is the
  intended path — it opens the PR, the owner (or an agent following the
  AGENTS verify-then-merge flow) SHA-verifies each action/gomod change,
  runs the gates, merges when green, and appends a bump-trace line above.
  No one edits the pin by hand. The v0.10.1 bump predates a working gomod
  PR and landed via the daemon instead (see the trace). Practice since then
  (measured 2026-12-12): PRs #2, #4, #5 and #7 were closed unmerged and the
  same bumps landed through daemon commits, so the watcher's PRs neither gate
  nor carry an update — the policy question is under Open questions.
- **Known consumers and the cost of the raised floor (inventory 2026-12-12).**
  Measured on the local fleet; pkg.go.dev counts four importing modules.
  Twenty-two modules import the package directly, all on v0.9.0 and all
  declaring `go 1.27` or a later patch: `go-cqrs-lite/middleware/v4` (the
  CQRS wrapper the service trees inherit), `go-taskqueue` (`internal/retryx`,
  `internal/executor`, `internal/worker`), `go-paperless`, `bank-sync`
  (`bankclient-go`, `mercury-go`, `qonto-go`), `browser-history/api`,
  `ChastityAPI`, `crush-daily`, `CV` (root and `career-pipeline`), `dnsblockd`,
  `file-and-image-renamer`, `go-commit`, `lead-engine`, `media-atlas`,
  `profileagent/cloudbrowser`, `webphone`, `wise-go`. Ninety further modules
  reach it indirectly at v0.9.0, through those libraries. Three tools name the
  module without importing it: `library-policy` (it bans `sethvargo/go-retry`
  in favor of this module), the `doc-check` recipe in go-cqrs-lite, and the
  `stack-selection` skill's validator fixture (v0.8.0, `go 1.26`).
  **Cost of the raised floor (drilled 2026-12-12):** a module on `go 1.26`
  that takes the next release has its directive raised to `go 1.27` by
  `go mod tidy`, and a Go 1.26 toolchain then fails with `requires go >=
  1.27`. No known first-party consumer is affected; external consumers of
  the public module cannot be inventoried, and v0.9.0 is the last release
  that builds on a `go 1.26` module.
- **CI hardening ideas (unscoped).** A periodic `-race` fuzz short-run
  (throughput vs concurrency-bug tradeoff); pinning the govulncheck action's
  internal `go install …@latest` posture; an auto-PR loop that lands fuzz
  crashers into `testdata/fuzz/` automatically; `go test -shuffle=on` as a
  cheap order-dependency detector; a scheduled CI job for the lychee link
  scan (currently local/BuildFlow-only; first real scan green 2026-10-09).

  **Decisions (2026-09-13).**
  - `-shuffle=on`: **adopted** on the CI test job (`go test -shuffle=on
    ./... -race`); a local trial (5 shuffled runs + 4 fixed seeds) found no
    order dependency.
  - `-race` fuzz: **rejected for the daily campaign** — measured throughput
    locally is ~19k execs/s with `-race` vs ~400k/s without (~20×), and the
    loop is single-goroutine; caller-side races are covered by the
    always-on `-race` test job. Revisit only if a concurrency bug class
    appears that tests miss.
  - govulncheck `@latest`: **accepted, consciously.** Verified from the
    pinned action source (`action.yml` at our SHA): the install step is
    `go install golang.org/x/vuln/cmd/govulncheck@latest`. The scanner
    binary does not ship in the artifact, the vulnerability DB is live
    regardless, and the action is the official Go-team one at a SHA we pin.
    Self-pinning would trade automatic scanner freshness for a stale-scanner
    failure mode.
  - Auto-PR crash-corpus loop: **design now, build when the first crasher
    appears.** Sketch: the fuzz job already uploads `testdata/fuzz/` as the
    `fuzz-crash-corpus-<sha>` artifact on failure; an auto-PR workflow
    (triggered on that failure) would extract new corpus entries, commit
    them plus a distilled seed to a branch, and open a PR. Cost that keeps
    it deferred: it needs `contents: write` + `pull-requests: write`
    permissions (today the workflows are `contents: read`), and crasher
    triage is inherently human — the corpus-seeds test keeps the manual
    path cheap.
- **Jitter-path benchmark.** Whether `nextDelay`/`computeDelay` deserve a
  fast-path benchmark (the jitter adds one `rand.Int64N` and one compare per
  retry). **Resolved (2026-10-08, harvest verification): already covered.**
  `BenchmarkComputeDelay` exists (`backoff_test.go`), documents 28–36 ns/op
  with 0 allocations (re-measured 2026-12-12 on go1.27.4), and an archived
  2026-08-03 item ("heap allocations in
  the hot path") was closed by exactly that benchmark. The remaining ask —
  benchmarking the internal `nextDelay` separately from the exported
  `ComputeDelay` — is declined: same arithmetic, no separately observable
  contract, and a benchmark asserting nothing becomes a maintenance
  liability. Reopen only with a profiling trace showing `computeDelay` on a
  hot path. (Resolves the 2026-10-08 status report `§f.38`.)
- **Doubled terminal message.** The promoted outer layer repeats the
  terminal's message, so the exhaustion sentence appears twice in the error
  string (README, "The last attempt's code is surfaced outermost"). Accepted
  so every chain layer stays a native `error-family` error; revisit only after
  consumer feedback on v0.9.0 or later, and then as an optional shorter
  promoted-message constant. (Harvested 2026-12-12 from the 2026-10-27 22:10
  report `§f.50`.)
- **Doc-freshness scheduled CI job.** Run the doc gates (dprint, the
  marker/index gate once T45 lands, compare-links) on a schedule rather than
  only pre-push, so non-session writers cannot leave master stale between
  releases. Unscoped: schedule choice, failure routing, value vs the already-CI-gated
  dprint step. (Harvested 2026-09-17 from 08:47 §f.26 / 09:36 §f.12.)
  Re-checked 2026-12-12: the docs-gates battery belongs in that job too. Four
  of its gates sat red for five weeks because only BuildFlow runs it locally
  (`nix run github:Artmann-Technologies/docs-gates -- run .`); re-check the
  scope once T79 and T80 land.
- **CI hardening ideas (unscoped, harvested 2026-09-16 from the 2026-09-14
  report §f).**
  - Remote-action input-allowlist test: the 6 pinned actions' inputs checked
    against a table — would have caught the 2026-09-13 `namee:` typo that
    actionlint cannot see. **Landed 2026-09-17** as
    `TestRemoteActionInputsAreAllowlisted` (`workflows_test.go`), allowlists
    verified from each action.yml at the pinned SHA; the maintenance-vs-gap
    weigh-in resolved in favor of the one-table cost.
  - Concurrency-group shape: `ci-${{ github.ref }}` currently separates the
    tag ref from master even at identical SHAs; sharing one group would
    cancel duplicate runs for the same commit. Needs a deliberate call.
  - Release workflow (tag → `gh release`) vs the manual `go-release` skill
    discipline: automation trades the skill's gate ceremony for speed —
    choose deliberately, not by drift.
  - Verified-in-practice (2026-09-13): `setup-go` with the default
    `go-version-input: stable` coexists with `go-version-file`; the manifest
    lag caveat lives in `AGENTS.md` → Gotchas.
- **Public documentation site.** Other LarsArtmann libraries use the Astro +
  Starlight + Firebase Hosting pattern (see the `website-launch` skill). A
  rendered docs site is plausible once the API is stable. Godoc examples now
  exist (`ExampleDo`, `ExampleDo_customIsRetryable` — see `CHANGELOG.md`
  `[0.1.0]`); the remaining precondition is API stability (see v1.0 bar
  above). Not before.

  **Preconditions checklist (2026-09-13), tied to the v1.0 freeze:**
  1. v1.0.0 tag cut (API-stability promise in force) — hard gate.
  2. Public-API audit verdicts all "freeze" (done 2026-09-13, see the v1.0
     bar above).
  3. Godoc examples cover every entry point — **done**: all seven exported
     entry points carry output-pinned examples (`ExampleBackoff` /
     `ExampleComputeDelay` landed post-v0.7.0 and render on pkg.go.dev from
     v0.7.1 onward).
  4. Launch content decision: demo video per the `website-launch` pattern
     (owner call).
  5. Docs-site content source chosen (README-derived vs dedicated pages) —
     decide at launch time, not before.
- **`docs-gates archive` and routed rows.** `docs-gates archive` skips a
  report whose `§f` still carries routed rows, although `docs-gates rows`
  already counts a routed row as resolved; the five reports archived on
  2026-12-13 were therefore moved by hand (banner, two row gates, `git mv`,
  index row; the ritual is in `docs/status/README.md`). Proposal for
  upstream (repo: docs-gates): let `archive` accept a report whose routed
  arrows all resolve. Not a local change: striking a routed row here would
  contradict the docs-health marker grammar.

## Explicit non-goals

- **No CQRS message types** in this package (lives in `go-cqrs-lite/middleware`).
- **No OpenTelemetry SDK dependency** (same reason; `OnRetry`/`OnExhausted` are
  the integration seam).
- **No built-in HTTP/database retry helpers.** This is a primitive, not a
  batteries-included toolkit; callers bring their own `AttemptFunc`.

## Open questions

Unresolved decisions that need a human (they are _not_ TODO tasks). They block
parts of the docs/release flow, so they live here rather than rotting in a
status report.

- **0.x releases: GitHub full release or prerelease?** **Decided (asked
  2026-09-16, owner): full releases for 0.x** (v0.6.1 next, then v0.7.0);
  v1.0 remains a separate later decision.

- **Daemon push policy.** **Decided (asked 2026-09-16, owner): the daemon
  keeps committing AND pushing.** Agent commits amend over daemon races only
  while unpushed, exactly as AGENTS documents.

- **Status-report archive retention.** **Decided (asked 2026-09-16, owner):
  keep all forever** — `docs/status/archived/` grows unbounded by design.

- **Third local tool: checked-in `tools.go` or two-tool convention?**
  **Decided (asked 2026-09-16, owner): the `tools.go` pattern is blessed** for
  local-only tools (govulncheck, formatter); **landed 2026-09-17** as the
  nested `tools/` module using Go `tool` directives — the literal blank-import
  `tools.go` form is rejected by the Go 1.26 toolchain ("is a program, not an
  importable package"), and a main-module pin would force the guarded `go
  1.26` directive to `1.26.0`. `tools/tools.go` documents usage and the dprint
  reference; CI builds actionlint from the pin.

- **Cross-repo consumer bumps: proactive or on-request?** **Decided (asked
  2026-09-16, owner): authorized** — after v0.7.0 ships, bump
  `go-cqrs-lite/middleware/v4` to it (the M9 sweep) without a further ask.

  Scope question (raised 2026-10-28 `§g.2`, unanswered): the authorization
  names `middleware/v4`; the consumer inventory under "Raw ideas" lists
  fifteen further direct consumers. Bump them in the same sweep, or on
  request?

- **`.config/metadata.yaml`: keep or remove?** **Decided (asked 2026-09-16,
  owner): keep.** The external writer owns the file; the AGENTS do-not-edit
  note stands as the permanent convention, not a stopgap.

- **Where do release-notes bodies live?** **Decided (2026-09-13): GitHub-only.**
  Release bodies are composed at release time from the matching `CHANGELOG.md`
  section (the `go-release` skill flow — a curated user-focused summary, not a
  copy). No `docs/releases/` directory: the CHANGELOG is the single in-repo
  copy and GitHub Releases is the presentation layer; a third copy would
  drift. (Decided 2026-09-13.)

- **Daemon commit-message policy.** Three sessions of `chore: auto-commit`
  heuristic batches have made `done at <hash>` citations technically true but
  uninformative (raised 2026-09-17 08:47 §g.1 and again 13:19 §f.18). Owner
  call: commit explicitly per task when authorized, constrain the daemon, or
  keep citations as "(daemon batch)". Cannot be decided agent-side.

  Raised again 2026-12-11 and 2026-12-12: 37 heuristic commits carry two
  sessions' work, and no `done at` hash names one reviewable change.

- **Local dprint pinning posture.** CI pins 0.57.4 (`dprint/check`, version
  input); local runs float with nixpkgs (`nix run nixpkgs#dprint`) and aligned
  by coincidence of freshness on 2026-09-17. Pinning locally means either a
  flake (the repo's recorded anti-stance) or a binary checkout the repo has no
  convention for. Owner call (raised 2026-09-17 09:36 §g.2 / 13:19 §f.11):
  accept the float and document the divergence risk, or pick a non-flake pin.

- **Tools-pin topology: keep the nested `tools/` module or fold it in?** The
  nested module exists because two recorded decisions collide: the blessed
  tools-pin pattern vs the relaxed `go 1.26` directive (the x/* tool deps
  declare `go 1.26.0` and would force a patch pin in any module hosting them).
  The current shape violates neither, but it costs a second module outside the
  root gates (T47). Owner re-weigh (raised 2026-09-17 09:36 §g.1): keep as-is,
  or fold the pins into the library module and relax the guard to accept
  `go 1.26.0`. Premise update (2026-12-11): with both modules at `go 1.27`,
  above the x/* floors, folding the pins in would no longer force a patch
  pin; the remaining question is whether tool dependencies belong in the
  library's `go.mod` at all.

  If the nested module stays, its `go` line is the one pin without a guard
  (`TestModuleGoDirectiveStaysPinned` reads the root `go.mod` only): an
  optional follow-up, not a defect.

- **Fleet lychee policy: authenticated checks or namespace exclusion?** This
  repo excludes the private LarsArtmann namespace in `lychee.toml` (guarded by
  `TestLycheeExcludesPrivateNamespace`); the BuildFlow preflight says the
  fleet-wide policy is undecided. If exclusion is the fleet answer, repos with
  an exclude config are already handled; if authentication wins, this repo's
  exclude should be replaced by a GITHUB_TOKEN convention. Owner call (raised
  2026-10-08 status report `§g.3`).

- **Should the auto-commit daemon run repo guard tests pre-commit?** The
  daemon fossilized two red states on 2026-10-08 (`bc2c99a`, `4ba7838` —
  `go 1.27` committed mid-flip-flop), and `0f61e18` (2026-10-15) bumped
  errorfamily to v0.12.0 and the go directive to 1.27 in one commit, leaving
  master red for 12 days until the 2026-10-27 pin restore. A third occurrence
  went red for 37 days (2026-11-04 → 12-11, `047d55a`, the same bump) and
  ended in the deliberate `go 1.27` re-pin rather than a restore. A pre-commit
  hook running at least `TestModuleGoDirectiveStaysPinned` would prevent the
  directive class. Fleet tooling, not repo-local: it needs a
  BuildFlow/daemon-side change and a policy on failure behavior (block the
  commit vs commit-and-alert). Owner call (raised 2026-10-08 status report
  `§f.34`; evidence updated 2026-12-11).

- **SECURITY.md response-time numbers.** The Security Practices section
  promises "acknowledged within two business days and triaged within five" —
  numbers an agent chose on the owner's behalf on a public security-facing
  document. Keep, adjust, or drop them. Owner call (raised 2026-10-27 status
  report `§g.2`).

- **Per-push flake net: raise CI repetition or keep nightly-only?** Per-push
  CI runs `-count=1`; a NEW select-race-class flake can pass its push run and
  surface only via the nightly stress job (up to 24 h later). Raising the
  push run to `-count=2`/`-count=3` costs roughly 1–2 extra minutes per
  push. Owner call (raised 2026-10-09 status report `§g.1`).

- **Dependabot: merge path or noise?** Four of five Dependabot PRs (#2, #4,
  #5, #7) were closed unmerged while the same bumps landed through daemon
  commits, so the watcher's PRs neither gate nor carry the update; the v2.7
  action bump that landed without its allowlist entry is what turned the
  guard red from 2026-12-07. Owner call: merge the PRs from now on, disable
  the watchers, or keep them as a watchlist (T42). (Raised 2026-12-11 status
  report `§e.11`, `§f.18`.)

- **Fleet audit of `.buildflow.yml` skips (owner call).** BuildFlow#77 is
  fixed, so the go-mod-update skip no repo needs any more may still be
  committed elsewhere. Owner call: sweep the fleet for those dispositions, or
  leave each repo to notice on its own. (Raised 2026-10-27 22:08 report
  `§f.16`.)

_Decided (kept for the record): the repo deliberately uses raw `go` /
`golangci-lint` commands instead of the LarsArtmann `flake.nix` convention —
see `AGENTS.md` → Commands. Do not invent nix targets._

_Decided (asked 2026-09-16, owner): the relaxed `go 1.26` directive in
`go.mod` is intentional — stay on it; do not re-pin to a patch version.
Minor superseded 2026-12-11 (now `go 1.27`, record below); the no-patch rule
stands._

_Reaffirmed (2026-09-17): an external writer re-pinned the directive to
`go 1.27.1`; it was reverted to `go 1.26` (no dependency or code needs 1.27 —
the sole dependency declares `go 1.26`) and `TestModuleGoDirectiveStaysPinned`
now guards the directive, proven failing on drift before it landed._

_Decided (2026-12-11): the **go-pin endgame** is the deliberate re-pin to
`go 1.27`. The 2026-11-04 daemon bump (`047d55a`) landed go-error-family
v0.12.0 (floor `go 1.27`) and a `go 1.27` directive in a third daemon bump;
the owner's 2026-11-29 fleet-wide "declare go 1.27" sweep then reached this
repo (`6aa2551`, `tools/go.mod`), and the first-party stack (go-error-family,
httputil, go-appkit) sits on `go 1.27` with v0.12.0. Holding `go 1.26` would
have meant downgrading go-error-family against the fleet, so the guards and
every doc that states the pin moved to `go 1.27` (closes the question raised
in the 2026-10-27 status reports). A Go 1.28 move is a fresh decision that
repeats the sweep: both guard constants, every doc that states the pin, this
record, a CHANGELOG entry. The 1.26 records above are kept for history only._

_The decision stands by inference (the owner's 2026-11-29 sweep commit, the
five-week-old root directive, the fleet state). An explicit owner
confirmation was still being asked for on 2026-12-11 and 2026-12-12: if the
answer is "hold 1.26", the sweep is reverted and go-error-family goes back to
v0.11.0._

_Decided (2026-10-27, owner): the repo carries **no `.buildflow.yml`** — it
should need none. The file and its guard tests were removed; the go-line
bump that made the skip necessary is filed upstream
(<https://github.com/LarsArtmann/BuildFlow/issues/77>). art-dupl's accept
directives suppress standalone (verified: findings suppressed, gate green;
corrected 2026-12-12: the standalone tool hides those clones through its own
filters, with or without a directive, BuildFlow's step reported them as six
warnings all along, and both the clones and the directives are gone — see
`docs/engineering-notes.md`, "The art-dupl accept directives guarded
nothing");
the patch-floor concern is covered by go-mod-normalize's dependency-floor
gate (`HeldBackByDepFloor`) plus go-version-auto-configure's detect-only
warning. Until BuildFlow#77 lands, `buildflow update`/`--fix` may re-lose
the pin: the guards trip, restore per `docs/engineering-notes.md`._
_Corrected 2026-12-12: BuildFlow#77 is fixed (closed as completed 2026-11-04)
and the deployed BuildFlow leaves a pinned go line alone, verified at source
and in a scratch module (`docs/engineering-notes.md`, "The go-directive pin
and the BuildFlow fight")._

_Decided (kept for the record, 2026-09-13): no delay-sequence table in the
README. Proposed repeatedly, never demanded; the formula is already documented
in three places, and a static table would be a fourth number to keep in sync
with `computeDelay`. Reopen only if a consumer actually asks._

_Decided (2026-09-16, plan M15): keep the CI coverage floor at 95%. The floor
is a tripwire against catastrophic drift, not a coverage maximizer; local
coverage has held 100% across the repo's life and the Session Ritual enforces
it, while the four points of headroom protect the panic-proof defensive style
(untestable guard branches must not turn CI red). Revisit only if local
coverage ever dips below 100._

_Decided (2026-09-16, plan M15): supply-chain-triggered fuzzing is deferred.
The daily campaign plus the corpus↔seeds guard already bound the risk; a
trigger-on-dependency-PR fuzz would need `pull-requests: write` and secrets
on untrusted branches — cost exceeds benefit until a real supply-chain event
occurs. (Resolves the 2026-09-14 report §f.42 question.)_

_Idea seeds (2026-09-16) — both landed 2026-09-17: pin the dev tools in a
checked-in module (`tools/` with Go `tool` directives; dprint pinned in CI's
`dprint/check` step) and the bump-trace audit trail (one line per
go-error-family bump linking the Dependabot PR and the SHA-verification
evidence — see the compat-matrix section above)._
