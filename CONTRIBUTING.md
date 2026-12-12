# Contributing

Thanks for your interest in contributing to `go-retry`!

## Prerequisites

- **Go 1.27** or later (`go.mod` pins the toolchain version)
- **[golangci-lint](https://golangci-lint.run/)** v2.x (config is committed at
  [`.golangci.yml`](.golangci.yml))

There is no `justfile`, `Makefile`, or `flake.nix` — `go` and `golangci-lint`
are the only tools required.

## Development commands

```bash
go test ./... -race        # tests (always with -race; backoff uses math/rand/v2)
golangci-lint run ./...    # lint (uses the committed .golangci.yml)
go vet ./...               # vet
go -C tools vet ./...      # vet the nested tools module (invisible to root ./...)
./scripts/check-docs.sh    # doc battery: guard tests + dprint + compare-links
# Development tools (actionlint, govulncheck) are version-pinned in the
# nested tools module — install them once per bump, then run by name:
go -C tools install github.com/rhysd/actionlint/cmd/actionlint golang.org/x/vuln/cmd/govulncheck
actionlint -verbose        # workflow schema check
```

The workflow schema check also runs in CI (first step of the `lint` job,
built from the same `tools/go.mod` pin), so invalid workflow YAML fails fast
on the runner instead of surfacing as mysterious job failures.

### Session ritual (maintainers)

`AGENTS.md` ends with a **Session Ritual** checklist — the self-checks every
change set should pass before claiming done (gate order incl.
`golangci-lint config verify`, proving new guard tests fail on their drift,
hash verification for cited evidence, raw test summaries over filtered
tails). Read it once; run it always. Two rituals from it deserve emphasis:

- **Doc battery** — after any documentation edit, run
  [`scripts/check-docs.sh`](scripts/check-docs.sh); it chains the repo-doc
  guard tests (strikethrough rendering, archive verdicts, index consistency),
  the dprint format check, and
  [`scripts/check-compare-links.sh`](scripts/check-compare-links.sh), which
  fails on a malformed or poisoned compare link. CI runs the same check in
  the lint job, so a poisoned link fails the push, not the release.
- **Annotate as you land** — when a change completes an item from a plan or
  status report, the row gets its `done at <hash>` verdict **in the same
  change**, citing only the final hash of the work (never an intermediate
  one). Re-check `git status` immediately before `git add` — the auto-commit
  daemon races explicit commits, and the daemon may also reformat markdown
  (dprint realigns tables) mid-session: re-`view` a file before editing it
  after any formatter or daemon pass.

### Coverage

`reports/` is gitignored (`.gitignore`). Regenerate coverage locally:

```bash
go test ./... -race -coverprofile=reports/coverage.out \
  && go tool cover -func=reports/coverage.out
```

Current statement coverage is **100%**. CI enforces a **95% floor**
(`.github/workflows/ci.yml`, `coverage` job) — keep new code at or above
100% where practical; the floor exists so a hard-to-test edge never blocks
a fix. The canonical coverage claim format is the `go test -cover ./...`
summary line (see `AGENTS.md` → Session Ritual); the `coverprofile` recipe
above is for inspecting per-function detail, not for quoting totals.

### Fuzzing

`FuzzComputeDelayNeverPanics` hardens the delay computation against panics
and negative durations. Run a bounded campaign locally:

```bash
go test -run '^$' -fuzz=FuzzComputeDelayNeverPanics -fuzztime=5m ./...
```

The seven `f.Add` seeds are mirrored in
`testdata/fuzz/FuzzComputeDelayNeverPanics/` — keep seeds and corpus files in
sync (a plain `go test -run '^FuzzComputeDelayNeverPanics$'` exercises the
committed corpus without fuzzing). A daily scheduled workflow
(`.github/workflows/fuzz.yml`) runs a 30-minute campaign in CI; new crashers
land in the committed corpus, not just in seeds.

## Formatting

Formatting is enforced by the lint gate, not by discipline — a drifted file
fails `golangci-lint run` / CI:

- **Go** — the `.golangci.yml` `formatters` section enables `gci`, `goimports`,
  `gofumpt`, and `golines` (max line length 120). Run `golangci-lint run
  --fix` (or let the editor's golangci integration) to auto-format.
- **Markdown / JSON / YAML / Dockerfile** — [dprint](https://dprint.dev) with
  the committed `dprint.json` (the markdown plugin maintains existing line
  wrapping; `CHANGELOG.md` is excluded). Tabs for Go files, 2 spaces for
  YAML/JSON (`.editorconfig`). dprint is a Rust binary, so it is pinned where
  it runs in CI (the `dprint/check` step in `.github/workflows/ci.yml`, with
  an attestation-verified download) rather than in `tools/go.mod`:

  ```bash
  nix run nixpkgs#dprint -- check   # gate: fails on drift
  nix run nixpkgs#dprint -- fmt     # fix drift in place
  ```

  dprint's markdown plugin normalizes emphasis to `_underscores_` (not
  `*asterisks*`) and realigns table columns — when hand-edits introduce
  `*emphasis*` or ragged tables, `dprint fmt` rewrites them; that drift in a
  diff you didn't author is dprint at work, not vandalism.

Run `dprint fmt` immediately after a markdown edit, before the next one: the
auto-commit daemon commits within minutes and pushes, and on 2026-12-12 it
pushed a table that was one cell out of alignment (`a59c1f4`, red lint job)
while the formatted version sat in the next commit.

## Lint policy

The committed [`.golangci.yml`](.golangci.yml) enables the standard default
linters plus ~100 extra ones (`gosec`, `mnd`, `exhaustruct_v5`, `errorlint`,
and many more — see the `enable` list). CI pins the same golangci-lint version
the repo develops against (the version pinned in `.github/workflows/ci.yml`). The following in-source `//nolint:`
markers are **deliberate** — do not "fix" them by removing the marker or
restructuring the code:

- `config.go` (`DefaultConfig`) — `//nolint:exhaustruct_v5`: `OnRetry` and
  `OnExhausted` are intentionally omitted (they are optional callbacks).
- `backoff.go` (`jitterValue`) — `//nolint:gosec`: the jitter source uses a
  weak RNG on purpose; this is jitter, not security-sensitive randomness
  (`mnd` does not fire — the divisor `2` in `computeDelay` is in its
  ignored-numbers).
- `retry_test.go` (`TestDo_DoesNotRetryNonRetryableError`) and
  `options_test.go` (`TestWithIsRetryable`) — `//nolint:errorlint`: the whole
  point of the assertion is the identity comparison `err != rejection`, which
  `errorlint` would otherwise flag.

Duplication needs no marker. art-dupl reports no clone group in this repo —
`buildflow -s art-dupl` and a standalone `art-dupl --show-suppressed` both
come back empty (verified 2026-12-12) — and the three former
`// art-dupl:accept` directives are gone: BuildFlow's step reported the
accepted groups as warnings with the directives in place, so they looked like
a guard and were none. The four context-ending tests (cancel and deadline,
each as a classification and an `OnExhausted` test) share their setup through
the `contextEndingScenario` fixture in `helpers_test.go`
(`canceledDuringBackoffScenario`, `deadlineDuringBackoffScenario`). Extend
that fixture instead of copying a setup into a new test.

`mnd` and `exhaustruct_v5` are excluded from `*_test.go` (see
`.golangci.yml`), where partial struct literals and bare scalars are
legitimate.

The editor's Go LSP can show stale diagnostics; `golangci-lint run ./...` from
the shell is the truth (2026-12-12: three LSP warnings on `citations_test.go`
against `0 issues.` from the CLI).

## Config-disposition guard tests

Deliberate tooling/config decisions are enforced, not just documented:
`dispositions_test.go` pins the interface-typed terminal sentinels, the go pin
on three sides (`go.mod`, the dependency go floor, the version the living
docs state), the structure linter's `flat` preset, and the `lychee.toml`
private-namespace exclude; `workflows_test.go` allowlists remote-action
inputs; `citations_test.go` resolves every `file` (`Symbol`) citation in the
living docs. When a
disposition must change, re-decide it deliberately and update the guard in
the same change — every guard was proven failing on injected drift before
it landed, so a failure means the disposition moved, not that the test is
broken.

Prove a new guard the same way, and never in the live tree: copy the tree
(`rsync -a --exclude .git ./ /tmp/<name>/`), mutate the copy, and run the
guard there with `-count=1`. The auto-commit daemon may commit mid-drill, so a
mutation in the repository itself can become a fossilized broken commit.

## Testing conventions

- External test package (`package retry_test`), split into themed files —
  exercise the public API only.
- Every test calls `t.Parallel()`.
- Counters use `sync/atomic` (`atomic.Int32`), not mutexes.
- Keep delays millisecond-scale (see the `fastConfig()` helper) so the suite
  stays fast; the context-ending tests are the only deliberate exceptions —
  they use `longBackoffConfig()` (`5s` initial delay) so the context ends
  during the backoff wait, never during an attempt.

See [`AGENTS.md`](AGENTS.md) for the deeper architectural context (the
`error-family` dependency, the no-CQRS/no-OTel boundary, control flow of `Do`).

## How to contribute

1. Fork the repository and create a feature branch.
2. Make your change with tests; keep coverage at 100%.
3. Ensure `go test ./... -race`, `golangci-lint run ./...`, and `go vet ./...`
   all pass (CI runs all three plus the 95% coverage floor).
4. Keep the [no-CQRS / no-OTel boundary](doc.go) — features needing CQRS message
   types or OpenTelemetry belong in `go-cqrs-lite/middleware/v4`, not here.
5. Submit a pull request.

## Reporting issues

Please use [GitHub Issues](https://github.com/larsartmann/go-retry/issues) to
report bugs or request features.

## CHANGELOG entries

User-visible changes (API, behavior, error messages, guarantees, CI-visible
tooling) get a `[Unreleased]` entry. Pure docs fixes (typos, reformatting)
and internal status/planning files do not. Doc changes that alter documented
behavior or guarantees (README snippets, godoc examples) **do** get an entry.

## Release notes

Bodies live **GitHub-only** (decided 2026-09-13): composed at release time
from the matching `CHANGELOG.md` section — a curated, user-focused summary,
not a copy. The shape that worked for v0.6.0/v0.6.1:

1. `# vX.Y.Z` heading.
2. One-line classification opener: what kind of release, "no API changes —
   everything from vX.Y.Z keeps working", and the exact `go get` command.
3. Sections by audience, most important first (`User-visible`, `Documentation`,
   `Guarantees pinned by new tests`, `CI & tooling`) — only the sections that
   have content.
4. `**Full changelog:**` compare link (`vPREV...vNEW`).

Pre-tag ritual additions to the `go-release` Phase 4 gate: local
`govulncheck ./...` (first exercised at v0.6.1: no vulnerabilities),
`go mod tidy` producing no diff at the tag, and
`./scripts/check-compare-links.sh` after any CHANGELOG link edit
(proven to fail on a poisoned link before it counted as a guard).

Post-push verification ritual: proxy `go list -m -versions` shows the tag;
clean-room `go get` in a scratch module; the canonical
`pkg.go.dev/github.com/larsartmann/go-retry` page renders the new version
(the `/fetch` trigger URL may 404 while indexing — the page is the truth);
tag-CI run green.
