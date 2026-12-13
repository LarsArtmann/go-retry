# Engineering Notes

Long-form narratives behind the compressed gotchas in `AGENTS.md`. Each section
is the single detailed source for its topic; `AGENTS.md` carries only the
one-line summary and points here. Read a section before acting on its topic.

## The go-directive pin and the BuildFlow fight

The module pins `go 1.27` in `go.mod` (major.minor, no patch), re-pinned
deliberately on 2026-12-11 (history: "The 2026-11-04 errorfamily bump, kept"
below). Everything states that floor: the README, FEATURES, CONTRIBUTING, the
CHANGELOG, and the guard test `TestModuleGoDirectiveStaysPinned` (proven
failing on drift before it landed). CI resolves the toolchain from `go.mod`
itself, so the directive is load-bearing, not cosmetic.

BuildFlow's `go-mod-update` step used to bump the directive to the installed
toolchain's minor unconditionally — that policy silently re-lost the former
`go 1.26` pin three times (the guard test caught each one). From 2026-10-08
the repo carried a `.buildflow.yml` skip for it; on 2026-10-27 the owner
decided the repo should need no BuildFlow config at all, so the file and its
guard tests were removed and the behavior was filed upstream instead
(LarsArtmann/BuildFlow#77, linked in `ROADMAP.md`). **Upstream fixed it the
next day** (closed as completed 2026-11-04), and the fix is in the deployed
binary: `determineGoLineTargets` at BuildFlow `b4156bb` never edits a go line
below the installed toolchain unless a repo opts in through
`tool_options.go-mod-update.bump_go_directive`, and a scratch module
declaring `go 1.26` under a 1.27 toolchain kept it through
`buildflow -s go-mod-update --fix`, in patch and in minor mode (2026-12-12).
No newer toolchain re-arms the writer. What still moves the directive is Go
itself: a dependency whose floor is higher makes `go get` raise the main
module's line (that is how `047d55a` lost the pin). When the guard trips, that
is a re-pin decision, not a repair: update every doc that states the pin in
the same change, or pin the dependency back. Dependabot (weekly, gomod at `/`
and `/tools`) was meant to be the primary dependency-update surface, but its
last four PRs were closed unmerged while the same bumps landed through daemon
commits (the policy is an open question in `ROADMAP.md`); intentional bumps
happen through the release flow with the docs re-pinned in the same change.
Never "fix" a red `TestModuleGoDirectiveStaysPinned` by updating the
constant alone.

`go-mod-update` was not the only writer: the `go-structure-linter` tool's
`go-version` repair rule also bumped the directive ("go.mod specifies Go
1.26, but Go 1.27 is available", error-severity, so it tripped the findings
gate too). Caught on 2026-10-08 by watching go.mod during a full `--fix` run
and correlating the flip timestamp with the pipeline's step log — every
BuildFlow gomod step was exonerated individually first, so the writer was
hiding in a tool whose name suggests structure-only checks. The repo carried
a `.go-structure-linter.yaml` suppression for `go.mod` until 2026-12-12:
upstream made the rule detect-only ("the pin is repo policy", no auto-fix),
and the deployed binary (`76ca1085`) was verified silent at an equal minor
by running it with the suppression removed (no `go-version` finding), so the
suppression was deleted (T84). A newer toolchain now surfaces there as a
warning, which is the signal to re-check the pin deliberately. When a file
flips between runs, bisect steps AND check repair-only rules in non-obvious
tools.

The `tools/` nested module declares `go 1.27` as well (since the 2026-11-29
fleet sweep, commit `6aa2551`; before that a dep-forced, patch-form `go
1.26.0`). Its six `golang.org/x/*` dependencies declare `go 1.26.0` floors,
below the directive, so `go mod tidy` no longer re-raises it and the former
patch-floor flip-flop (a `--fix` run flattening `go 1.26.0` to `go 1.26`, the
documented BF2 class) has nothing to strip. No `go.mod` in this repo carries a
patch-form floor anymore, so BuildFlow's patch-floor rewriters (default filed
upstream, links in `ROADMAP.md`) are moot here. If the x/* stack is ever
bumped past `go 1.27`, `go mod tidy` raises the tools directive with it: that
is the nested module absorbing a tool floor so the library's pin does not
move.

## Sentinel errors are typed `error`, not `*errorfamily.Error`

The three terminal sentinels (`ErrExhausted`, `ErrCanceled`,
`ErrDeadlineExceeded`) are declared `var X error = errorfamily.NewInfrastructure(...)`.
The interface type is the erraudit sentinel pattern: with a concrete
`*errorfamily.Error` type, erraudit flags every `errors.Is(err, ErrX)` call
site as `legacy_is` because the second argument is not recognized as a
sentinel value. Do not narrow the declarations back to the concrete type; if
erraudit findings reappear on these call sites, check the declaration type
first.

## The go-auto-upgrade lo.Map suggestion is a deliberate non-fix

`go-auto-upgrade` (stdlib2lo migrator) suggests replacing a manual
transform-and-append loop in `fuzzCorpusValues` (`fuzz_test.go`) with
`lo.Map`. The suggestion is sound Go advice in general but wrong here: this
library's design contract is dependency-lightness, `go-error-family` is the
sole external dependency, and adopting `samber/lo` for one three-line test
loop would land a new require
line in the module every consumer resolves. The finding is warning-severity
and does not trip the findings gate. If it ever becomes an error, revisit the
disposition (skip the step or adopt lo deliberately), do not suppress blindly.
The same disposition covers the two `lo.SliceToMap` suggestions on
`citations_test.go` (`declaredNames`), reported since the citation guard
landed on 2026-12-12.

## go-structure-linter: the flat preset is deliberate

`.go-structure-linter.yaml` selects `presets: [flat]`. go-retry is a
single-package library whose package lives at the repo root by design;
`internal/` would make it unimportable by consumers entirely, and `pkg/`
would churn the import path for zero benefit. The `root-package-files` and
`internal-directory` findings this disables are false positives for this
layout. Do not "fix" them by moving files, and do not delete the config file;
`TestStructureLinterKeepsFlatPreset` (`dispositions_test.go`) fails when the
preset goes missing.

The linter's `examples-directory` rule flags a file named exactly
`example_test.go` and recommends an `examples/` directory. That is wrong for
godoc examples: `Example` functions render on `pkg.go.dev` only from the
package's own test files, so an `examples/` package would remove them from
the documentation. The examples therefore live in `examples_test.go`, a name
the rule does not match (both names probed against the deployed binary on a
scratch copy on 2026-12-12). Do not rename the file back to the singular.

## lychee: private-repo links are excluded, not authenticated

`lychee.toml` excludes `https://github.com/larsartmann/.*` (case-insensitive).
Markdown in this repo links private LarsArtmann repositories, which 404 under
unauthenticated link checks, and the fleet-wide authenticate-vs-exclude policy
is undecided — so this repo excludes the namespace instead of requiring
`GITHUB_TOKEN` in every environment. If the fleet picks a policy, revisit.

## Jitter is additive, not symmetric, and hard-capped

`computeDelay` adds `rand.Int64N(half)` on top of the capped exponential delay
and then caps the sum at `MaxDelay`, so the actual wait lands in
`[base, min(base * 1.5, MaxDelay)]` — never above `MaxDelay`. The cap applies
to the jittered sum: capping before jitter would let real sleeps reach 1.5x
`MaxDelay` while the docs promise a hard cap. Tests that compare two sampled
delays can be flaky for this reason; the existing exponential-growth test
verifies the formula, not sampled values. Follow that pattern.

The jitter strategy question closed in v0.7.0: `JitterAdditive` (zero value =
the historical default, byte-identical) and `JitterNone` (deterministic) are
`WithJitter` options only, never `Config` fields. `Full`, `Equal`, and
`Decorrelated` strategies are recorded ROADMAP follow-ups — no constants exist
for them, and an unknown strategy value falls back to additive by design. Do
not re-propose `Jitter`/`JitterStrategy` as a public `Config` field, and do
not add the deferred strategy constants without implementing them.

## Remote-action inputs: the allowlist is keyed by SHA

actionlint validates workflow schema, not remote-action inputs — the runner
silently ignores unknown `with:` keys. `TestRemoteActionInputsAreAllowlisted`
(`workflows_test.go`) closes that gap: every `with:` key is checked against
allowlists verified from each action's `action.yml` at the pinned SHA, and the
allowlist is keyed by `action@SHA`, so a re-pin fails the test until the
inputs are re-verified (an upstream input rename can no longer pass silently).
The parser is fail-closed on YAML shapes it cannot attribute (flow mappings,
anchors, merge keys).

Re-verification flow, proven 2026-09-13, 2026-10-08 (the
`actions/upload-artifact` re-pin to `cf430e030ddbb5b0abf93d22962f4752f3646cd9`,
tag `v7.0.2`), and 2026-12-11 (`actions/setup-go` v7.1.0 to
`d8cbb8045d7f43706b9177cceb36c1f91a6644d5`, inputs identical to v7.0.0;
`dprint/check` v2.7 to `84bad67496489d795764b52b60d0667746b2961f`, one new
input `cache-save`; the v7.0.0 and v2.5 entries were pruned in the same
change): fetch the pinned commit's `action.yml` by SHA —
`gh api "repos/<owner>/<repo>/contents/action.yml?ref=<sha>" --jq .content | base64 -d`
— diff its inputs against the repo's `with:` usage, update
`actionInputAllowlist` under the new `action@SHA` key in the same change, and
post the evidence. Annotated-tag pins may be re-pinned by Dependabot to the
peeled commit (zero code change — tag object to the same commit).

## Dependabot PRs are an expected supply-chain surface

Configured weekly (`dependabot.yml`: gomod at `/` and `/tools` +
github-actions). Review flow that works: fetch each pinned commit by SHA from
upstream (content-addressed — the hash proves what will run), read its
`action.yml` inputs, diff against this repo's `with:` usage (the
`workflows_test.go` allowlist fails on unknown keys — update it in the same
change), post the evidence, merge. The gomod watcher never edits the `go`
line of its own accord, but a bumped dependency whose floor exceeds it drags
it up (native Go behavior — how `go-error-family` v0.12.0 re-pinned this
module on 2026-10-15 and 2026-11-04), so a dependency floor above the pin is
a decision, never a routine merge. go-error-family bumps additionally get one
line in the `ROADMAP.md` bump trace when they merge. Note: BuildFlow's
`go-mod-update` step is no longer skipped here (the repo-level config went on
2026-10-27; see the go-directive section), so a `buildflow update`/`--fix`
run needs the same review as a Dependabot PR.

## setup-go's version manifest lags go.dev

A fresh Go patch release can resolve `go-version-file`/`go-version` to the
previous patch, while Go's own toolchain switching downloads the exact version
regardless — a tag-CI run can then disagree with the local toolchain. Fix when
it bites: pin `GOTOOLCHAIN: go1.27.x` at job or workflow level (go-release
skill Phase 4; verified against the skill source 2026-09-16).

## nolint markers are deliberate

The `//nolint:` directives in this repo are deliberate, and the referenced
linters are enabled in `.golangci.yml`: `exhaustruct_v5` on `DefaultConfig`
(optional callbacks omitted), `gosec` on the jitter line (weak rand is
intentional and safe here; `mnd` does not fire — `2` is in its
ignored-numbers), and `errorlint` on the identity comparison in
`TestDo_DoesNotRetryNonRetryableError` (the whole point of the assertion is
`err != rejection`). Removing any marker produces a real finding; a renamed
linter marker silences nothing. Sweep markers whenever linters are added or
renamed.

## Never cite line numbers in prose docs

Own-file citations rot on the next insertion above them (this happened twice:
the T10 const block shifted every citation in FEATURES/DOMAIN_LANGUAGE within
a day). Cite by function/type name only (`retry.go` (`Do`)); function names
are unique in this package, so nothing is lost. The same applies to dependency
sources: no `classify.go:NN` refs into `go-error-family` — cite the symbol
(`Classify`, `IsRetryable`) and, when precision matters, the dependency
version from `go.mod`.

## BuildFlow health-check tools: only dprint and lychee apply here

`buildflow doctor` checks ~50 tools across every ecosystem it supports; most
show as unavailable in any single repo. For this Go library exactly two are
applicable, and both are now satisfied: `lychee` (the link-scan step —
installed 2026-10-08 via `nix profile install nixpkgs#lychee`, first real scan
green: 75 links, 0 errors, 26 excluded by the private-namespace rule) and
`dprint` (the format gate — installed the same day; note the local profile
floats with nixpkgs, currently 0.60.1, while CI pins 0.57.4 in `dprint/check`
— the recorded float-posture question in ROADMAP covers this). Everything else
unavailable (bandit, cargo-*, ruff/mypy/pytest, jest/tsc/vue/svelte, prettier,
eslint, knip/madge/c8, protolint, hadolint, shellcheck, markdownlint, gci,
vulnix, …) targets languages or gates this repo does not have; their absence
is a disposition, not a gap. Re-audit only if a BuildFlow step for one of them
starts appearing in this repo's runs.

## erraudit stays a local gate, not a CI step (2026-10-08 disposition)

The natural home for an erraudit CI gate is the pinned `tools/` module, but
the binary (`github.com/larsartmann/erraudit`, verified
`v0.5.1-0.20260922174106-1c6809adf02e`) declares `go 1.27`. Pinning it would
drag `tools/go.mod` off its deliberate patch-form `go 1.26.0` story (six x/*
deps), silently retire the `respect_patch_floor` disposition by floor-rise
instead of by need, and add a toolchain download to every lint job — a
Verschlimmbesserung against the go-pin war's clarity. The regression that
motivated the step (terminal sentinels retyped to a concrete type) is already
CI-guarded by `TestTerminalSentinelsStayInterfaceTyped`, and every full
`buildflow` run executes the erraudit step locally, where the binary is
installed. Revisit when erraudit ships a go-1.26-compatible or stable
release. **Update 2026-12-11:** the `go 1.27` re-pin voided the floor
objection — `tools/go.mod` and the CI toolchain are at 1.27, so pinning
erraudit now moves no directive and needs no extra toolchain download; the
pseudo-version pin (no stable release) is the remaining blocker, and the
local-gate disposition stands until one exists. Until then the working
invocation is
`erraudit lint ./... --type legacy_as` (exits 0 on root and `tools/`).
**Measured 2026-12-12** (binary `d86e6a2`): the local gate prints nothing in
the default, `--type legacy_as` and `--type-aware` modes; the six sentinel
`errors.Is` advisories `--type-aware` used to report are gone, and which of
the test-file split and the newer binary removed them is no longer
traceable. BuildFlow's erraudit step is the only surface that still speaks:
two warnings on `retry.go` (`contextEnded`), both the documented design.
`generic_return` objects to the bare `error` return, which the signature
needs because the function answers with one of two terminal sentinels.
`stdlib_constructor` objects to the `fmt.Errorf("%w; last attempt: %w")` link
between the terminal and its two causes: go-error-family v0.12.0 models one
cause per error (`WithCause` replaces it, `Unwrap` returns one error, and
`Compose` is `errors.Join` underneath), so a context error and a last-attempt
error can only both stay reachable through a stdlib join. Both are accepted;
revisit when go-error-family grows a native multi-cause constructor.

## File-by-file map (moved out of AGENTS.md 2026-10-27)

AGENTS.md is length-capped by `go-structure-linter` (`agent-config` rule,
maximum 220 lines — the file is injected into every AI session and must stay
concise), so the per-file responsibility table lives here. Budget it at 219
`wc -l` lines: the deployed BuildFlow step (`b4156bb`) counts one line more
than `wc -l` and reported 221 for a file of 220 (reproduced 2026-12-13 on a
clone of `2710976`; the standalone linter at `bdf521e4` passes that file).
The test files are themed (split 2026-12-12 so that every file stays under
the 350-line cap the file-size check enforces); all of them are in the
external `retry_test` package.

| File                           | Responsibility                                                                                                                                                                                                     |
| ------------------------------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| `retry.go`                     | `Do` + generic `DoWithValue` (the loops), `awaitBackoff`, `nextDelay`, `contextEnded`, `promoteLastAttemptCode`, the sentinels `ErrExhausted`/`ErrCanceled`/`ErrDeadlineExceeded` and their code/message constants |
| `backoff.go`                   | Delay computation: `Backoff`, `ComputeDelay`, the panic-proof `computeDelay`, `jitterValue`                                                                                                                        |
| `config.go`                    | `Config` struct, `DefaultConfig()`, `FromPolicy()`, `Validate()`                                                                                                                                                   |
| `options.go`                   | `Option` funcs (`WithIsRetryable`, `WithDelayFunc`, `WithOnRetry`, `WithExhausted`) + `JitterStrategy` (`JitterAdditive`, `JitterNone`)                                                                            |
| `doc.go`                       | Package doc stating the no-CQRS/no-OTel boundary                                                                                                                                                                   |
| `retry_test.go`                | The loop's contract: success, retries, exhaustion, non-retryable errors, the attempt counter, invalid config                                                                                                       |
| `context_test.go`              | Context endings (cancel, deadline, pre-canceled) and nested loops                                                                                                                                                  |
| `promotion_test.go`            | Last-attempt code promotion on terminal errors                                                                                                                                                                     |
| `callbacks_test.go`            | `OnRetry`, `OnExhausted` and `DelayFunc` behavior                                                                                                                                                                  |
| `options_test.go`              | Options tail, field and option coexistence, the `With*` constructors                                                                                                                                               |
| `value_test.go`                | `DoWithValue`                                                                                                                                                                                                      |
| `backoff_test.go`              | `Backoff` and `ComputeDelay` (cap, panics, saturation) and `BenchmarkComputeDelay`                                                                                                                                 |
| `fuzz_test.go`                 | `FuzzComputeDelayNeverPanics`, the corpus-mirror test and its seed parser                                                                                                                                          |
| `jitter_test.go`               | `WithJitter` and `WithRandomSource`                                                                                                                                                                                |
| `config_test.go`               | `DefaultConfig`, `FromPolicy`, one `Validate` case                                                                                                                                                                 |
| `examples_test.go`             | The ten runnable godoc examples                                                                                                                                                                                    |
| `stress_test.go`               | The timer-versus-cancel stress harness                                                                                                                                                                             |
| `helpers_test.go`              | Shared fixtures: `fastConfig`, the `longBackoffConfig` context helpers, call counters                                                                                                                              |
| `dispositions_test.go`         | Disposition guards: interface-typed sentinels, the go pin (`go.mod`, the go-error-family floor, the living docs' stated version), `lychee.toml` private-namespace exclude (each proven failing on drift)           |
| `docs_test.go`                 | Markdown scanners and the repo-wide gates (strike rendering, table code spans)                                                                                                                                     |
| `archive_test.go`              | Archive gates: every archived report item carries a verdict; the status index covers the archive                                                                                                                   |
| `workflows_test.go`            | Input-allowlist guard: every pinned `uses:` action's `with:` keys checked against allowlists verified from action.yml at each SHA                                                                                  |
| `tools/`                       | Nested module pinning dev tools via Go `tool` directives                                                                                                                                                           |
| `.go-structure-linter.yaml`    | `flat` preset — single-package library at repo root by design                                                                                                                                                      |
| `lychee.toml`                  | Link-check excludes: private LarsArtmann repos 404 unauthenticated                                                                                                                                                 |
| `.golangci.yml`                | Lint config: standard defaults + ~100 extra linters; `mnd`/`exhaustruct_v5` and friends excluded from `_test.go`                                                                                                   |
| `.github/workflows/ci.yml`     | Push-to-`master` and PR CI: vet (root + `tools/`), race tests, govulncheck, 95% coverage floor, actionlint, CHANGELOG compare links, dprint check, golangci-lint                                                   |
| `.github/workflows/fuzz.yml`   | Daily 03:17 UTC 30-min fuzz campaign; crash-corpus artifact on failure                                                                                                                                             |
| `.github/workflows/stress.yml` | Daily 04:33 UTC 10-sweep shuffled race suite (`-count=10`); per-push CI stays `-count=1` — the 2026-10-08 select-race flakes were invisible at 1 and reproducible at 10                                            |
| `testdata/fuzz/...`            | Committed fuzz corpus (mirrors the `f.Add` seeds)                                                                                                                                                                  |
| `docs/engineering-notes.md`    | Long-form narratives behind the compressed AGENTS.md gotchas                                                                                                                                                       |
| `docs/status/`                 | Point-in-time session reports; resolved ones annotated inline, moved to `docs/status/archived/` (index: `docs/status/README.md`)                                                                                   |

## The 2026-10-15 errorfamily bump that broke the go pin (restored 2026-10-27)

An auto-committed dependency sweep landed `go-error-family` v0.12.0 and a
`go 1.27` directive on 2026-10-15 (commit `0f61e18`). v0.12.0 declares
`go 1.27`, and a dependency's floor forces the module directive up — exactly
the silent re-pin `TestModuleGoDirectiveStaysPinned` and
`TestErrorFamilyFloorStaysWithinGoPin` exist to catch. Both guards sat red on
master for 12 days (the fossilized-red-state class the ROADMAP open question
tracks; the no-pre-commit-hook decision means nothing blocked the daemon's
commit). The restore to v0.11.0 loses nothing: v0.12.0's only change is a
nil-receiver `Unwrap` guard this package never exercises, and Go requirements
are minimums — consumers wanting v0.12.0 still resolve it via MVS while this
module keeps its `go 1.26` floor for retry-only consumers. Re-adopt a newer
go-error-family only as a deliberate re-pin with the full doc sweep the
guards demand. That re-pin happened on 2026-12-11 (next section).

## The 2026-11-04 errorfamily bump, kept: the 2026-12-11 re-pin to go 1.27

The `go 1.26` pin lost to a third daemon bump, and this time the loss was
ratified instead of reverted:

- 2026-11-04 — daemon auto-commit `047d55a` landed `go-error-family` v0.12.0
  and a `go 1.27.3` directive (v0.12.0 declares `go 1.27`; a dependency's
  floor forces the module directive up). Dependabot PR #4 had proposed the
  same bump, go line included, and was closed unmerged. 2026-11-10
  (`a3ed997`) normalized the directive to `go 1.27`.
- 2026-11-29 — the owner's fleet-wide sweep ("build: declare go 1.27 and move
  first-party dependencies to their go 1.27 tags", `6aa2551` here) set
  `tools/go.mod` to `go 1.27`. The first-party stack (go-error-family,
  go-cqrs-lite, httputil, go-appkit) sits on `go 1.27`.
- 2026-11-04 → 2026-12-11 — both pin guards sat red on master for 37 days
  (the fossilized-red class again; the red-master alarm is still open as
  TODO T78).
- 2026-12-11 — the guards and every doc that states the pin moved to
  `go 1.27`, closing the ROADMAP "go-pin endgame" question in favor of the
  re-pin. Holding 1.26 would have meant downgrading `go-error-family` to
  v0.11.0 against the whole fleet.

Nothing else rode along: v0.12.0's only root source change is a nil-receiver
guard on `Unwrap` (plus its test), diffed against v0.11.0 on 2026-12-11.
What the guards protect is unchanged in kind: the directive stays `go 1.27`
(major.minor) and the dependency floor stays at or below it. A future move
(Go 1.28) is a fresh owner decision that repeats this sweep: both guard
constants, every doc that states the pin, the ROADMAP decided record, a
CHANGELOG entry.

## Small verified facts (2026-10-27 docs-health pass)

- **The go-cqrs-lite consumer bump hash is `065b2e9c5`** (2026-10-09): the
  commit in that repo's `middleware/` module that pinned
  `github.com/larsartmann/go-retry v0.8.0`, closing the ledger gap the
  2026-10-09 02:14 report flagged as §b5/§f13.
- **The root-level `reports/` directory is the gitignored local coverage
  output** (`.gitignore` `reports/`); it holds `coverage.out` written by the
  local battery. It is a scratch dir by design, not a ghost — do not document
  it further or commit it.
- **The nightly stress workflow was the red-master alarm.** Its scheduled
  runs failed every night 2026-10-22 → 10-27 (04:4x UTC) on the two pin
  guards — faithfully reporting the fossilized red master nobody watched.
  Master went green again with the 2026-10-27 pin restore (CI runs
  40571159852 / 40572338572); the first post-restore stress run (2026-10-28
  04:33 UTC) is the expected green.
- **`.buildflow.yml` and its two BuildFlow disposition guards are gone
  (owner decision 2026-10-27: no repo-level BuildFlow config).** The daemon
  deleted the file once mid-report (`7d19442`); the ~21:02 working-tree
  deletion that day was the owner's own order (briefly restored from HEAD by
  a parallel session before the decision landed), and the removal then landed
  for good together with `TestBuildflowDispositionsStayCommitted` and
  `TestArtDuplAcceptDirectivesStayHonored`. The pin-blind `go-mod-update`
  go-line bump is filed upstream (LarsArtmann/BuildFlow#77) — until it
  lands, `buildflow update`/`--fix` may re-lose the go pin: the pin guards
  trip, and the restore ritual in "The go-directive pin and the BuildFlow
  fight" applies. The accept directives the second guard covered are gone
  too — see "The art-dupl accept directives guarded nothing" below.

## The art-dupl accept directives guarded nothing (removed 2026-12-12)

From 2026-10-27 the four context-ending tests carried three
`// art-dupl:accept <hash>` directives, documented as reviewed clones whose
hash drift would bring the findings back. Measured 2026-12-12 on a scratch
copy of `4948586`, the last tree that had the directives:

- **BuildFlow's step never read them.** `buildflow -s art-dupl` reported all
  three clone groups there — six warnings, two instances each — with the
  directives in place.
- **The standalone tool hides the clones, not the directives.** `art-dupl
  --plumbing -q` (version `dev`) printed nothing, and `--show-suppressed`
  listed the same six ranges with the directives, without them, and with
  `--no-accept-directives`: the actionability and test-threshold filters
  decide, the markers do not.
- **A stale directive is indistinguishable from a valid one.** With one hash
  byte flipped (`7d45cdfa9d182cdX`) both tools produced byte-identical
  output to the intact tree; there is no dead-directive report.

A marker that changes no output is not a guard, so the clones and the markers
went together: the tests now open through `helpers_test.go`
(`contextEndingScenario`), whose `run` builds the ending context and runs the
always-failing retry. BuildFlow's step and the standalone `--show-suppressed`
scan have both been empty since. The warnings-do-not-gate stance is unchanged
(no repo-level BuildFlow config, owner decision 2026-10-27); what changed is
the baseline, which is now zero art-dupl warnings, so the next one is a real
review item. Rule: remove a clone with a fixture or a table-driven test, or
accept the warning in writing — never with an accept directive.

## Moving declarations between files: keep every step checkable

The 350-line cap of the file-size check split `retry.go` and the 2571-line
`retry_test.go` on 2026-12-12. A move pasted by hand can drop a doc comment,
a blank line or a stray helper, and the auto-commit daemon would fossilize
the gap within minutes, so each step below proves itself before the next one
starts. Repeat in this order:

1. **Move whole declarations with a program.** Cut at declaration
   boundaries — doc comment through closing brace — and write the source and
   the target from the same read; a moved declaration must arrive
   byte-identical.
2. **Prove conservation before compiling.** The declarations of the outputs,
   taken together, must equal the input's (name, kind, byte length); a
   dropped or duplicated helper fails this check, not a review.
3. **Set the imports mechanically.** `goimports -w` on every touched file,
   then `go vet ./...`: the split touched both the package and its external
   test package, and both must compile.
4. **Rename load-bearing names back-to-back.** The examples were first
   written to `example_test.go` and renamed to `examples_test.go` in the same
   change, because the structure linter's `examples-directory` rule flags
   exactly that singular name (the plural is not matched). Two commits
   would have left a red one in between.
5. **Sweep the citations in the same change.** About fifty `file` (`Symbol`)
   citations in the living docs named the old files: the CHANGELOG was
   repointed by a scratch program (29 rules), the rest by hand.
   `citations_test.go` (`TestFileCitationsResolve`) now fails on the next
   stale one.
6. **Re-run the gates that see file shapes.** The file-size check, the
   BuildFlow `art-dupl` step (a split can expose clones a long file hid), the
   BuildFlow `go-structure-linter` step, and the doc battery.

## Releases: order and scan toolchain

Two things every release since 2026-10-27 had to be re-derived from memory
are now one bullet in AGENTS.md ("Releases", and the `govulncheck` item of the
gate order). The reasons live here.

**The order exists because three checks depend on things created earlier in
the same cut.**

1. Cut the CHANGELOG first: the release notes are composed from its new
   section, so a missing entry is a missing note.
2. Run the Go battery before anything is tagged; a tagged tree is history.
3. Let the commit land (the daemon commits within minutes), then create the
   local annotated tag.
4. Only then run `./scripts/check-docs.sh`: the compare-link script needs
   both tags of every pair locally, so the doc battery fails before the tag
   exists. This is the chicken-and-egg that cost the 2026-10-27 cut a second
   pass.
5. CI must be green on the exact tag commit before the tag is pushed; with
   the daemon pushing master on its own schedule, verify the run against the
   commit the tag points at, never against "latest".
6. After the push: proxy `.info` hash, a clean-directory `go get`, a consumer
   smoke build, then the GitHub Release, then the inline annotations.

**Scan under the newest patch of the pinned minor.** The 2026-10-27 cut's
first `govulncheck` ran under the locally installed go1.26.8 and reported five
stdlib vulnerabilities that go1.26.9 had already fixed; `GOTOOLCHAIN` pinning
the newest patch made them disappear. A stale local toolchain manufactures
CVE noise on a public module; the scan is a check of the code against the
current stdlib, not against whatever the machine has.

**A raised minimum Go version is a minor bump.** v0.9.0 is the last release
that builds on a `go 1.26` module (the inventory and the drill are under
"Known consumers" in `ROADMAP.md`).

## Editing the living docs: pre-flight, verify, format

Three rules, each learned the hard way in this repository.

- **Pre-flight new lines before they land.**
  `docs-gates freshness . --pre-flight` reads the candidate lines from stdin
  and reports which historical report items they would flip, in either
  direction: a new line can push a frequent token over the generic threshold
  and turn an item that passed by overlap into an unharvested one. It needs
  the pre-edit tree, so run it before writing; for lines that already landed,
  run it in a scratch copy of the last commit without them
  (`git archive <commit> | tar -x -C /tmp/<dir>`). A flip it reports is
  resolved by an explicit verdict on that report item, never by rewording
  the item. The pre-flight also drops its ledger,
  `.docs-gates-preflight.json`, into the repo root. `.gitignore` lists it
  since 2026-12-13, one daemon commit too late: `dcea2b8` committed the file
  before the entry existed, and it was trashed right after.
- **Verify, then write.** Every claim about a tool, a version or another
  repository gets its check before the sentence is written: read the source
  at the deployed commit, run the drill in a scratch module, or read the
  log. Two claims of the 2026-12-11 session went in first and were softened
  after the check found the opposite.
- **Format at once.** The auto-commit daemon commits within minutes and
  pushes. On 2026-12-12 it pushed `docs/engineering-notes.md` between an
  edit and its `dprint fmt`: one table cell sat one space out of alignment,
  the lint job of `a59c1f4` went red on GitHub, and the formatted file was
  already in the next local commit. `nix run nixpkgs#dprint -- fmt` belongs
  immediately after every markdown edit, before the next edit starts.

## Archiving status reports: what the tools do and refuse (2026-12-13 pass)

The 2026-12-12/13 pass annotated and archived the five open reports and
brought the docs-gates battery to ten green gates. What it taught about the
two programs, so the next pass does not rediscover it:

- **Two strict row gates, two programs.** The writer has no `rows --strict`:
  it reads `--strict` as a file name and exits 1 with `open --strict: no
  such file or directory`. The strict gate is `docs-gates rows --strict
  <file>` (the writer's alias is `check-rows --strict`); the bare-row gate is
  `docs-gates rows --bare <file>` (`bare-rows`). Both are for reports about
  to be archived only: the archive holds pre-canon files whose `§a` tables
  were never struck, and both gates report those by design.
- **The writer refuses some shapes instead of guessing.** `prose` refuses an
  item whose own continuation line contains two tildes in a code span (it
  reads them as an existing strike) and reports `continuation line N already
  annotated`; append a verdict line by hand there. A `v` value is rendered as
  `done — <value>`, a leading `done` in the value is dropped, and on a
  multi-line item the verdict follows the first line's strike.
- **A verdict needs one of the gate's marker words outside the strike:**
  `done`, `resolved`, `routed`, `superseded`, `fixed`, `adopted`, `decided`,
  `verified`, `won't implement`, `not-do`, `duplicate`, `struck`, `moot`,
  `no longer`. "Accepted limitation", "standing practice" and "closed" are
  true dispositions the gate cannot read: 12 struck items carried them and
  were reported as `A/evidence`.
- **Only a strike closes an item for the archive verb.** A routed arrow is
  checked, not exempt: its quoted title must exist in the living doc, and
  `docs-gates archive` skips a report whose `§f` still has an unstruck row,
  so this repository's reports move by hand. The ritual and the arrow rules
  are in `docs/status/README.md`.
- **Format, then gate again.** The sequence is annotate, `rows --strict`,
  `dprint fmt`, `rows --strict` again: the formatter re-pads every table it
  touches. One archived line had lost the opening backtick of a code span at
  its first commit, and dprint stripped the spaces around the span again on
  every pass until the backtick was restored.
- **A report's clock times are CET; the GitHub API answers in UTC.** The
  2026-12-13 05:07 report and a `TODO_LIST.md` row said the origin CI went
  red at 20:35; that was the run's `createdAt` in UTC, which is 21:35 CET,
  and its lint job failed at 21:37 CET. Stamp the zone on every time copied
  from `gh`, and prefer the job's completion time over the run's creation
  time.
