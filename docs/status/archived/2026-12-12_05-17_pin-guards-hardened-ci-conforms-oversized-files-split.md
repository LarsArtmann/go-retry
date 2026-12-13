> **Live remainder:** archived 2026-12-13 by the cadence ritual. All open rows
> were verified harvested/routed at archive time (freshness --audit-all +
> routing + annotate green over the corpus). Owning sections: `TODO_LIST.md`
> (§f rows 6, 21, 33–43 and §g.3 — rows T52, T53, T60, T78–T80, T85–T90, T97)
> and `ROADMAP.md` Open questions (§f rows 22, 45, 46) and raw ideas (§f
> row 27).

# Status 2026-12-12 05:17 — pin guards hardened, CI conforms to the fleet policy, oversized files split, doc citations stale

**Created:** 2026-12-12 05:17 · Crush (glm-5.4) session · backlog basis: this
session's run plus the §f table of the 2026-12-11 report.

Session scope: continuation of the 2026-12-11 session under the owner's
standing instruction (break the pending work into steps, execute and verify
them one at a time, keep going until everything works), interrupted by the
owner's status order right after the file split was verified. Steps A to D
of the nine-step plan ran; E to I did not. Nothing outside that plan was
researched.

**Verified here** (commands run in this session; exit codes read from the
shell):

- Guard baseline: the four guards run together with `go test -count=1 -run`
  and a pattern naming `TestModuleGoDirectiveStaysPinned`,
  `TestErrorFamilyFloorStaysWithinGoPin`, `TestRemoteActionInputsAreAllowlisted`
  and `TestLivingDocsStateThePinnedGoVersion` → PASS (four tests, six
  subtests).
- Guard drills, each run in a scratch copy (`rsync` of the tree to
  `/tmp/go-retry-drill`; the mutations never touched the repository).
  `/tmp/go-retry-drill-B.sh` → 12 checks, 0 unexpected:
  - README changed to `Go 1.26` → FAIL `README.md states go 1.26, want go
    1.27`.
  - README sentence deleted → FAIL `no longer matches … the guard is blind`.
  - one of the two `.go-structure-linter.yaml` mentions changed → FAIL.
  - `go mod edit -go=1.27.4` → FAIL naming `go 1.27.4`.
  - `go mod edit -go=1.26` → the go command refuses before any guard runs
    (`go: updates to go.mod needed`): the dependency floor itself blocks a
    lower directive, so this drill proves the floor, not the guard.
  - `pinnedGoVersion = "1.26"` → all three pin guards FAIL (eight doc
    findings, the directive, the dependency floor).
  - typo'd input plus a stale allowlist entry → both reported in one run.
  - a pure re-pin → exactly one finding, no prune noise.
  - a tag pin (`@v7`) → FAIL `pinned as "v7"`.
  - clean baseline and clean end → PASS.
- `/tmp/go-retry-drill-C.sh` → 3 checks, 0 unexpected: typo'd input plus a
  re-pinned action → two findings in one run (stale-entry finding suppressed
  while a pin is unknown); in a CI-shaped clone (`--depth 1 --no-tags`) the
  compare-link script exits 1 with `MISSING tag v0.9.0` and exits 0 with
  `compare links: all tag pairs resolve` once the tags are fetched.
- `buildflow -s cue-vet --format finding` → exit 0, no findings (one error
  on 2026-12-11).
- `actionlint -verbose` → 0 errors in 3 workflow files.
- Fleet trigger shapes, read before choosing the fix: `on:` blocks of every
  `~/projects/*/.github/workflows/ci.yml` → `branches: [master]` on 89,
  `paths-ignore` on 66; no doc-path filter here, because the test suite
  gates the docs.
- Pre-sweep doc state: `git show a985d4c:<file>` → README, CONTRIBUTING,
  FEATURES and AGENTS.md stated `1.26` on 2026-12-11 before the sweep (this
  backs the doc comment of the new guard).
- Split, after the move: `gofmt -l .` → empty; `go build ./...` and
  `go vet ./...` → exit 0; `go test -count=1 ./...` → `ok`;
  `go test -count=10 -race ./...` → `ok … 10.622s` (run before the two lint
  fixes; `go test -count=1 ./...` after them → `ok`); `go test -count=1
  -cover ./...` → `coverage: 100.0% of statements`;
  `golangci-lint run ./...` → first run 2 issues (both from the guard work,
  fixed), re-run `0 issues.`.
- `buildflow -s file-size-check --format finding` → exit 0, no findings
  (three errors on 2026-12-11).
- `buildflow -s art-dupl --format finding` → exit 0, 6 warnings (the
  2026-12-11 baseline also read 6).
- `nix run nixpkgs#dprint -- fmt` then `-- check` → exit 0.
- CI on origin: `gh run list --limit 10` → `CI [push] success` on `1329277`
  (the pushed 2026-12-11 work is green on GitHub), `Fuzz` success on
  `1329277` (2026-12-12T03:25Z), `Stress` failure on schedule on `e8347d1`
  (2026-12-08 to 12-11, four runs read).
- Git at report time: HEAD `965606a`, 11 ahead of `origin/master`, nothing
  from this session pushed; three files modified and uncommitted (the two
  lint fixes, one dprint reformat).

**NOT verified here:**

- Nothing from this session ran on GitHub: the branch-filtered trigger, the
  compare-links step and the split have no CI run.
- The full `buildflow` was not re-run after the split; only `-s cue-vet`,
  `-s art-dupl` and `-s file-size-check`. docs-gates (4 gates red on
  2026-12-11), md-go-validator, erraudit, go-auto-upgrade and securitymd
  were not re-measured. Expect the freshness count to be higher now: this
  report adds unharvested rows.
- `./scripts/check-docs.sh` was not run as one command after the split. Its
  parts ran separately: the doc guard tests inside `go test`, the dprint
  check, the compare-link script locally and in the drill clone.
- `go -C tools vet ./...`, `govulncheck`, `go mod tidy -diff` and
  `golangci-lint config verify`: not re-run (nothing they read was touched).
- art-dupl: count and message compared, not the location of each finding.
- The daemon commits of this session (`7bff601` to `965606a`) were not
  checked out and tested one by one; HEAD was.
- The nightly Stress logs were never opened; what fails there is unknown.
- The cue-policy repo: `ci_workflow.cue` read in full, `release_workflow.cue`
  partly, `brand.cue` not.
- Host load: `uptime` → load average 168, 218, 240 on 32 cores. Every timing
  in this report (a 26-minute drill, a 7.5-minute two-step run) reflects that
  load, not the repository.

## Self-review, answers first

**What I forgot** (detail in b) and d)):

- Lint after each Go edit. The guard work of step B sat in the tree for
  about two hours with two lint findings (a line over the `golines` limit, a
  missing blank line for `wsl_v5`); the post-split lint run caught them and
  they are fixed in the working tree.
- The citation sweep belongs in the same change as the split. The code moved
  at 05:08, and FEATURES, the glossary, the notes and the CHANGELOG still
  cite `retry_test.go` and `retry.go` for symbols that moved.
- One drill proved nothing: it addressed the workflow by line number after
  inserting a line, so it mutated a blank line. I noticed only because the
  expected finding was missing from the output; the redo is pattern-based.
- The CHANGELOG entry and the TODO row updates for the split.
- The carry-overs of the 2026-12-11 report are untouched: its harvest, the
  annotation of the three older reports (T95), the docs-gates reds.

**What I could have done better** (detail in d)):

- Read the load average first and batched compile cycles: one drill batch
  took 6 minutes, the next 26.
- Two failed edit attempts on dprint-padded table rows before switching to a
  transformation whose diff I verified line by line.
- Put the split's code and doc halves in one step with the gates of both,
  instead of a step that ends on a green `go test`.

**What I can still improve** (detail in e)): a gate for file citations
outside the glossary, a written recipe for mechanical moves, lint per step,
and the nine unstarted items in f).

## a) FULLY DONE

1. **The remote-action allowlist guard reports every finding in one run.**
   A non-SHA pin, a pin missing from the allowlist and a typo'd input are
   each reported; stale-entry findings wait until every pin is known, because
   a re-pin leaves the old key unseen. `workflows_test.go`
   (`TestRemoteActionInputsAreAllowlisted`). Drills above; commits
   `7bff601` and `44a9f24`; the lint fix is in the working tree.
2. **One constant is the Go pin.** `pinnedGoVersion` feeds the directive
   guard, the dependency-floor guard and the docs guard; `goMajorMinor`
   parses a directive; `TestModuleGoDirectiveStaysPinned` moved from
   `retry_test.go` into `dispositions_test.go` to sit with the other pin
   guards. `dispositions_test.go` (`pinnedGoVersion`, `goMajorMinor`).
   Drills above; commits `7bff601` and `70ae0ef`.
3. **T54 done at `70ae0ef`: the living docs must state the pinned Go
   version.** `TestLivingDocsStateThePinnedGoVersion` anchors to the sentence
   that states the pin in README, CONTRIBUTING, FEATURES, AGENTS.md,
   `docs/engineering-notes.md` and `.go-structure-linter.yaml`; another
   version is drift, a missing sentence is a blind guard, and both fail.
   `dispositions_test.go` (`TestLivingDocsStateThePinnedGoVersion`).
4. **The CI workflow conforms to the fleet CI-workflow policy.** `on.push`
   and `on.pull_request` name `branches: [master]`, the fleet's most common
   shape; no behavior change on this single-branch repository (no other
   branch and no open pull request at the time of the check). `cue-vet` is
   green. Commit `f03837a`.
5. **T81 done at `f03837a`: compare links are checked on every push.** The
   lint job runs `scripts/check-compare-links.sh`; its checkout sets
   `fetch-tags: true`, proven load-bearing by the clone drill.
   `.github/workflows/ci.yml`.
6. **Records for 4 and 5.** README, FEATURES and CONTRIBUTING state the
   trigger and the new step; the notes' file map has the two rows updated;
   CHANGELOG `[Unreleased]` carries five entries (two Added, three Changed);
   the TODO rows T54 and T81 are removed. Commits `ec89c8d`, `84c80c8`,
   `10e0755`, `a9d5d13`.
7. **The three oversized files are split, code half.** `retry.go` (372
   lines) → `retry.go` 258 + `backoff.go` 122; `docs_test.go` (631) →
   `docs_test.go` 329 + `archive_test.go` 311; `retry_test.go` (2571 before
   the split, 2598 before the pin guard moved) → thirteen themed files,
   largest `options_test.go` 306. `backoff.go` holds
   `Backoff`, `ComputeDelay`, `computeDelay`, `jitterValue`;
   `archive_test.go` holds the archive-verdict and status-index gates;
   `fuzzSeedsFromSource` now scans every test file, so the fuzz target no
   longer depends on a file name. The three `// art-dupl:accept` directives
   moved with their tests (the two context-ending tests, the cancel-callback
   test) and art-dupl still
   reports 6 warnings. Gates: listed under Verified. Commits `4948586`,
   `5ec88a1`, `965606a`.

<!-- check-rows:ledger -->

| File                | Lines | Holds                                              |
| ------------------- | ----- | -------------------------------------------------- |
| `retry.go`          | 258   | loop, sentinels, terminal-error construction       |
| `backoff.go`        | 122   | `Backoff`, `ComputeDelay`, `computeDelay`, jitter  |
| `retry_test.go`     | 279   | the loop's contract (success, retries, exhaustion) |
| `context_test.go`   | 207   | context endings, pre-canceled, nested loops        |
| `promotion_test.go` | 156   | last-attempt code promotion                        |
| `callbacks_test.go` | 265   | `OnRetry`, `OnExhausted`, `DelayFunc` behavior     |
| `options_test.go`   | 306   | options tail, field and option coexistence         |
| `value_test.go`     | 113   | `DoWithValue`                                      |
| `backoff_test.go`   | 258   | `Backoff` and `ComputeDelay`, benchmark            |
| `fuzz_test.go`      | 248   | fuzz target, corpus mirror                         |
| `jitter_test.go`    | 290   | `WithJitter`, `WithRandomSource`                   |
| `config_test.go`    | 76    | `DefaultConfig`, `FromPolicy`, one `Validate` case |
| `example_test.go`   | 260   | the ten runnable examples                          |
| `stress_test.go`    | 172   | the timer-versus-cancel stress harness             |
| `helpers_test.go`   | 81    | shared fixtures and helpers                        |
| `docs_test.go`      | 329   | markdown scanners, strike and cell gates           |
| `archive_test.go`   | 311   | archive verdicts, status index                     |

## b) PARTIALLY DONE

1. ~~**The split, docs half (S to M, no blocker).** Stale at report time:~~ done — 2026-12-12 (citation sweep, file map rewritten)
   ~~FEATURES cites `retry_test.go` 14 times and `retry.go` 18 times,~~
   ~~`docs/DOMAIN_LANGUAGE.md` cites `retry.go` 14 times, the CHANGELOG 25 and~~
   ~~20 times, the notes 3, 2 and 1 times, README 1, CONTRIBUTING 3 and 1,~~
   ~~AGENTS.md 1 and 2, ROADMAP 1, TODO_LIST 1 and 1. Five `retry.go`~~
   ~~citations in FEATURES and three in the glossary name symbols that now live~~
   ~~in `backoff.go`. The notes' file-by-file map still describes one test~~
   ~~file. No CHANGELOG entry for the split. TODO rows T79, T88 and T93 name~~
   ~~the old files. Archived status reports are left as written on purpose.~~
2. ~~**The battery after the split (S).** Done: the gates under Verified.~~ done — 2026-12-12 (late session)
   ~~Open: one full `buildflow` run against the 2026-12-11 baseline (8 error~~
   ~~findings, 3 of which the split removes),~~
   ~~`./scripts/check-docs.sh` as one command, `go -C tools vet ./...`.~~
3. ~~**TODO_LIST hygiene (S).** The header still says "Last harvested:~~ done — 2026-12-12: header rewritten, ten rows closed, four added
   ~~2026-10-27"; the table was only pruned.~~
4. ~~**Carried over, untouched (M to L).** T95, the harvest of the 2026-12-11~~ done — T95 and both harvests 2026-12-12; archive pass 2026-12-13
   ~~report, the docs-gates reds and the Stress logs.~~

## c) NOT STARTED

All stopped by the status order, none blocked:

- E: the two md-go-validator warnings on the 2026-10-27 BuildFlow drafts.
- F1: harvest of the 2026-12-11 report and of this one.
- F2: annotation and archive of the three live reports of 2026-10-27 and
  2026-10-28, including the seven go-pin items (T95).
- F3: docs-gates freshness, audit-all (12 findings) and cadence.
- G: consumer inventory and the Go 1.26 compatibility statement, the
  release-ordering paragraph (T96), the release-time `GOTOOLCHAIN` rule.
- H: T84 and T82 (structure-linter suppression), the BuildFlow
  `go-mod-update` experiment, the verified upstream drafts.
- I: final full battery, the inline annotation of the 2026-12-11 report.

**→ resolved 2026-12-12/13: all seven bullets ran in the late session and its
continuation (harvest, archive pass, green docs-gates battery).**

## d) TOTALLY FUCKED UP

1. **The living docs cite files that no longer hold the symbols.** Severity
   medium: every citation still names a real file, so nothing breaks, but a
   reader following "retry_test.go plus `TestDo_StressInterleavedCancellation`"
   lands in a file without that test. Root cause: the split landed without
   its citation sweep (my sequencing). No gate catches it. Fix: b) 1), S.
2. **HEAD `965606a` fails lint.** Two findings in the guard code; the fix is
   in the working tree and uncommitted at report time, so the next daemon
   commit clears it. Severity low, but a push of exactly `965606a` would be
   red. **Update 2026-12-12 17:36:** committed by the daemon as `4bbf99c`;
   `golangci-lint run ./...` read `0 issues.` after the fix.
3. **The nightly Stress workflow is red and nobody looks.** Four consecutive
   scheduled runs failed on `e8347d1` (2026-12-08 to 12-11). Cause unknown:
   the logs were never opened, in either session. Mitigation: none. This is
   the T78 class a second time. **Update 2026-12-12 17:36:** the scheduled
   run of 2026-12-12 (`04:41Z`) succeeded on `1329277`, read from
   `gh run list --limit 8`; the four failures all sat on `e8347d1`, the
   commit with the red pin guards. The logs are still unopened, so the guards
   as the cause is an inference.
4. **docs-gates is red on four gates** (2026-12-11 reading) and this report
   adds to the freshness count. The archive is overdue by the cadence rule
   (oldest live report 46 days on 2026-12-12, as `docs-gates run .` measured
   it; threshold 21).
5. **The `go 1.27` re-pin is still an inference.** Every doc, guard and the
   CHANGELOG now state it; if the owner meant to hold 1.26, the sweep is
   undone again.
6. **History.** Eleven daemon commits are ahead of origin, all named
   `chore: auto-commit N changed file(s)`. `4948586` carries the split
   without `fuzz_test.go` and `example_test.go`: that tree compiles and its
   tests pass, but the fuzz target and all ten examples are absent until the
   next two commits.
7. **Not the repository: the host.** Load average 168 to 240 on 32 cores
   (llama-server, rustc, test binaries from other sessions).

## e) WHAT WE SHOULD IMPROVE

1. **File citations are checked only in the glossary.** FEATURES, the notes
   and the CHANGELOG cite `file` plus symbol with no gate, which is how
   today's stale citations happened. Fix: a guard test that resolves every
   such citation in FEATURES, the glossary and the notes (M).
2. **A mechanical move needs a recipe, not hand-cutting.** The throwaway
   tool in `/tmp/go-retry-split` moves whole declarations and refuses to run
   when any non-blank line would be lost; it caught a header comment on its
   first use. Write the recipe into the notes before the next split (S). The
   tool itself is not in the repository and will be gone with `/tmp`.
3. **Guard drills run in a scratch copy.** This session never mutated the
   live tree, which closes the intent of T51 without fixture code. Document
   the procedure in CONTRIBUTING and retire the row (S).
4. **Lint belongs to every step,** as the AGENTS.md gate order already says.
   The two findings today were cheap; the habit is the fix (process).
5. **Daemon commits cannot carry a `done at` citation.** Nine commits of
   this session share one timestamp and one message shape; the ROADMAP already
   holds the open question on a message policy.
6. **Consider gating docs-gates on push.** Four red gates sat unnoticed for
   five weeks; CI runs the doc tests but not the gate binary (evaluate, M).
7. **Batch compile-heavy work under load.** A load check before a drill
   loop would have saved about twenty minutes (process).

## f) Things to get done next (ranked)

HARVEST of this table into `TODO_LIST.md` / `ROADMAP.md` is pending. Rows
marked "existing" are already TODO rows and need dedupe, not a new row.

| #      | Task                                                                                                                                                                                                                                                                                                                                            | Size  | Impact / note                                               |
| ------ | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----- | ----------------------------------------------------------- |
| ~~1~~  | ~~Citation sweep after the split: FEATURES, `docs/DOMAIN_LANGUAGE.md`, CHANGELOG, notes, README, CONTRIBUTING, AGENTS.md, ROADMAP, TODO_LIST; rewrite the notes' file-by-file map~~ done — citation sweep done 2026-12-12; `citations_test.go` guards it                                                                                        | ~~S~~ | ~~Critical; the docs lie about where code lives right now~~ |
| ~~2~~  | ~~CHANGELOG entry for the split; re-pin TODO rows T79, T88, T93 to the new files; update the "Last harvested" line~~ done — CHANGELOG entry for the split landed; TODO rows re-pinned; "Last harvested" updated 2026-12-12                                                                                                                      | ~~S~~ | ~~High; same change as row 1~~                              |
| ~~3~~  | ~~One full `buildflow` run after the split, compared with the 2026-12-11 baseline (8 error findings)~~ done — full buildflow run done 2026-12-12 (late session)                                                                                                                                                                                 | ~~S~~ | ~~High; says what is left red~~                             |
| ~~4~~  | ~~Owner: push (11 commits ahead) so GitHub runs the new trigger, the compare-links step and the split; then read that run's compare-links step log~~ done — pushed by the daemon 2026-12-12 (`a59c1f4`): coverage and test jobs green, the new compare-links step green, lint job red on one misaligned table cell and fixed in the next commit | ~~S~~ | ~~High; nothing of this session is verified on a runner~~   |
| ~~5~~  | ~~Open the nightly Stress logs and root-cause the failure (four red runs on `e8347d1`)~~ done — logs opened 2026-12-12: the three pin guards failed; green since `1329277`                                                                                                                                                                      | ~~M~~ | ~~High; d) 3, second occurrence of the T78 class~~          |
| 6      | T78: a red-master alarm (required checks and merge queue, or a watchdog); needs the owner's answer to g) 3 **→ routed to TODO_LIST, the "CI red-master alarm: required checks, a merge queue, or a watchdog workflow that pings on non-green master" row**                                                                                      | M     | High; red state went unread twice                           |
| ~~7~~  | ~~HARVEST this report and the 2026-12-11 report into `TODO_LIST.md` and `ROADMAP.md` (docs-health rules, verify-before-routing)~~ done — harvested 2026-12-12                                                                                                                                                                                   | ~~M~~ | ~~High; closes the freshness gate~~                         |
| ~~8~~  | ~~T95: annotate the seven go-pin items in the three older live reports, then archive those three reports (banner, manifest, index rows)~~ done — T95 2026-12-12; the three reports are archived (2026-12-13)                                                                                                                                    | ~~M~~ | ~~Medium; closes the cadence gate~~                         |
| ~~9~~  | ~~docs-gates audit-all: resolve the 12 findings with truthful verdicts or an upstream issue draft, never by rewording the archive~~ done — harvest 2026-12-12; archive repair finished 2026-12-13 (0 annotate findings)                                                                                                                         | ~~M~~ | ~~Medium; four gates red~~                                  |
| ~~10~~ | ~~Owner: confirm the `go 1.27` re-pin (g) 1)~~ done — stands by inference; the ROADMAP record notes the pending explicit confirmation                                                                                                                                                                                                           | ~~S~~ | ~~Critical; every doc and guard assumes it~~                |
| ~~11~~ | ~~Owner: decide the commit shape of the eleven daemon commits (g) 2)~~ done — moot: pushed as is by the daemon                                                                                                                                                                                                                                  | ~~S~~ | ~~Medium; history readability~~                             |
| ~~12~~ | ~~`./scripts/check-docs.sh` and `go -C tools vet ./...` once after the last doc edit~~ done — run 2026-12-12 after the last doc edit (late session)                                                                                                                                                                                             | ~~S~~ | ~~Medium; cheap closing gate~~                              |
| ~~13~~ | ~~E: resolve the two md-go-validator warnings on the 2026-10-27 BuildFlow drafts~~ done — `skip-validate` on the Go blocks of the two drafts (2026-12-12); md-go-validator reports nothing                                                                                                                                                      | ~~S~~ | ~~Medium; two warnings on the findings gate~~               |
| ~~14~~ | ~~T96: release-ordering paragraph in the AGENTS.md Session Ritual (fold an existing line; the file is at its cap)~~ done — AGENTS.md carries the release order ("Releases" bullet, 2026-12-12)                                                                                                                                                  | ~~S~~ | ~~Medium; verified absent 2026-12-11~~                      |
| ~~15~~ | ~~Release-time `GOTOOLCHAIN` scan rule in the Session Ritual (scan under the newest 1.27.x)~~ done — AGENTS.md gate order runs `govulncheck` under the newest patch of the pinned minor (2026-12-12)                                                                                                                                            | ~~S~~ | ~~Medium; carried since 2026-10-28~~                        |
| ~~16~~ | ~~Consumer inventory across the fleet; ROADMAP "known consumers" and the statement that Go 1.26 consumers cannot import the next release~~ done — ROADMAP entry "Known consumers and the cost of the raised floor" (2026-12-12)                                                                                                                 | ~~M~~ | ~~Medium; a minimum-Go bump is a breaking change for them~~ |
| ~~17~~ | ~~ROADMAP release row: the re-pin raises the minimum Go, so the next cut is a minor bump (v0.10.0)~~ done — the matrix row reads "next cut v0.10.0"; the cut itself is TODO_LIST T98                                                                                                                                                            | ~~S~~ | ~~Medium; release decision input~~                          |
| ~~18~~ | ~~T84: read the deployed go-structure-linter version; remove the `go-version` suppression if it is detect-only, re-run the step~~ done — suppression removed 2026-12-12                                                                                                                                                                         | ~~S~~ | ~~Medium; decides T82~~                                     |
| ~~19~~ | ~~T82: guard `.go-structure-linter.yaml` (depends on row 18); the docs guard already reads the file's pinned-version sentence~~ done — `TestStructureLinterKeepsFlatPreset` (2026-12-12)                                                                                                                                                        | ~~S~~ | ~~Low; depends on row 18~~                                  |
| ~~20~~ | ~~BuildFlow `go-mod-update` experiment in a scratch module: does it bump `go 1.27` when the installed minor equals the pin?~~ done — answered 2026-12-12 at source and in a scratch module: no bump while the line is at or below the installed toolchain                                                                                       | ~~M~~ | ~~Medium; turns an inference into a fact~~                  |
| 21     | Verified upstream drafts (verify-before-filing) for the BuildFlow noise: unknown `--format` flag inside a green step, `compliance.json.lock` permission denied, raw JSON `errors: 2` in a green step **→ routed to TODO_LIST, the "File the BuildFlow run-noise observations upstream after verify-before-filing" row**                         | M     | Medium; three findings with no owner                        |
| 22     | Dependabot policy: four PRs closed unmerged (2, 4, 5, 7); decide "merge by daemon", "disable" or "watchlist" and record it in ROADMAP **→ routed to ROADMAP Open questions, the "merge path or noise" question**                                                                                                                                | S     | Medium; owner call, T42                                     |
| ~~23~~ | ~~Guard test that resolves every `file` plus symbol citation in FEATURES, the glossary and the notes (e) 1)~~ done — `citations_test.go` (`TestFileCitationsResolve`)                                                                                                                                                                           | ~~M~~ | ~~Medium; prevents a repeat of d) 1~~                       |
| ~~24~~ | ~~Document the scratch-copy drill procedure in CONTRIBUTING and retire T51 (e) 3)~~ done — CONTRIBUTING documents the scratch-copy drill; T51 is retired                                                                                                                                                                                        | ~~S~~ | ~~Medium; drills never touch the live tree~~                |
| ~~25~~ | ~~Write the mechanical-move recipe (declaration-level move, conservation check) into the notes (e) 2)~~ done — notes section "Moving declarations between files: keep every step checkable"                                                                                                                                                     | ~~S~~ | ~~Low~~                                                     |
| ~~26~~ | ~~Record the erraudit `contextEnded` warnings as accepted, or fix them; verify against the documented design first~~ done — recorded as accepted design (notes, erraudit section)                                                                                                                                                               | ~~S~~ | ~~Low; two warnings~~                                       |
| 27     | Evaluate gating `docs-gates` on push (e) 6) **→ routed to ROADMAP raw ideas, the "Doc-freshness scheduled CI job" entry**                                                                                                                                                                                                                       | M     | Medium; five weeks of red gates went unread                 |
| ~~28~~ | ~~(existing T77) Consumer sweep: bump go-cqrs-lite `middleware/` to the current go-retry version, run its suites with `-race`, append the bump-trace row~~ done — the v0.9.0 sweep is complete (pins at v0.9.0, 2026-12-12); the next sweep is TODO_LIST T99                                                                                    | ~~M~~ | ~~Medium; premise to re-verify first~~                      |
| ~~29~~ | ~~(existing T83) Re-run `BenchmarkComputeDelay` (now `backoff_test.go`) on the current toolchain; update FEATURES if the numbers moved~~ done — FEATURES states 28–36 ns/op, re-measured 2026-12-12                                                                                                                                             | ~~S~~ | ~~Low~~                                                     |
| ~~30~~ | ~~(existing T92) Dead-directive experiment: flip one `//art-dupl:accept` hash byte, read what BuildFlow reports, restore~~ done — notes section "The art-dupl accept directives guarded nothing"                                                                                                                                                | ~~S~~ | ~~Low; the three directives now live in two files~~         |
| ~~31~~ | ~~(existing T94) Make clone-hash drift loud (guard the three directive lines or a strict art-dupl run)~~ done — the directives and the clones are gone; both art-dupl scans report nothing                                                                                                                                                      | ~~S~~ | ~~Low~~                                                     |
| ~~32~~ | ~~(existing T93) State why `TestDo_PreCanceledContextReturnsErrCanceled` (now `context_test.go`) keeps hand-rolled values~~ done — the comment is in `context_test.go` (`TestDo_PreCanceledContextReturnsErrCanceled`)                                                                                                                          | ~~S~~ | ~~Low~~                                                     |
| 33     | (existing T88) Adopt `errorfamilytest.AssertCode` and `AssertFamily` in `promotion_test.go` **→ routed to TODO_LIST, the "Adopt `errorfamilytest.AssertCode`/`AssertFamily` in the promotion tests" row**                                                                                                                                       | S     | Low                                                         |
| 34     | (existing T87) `ExampleDoWithValue` error-surface example showing the promoted code (in `example_test.go`) **→ routed to TODO_LIST, the "`ExampleDoWithValue` error-surface example: show the promoted outermost code on failure" row**                                                                                                         | S     | Low                                                         |
| 35     | (existing T89) Benchmark the extra terminal-error allocation from the code promotion **→ routed to TODO_LIST, the "Benchmark the extra terminal-error allocation" row**                                                                                                                                                                         | S     | Low                                                         |
| 36     | (existing T90) Fold the `DoWithValue` check into the stress loop (`stress_test.go`) **→ routed to TODO_LIST, the "Stress harness: fold the `DoWithValue` consistency check into the same loop" row**                                                                                                                                            | S     | Low                                                         |
| 37     | (existing T79) Table-driven self-tests for the markdown scanner edges (`docs_test.go`) **→ routed to TODO_LIST, the "Table-driven self-tests for the docs-gate scanner edges" row**                                                                                                                                                             | M     | Low                                                         |
| 38     | (existing T80) Extend marker gating to `docs/planning/archived/*.md` **→ routed to TODO_LIST, the "Extend marker gating to `docs/planning/archived/*.md`" row**                                                                                                                                                                                 | S     | Low                                                         |
| 39     | (existing T85) File the two BuildFlow issues after verify-before-filing **→ routed to TODO_LIST, the "File the two BuildFlow issues (verify-before-filing first, at source)" row**                                                                                                                                                              | M     | Low                                                         |
| 40     | (existing T60) Rebuild the BuildFlow binary once concurrent sessions settle **→ routed to TODO_LIST, the "Rebuild/reinstall the BuildFlow binary after concurrent sessions settle" row**                                                                                                                                                        | S     | Low                                                         |
| 41     | (existing T53) Sweep archived plans for `done at` hashes that resolve to nothing **→ routed to TODO_LIST, the "hashes that point at unreachable pre-amend objects" row**                                                                                                                                                                        | S     | Low                                                         |
| 42     | (existing T52) Index and backlog conventions for planning files **→ routed to TODO_LIST, the "Index/backlog conventions: a State convention for planning-file rows" row**                                                                                                                                                                       | S     | Low                                                         |
| 43     | (existing T86) go-paperless: retire the chain-digging workaround in its consumer docs **→ routed to TODO_LIST, the "go-paperless: retire the `errors.AsType` chain-digging workaround in its consumer docs" row**                                                                                                                               | S     | Low                                                         |
| ~~44~~ | ~~(existing T91) go-cqrs-lite: fix the stale `go.work` claim in its own docs, if present~~ done — nothing to fix (2026-12-12): the committed go.work of go-cqrs-lite does not list go-retry                                                                                                                                                     | ~~S~~ | ~~Low~~                                                     |
| 45     | SECURITY.md: decide the quoted numbers (carried from the 2026-12-11 questions) **→ routed to ROADMAP Open questions, the "SECURITY.md response-time numbers" question**                                                                                                                                                                         | S     | Low; owner call                                             |
| 46     | Optional: a guard that `tools/go.mod` declares the pinned version too (AGENTS.md already states it); depends on the owner's tools-pin topology call **→ routed to ROADMAP Open questions, the "keep the nested `tools/` module or fold it in" question (its note names the unguarded `tools/go.mod` line)**                                     | S     | Low                                                         |

## g) Questions I can NOT figure out myself

1. ~~**Does the `go 1.27` re-pin stand?** Unchanged since 2026-12-11, and now~~ done — stands by inference; the ROADMAP record notes the pending explicit confirmation
   ~~load-bearing for one more guard and six more doc sentences. I searched~~
   ~~the repository history (the owner's 2026-11-29 commit `6aa2551`), the~~
   ~~root directive (1.27 since 2026-11-04) and the fleet's `go.mod` files~~
   ~~(570 of 625 at 1.27); none is an explicit statement about this library.~~
2. ~~**What should the commit history look like, and may it be pushed?** The~~ done — moot: pushed as is by the daemon
   ~~session's work sits in eleven daemon commits with identical generic~~
   ~~messages, and one of them (`4948586`) is a tree without the fuzz target~~
   ~~and the examples. I cannot commit, squash or push without an explicit~~
   ~~instruction. Squash into descriptive commits and push, or push as is?~~
3. **Where should a red-master alarm go?** T78 offers required checks plus a **→ routed to TODO_LIST, the "CI red-master alarm: required checks, a merge queue, or a watchdog workflow that pings on non-green master" row (the destination is an owner call, stated in its evidence)**
   merge queue, or a watchdog workflow that pings. A watchdog needs a
   destination (issue, e-mail, chat webhook) that only you can choose; I
   found no existing notification wiring in this repository to copy.
