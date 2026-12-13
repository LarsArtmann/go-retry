# Status 2026-12-13 09:31 — self-review, full status, origin red for twelve hours

**Created:** 2026-12-13 09:31 · Crush (glm-5.4) session · backlog basis: the
owner's self-review request over this session's work, on top of the 05:07
report of the same day.

Session scope: the owner's standing instruction (read, understand, research,
reflect; break the work into steps, execute and verify them one at a time)
and three questions this report answers in `§d` and `§e`: what did I forget,
what could I have done better, what could I still improve. It covers the
session that began on the late afternoon of 2026-12-12 and its continuation
from 06:09 this morning. The work up to 05:07 is recorded and verified in the
05:07 report; this report repeats none of that verification list and marks
what it did not run itself. Times are CET unless a line says UTC.

**Verified here** (commands run for this report; exit codes read from the
terminal). Repo state at writing: master `7bf7501`, 49 commits ahead of
`origin/master` (`a59c1f4`), working tree clean before this report's edits.

- `git fetch origin` exits 0 at 09:23; `git rev-parse --short origin/master`
  prints `a59c1f4`; `git rev-list --count origin/master..HEAD` prints 49.
- GitHub API, read twice before 09:24: the remote tip is `a59c1f4`; run
  49023171985 (CI, push) is a failure, created 2026-12-12T20:35:35Z and last
  updated 20:37:14Z, with the coverage and test jobs green and the lint job
  red; runs 49061552026 (Fuzz) and 49067822661 (Stress) are successes on
  `a59c1f4`.
- `git diff --name-status a59c1f4..HEAD` over the Go, module, workflow and
  `tools` paths lists one file, `tools/LICENSE`, and no Go, workflow or
  module file.
- Read against source for the rows this report adds: `docs_test.go`
  (`scanMarkdownFile`), `archive_test.go` (`itemCarriesVerdict`), the
  docs-health writer's `markerFor` (seven marker kinds), the File-by-file map
  paragraph of `docs/engineering-notes.md`, and in docs-gates
  `applyReplacements`, `RouteLine` and the help text of `docs-gates archive`.
- `git show --stat` on `7e78863`, `debcf51`, `dcea2b8`, `b383584`,
  `d9992c8`, `c07a2e1` and `7bf7501`: each resolves and changes what the
  05:07 report and `TODO_LIST.md` say it changes.
- `ls docs/status/archived | wc -l` prints 28; `wc -l AGENTS.md` prints 219;
  `TODO_LIST.md` carries 20 open rows.
- `docs-gates freshness . --pre-flight` over the 12 candidate lines of this
  report's living-doc edits (two rewrites, ten additions) against two
  `--replace` targets: SAFE, no historical item flips to drift.
- After those edits (about 09:35): `dprint fmt` and `dprint check` under
  nixpkgs 0.65.0 exit 0; `dprint check` under the CI-pinned 0.57.4 exits
  0; the battery (`docs-gates run .`) exits 0 with all ten gates PASS (28
  reports replayed, 0 unharvested; 34 files, 1,385 struck items, 0
  findings); the doc guard tests pass under `go test -count=1`.
- After this file landed (09:48 to 10:01): `dprint check` exit 0 under
  0.65.0 and under 0.57.4; `docs-gates run .` exit 0, ten gates PASS, with
  this report as the newest (29 reports replayed, 0 unharvested; 35 files,
  1,385 struck items, 0 findings; 0 unrouted rows in 2 unarchived reports);
  `gofmt -l .` prints nothing; `go vet ./...` and `go -C tools vet ./...`
  exit 0; `go test ./... -race -count=10` exits 0; the linter prints
  `0 issues.`; `go test -cover ./...` prints 100.0% of statements;
  `./scripts/check-docs.sh` exits 0; BuildFlow in full without its result
  cache exits 0 with 85 success, 0 failed, 0 errors and the same six
  warnings the 05:07 report dispositioned. That tree still held this
  continuation's edits uncommitted; the daemon committed them in six
  commits between 10:16 and 10:32.
- The two additions made at about 10:05 (this bullet and the third item of
  `§b`) and five wording fixes made at 10:20 are covered only by the checks
  that ran after them: both formatter versions, the battery and a full
  `go test -count=1`. Two later bullets and this list's next bullet were
  added at 10:35 and checked the same way.

**Not verified here:**

- The Go battery, lint and BuildFlow were not re-run before this report was
  written (its earlier edits are markdown only). Their last runs are the
  session's own: race ten times, lint, coverage and the doc battery between
  04:21 and 04:28, BuildFlow in full at 05:30 (log lines re-read, commands
  not repeated). The runs made after this file landed are the last two
  bullets of the Verified list.
- Why the daemon has not pushed for twelve hours. Its recorded policy is to
  push. It is committing (six commits between 10:16 and 10:32 on 2026-12-13)
  and `origin/master` is still `a59c1f4` at 10:31. `git fetch` over SSH hung
  on this host during this continuation and worked again at 09:23, which is
  a possible cause and not a proven one. I did not look for the daemon.
- Where the wall-clock went between this continuation's first command
  (06:09:38) and its next `date` (09:22:06), with only reading in between.
  Not measured.
- The two markdown gate findings of T103 were read in the source, not shown
  with a failing fixture; that drill belongs to whoever implements the row.
- GitHub-side rendering of the 05:07 report after its four corrections.
- Archived report contents (closed history), and the two ROADMAP bullets
  both titled "CI hardening ideas" (seen while routing, not read).
- That `docs-gates archive` skips reports with routed rows rests on the
  tool's help text and on the 05:07 pass; the command was not run again.
- CI on a pushed tree: nothing was pushed.

## a) FULLY DONE

Since the 05:07 report, plus one recap line for its deliveries.

1. **The 05:07 report is committed** (`b383584`, 05:29), and the two scheduled
   runs it could not see are read: Fuzz (run 49061552026, created 03:26 UTC)
   and Stress (run 49067822661, created 04:40 UTC) both succeeded on
   `a59c1f4`.
2. **T101 is in `TODO_LIST.md`** (`c07a2e1`): the owner-push row with the
   formatter evidence. The pre-flight ledger is ignored (`d9992c8`) and its
   committed copy is gone (`7bf7501`).
3. **The stale tool name is fixed.** `docs/status/README.md` named
   `annotate-*.py` with four kinds; the docs-health writer is
   `assets/annotate.go` with seven, read in its `markerFor`.
4. **A wrong hour is corrected in five places** (`§d.2`): the T101 row and
   four dated notes in the 05:07 report.
5. **Three findings are routed.** T102 (guard test for the `AGENTS.md` line
   budget) and T103 (harden two markdown gates) are rows in `TODO_LIST.md`,
   now 20 open rows with the header reading seven added (T97 to T103). The
   ROADMAP raw idea "`docs-gates archive` and routed rows" records the
   proposal to make archiving a command again.
6. **One more durable rule.** `docs/status/README.md` now says that a
   verdict is written after the step it describes. With the archive ritual
   and the three arrow rules of the 05:07 pass, the session's rules live in
   the README, not only in the reports.
7. **The living-doc edits are pre-flighted and green**: SAFE pre-flight, ten
   gates PASS, both dprint versions, doc guard tests (see Verified).
8. **Recap of the session before 05:07** (verified there, not re-run here):
   five reports annotated and archived (`7e78863`; the archive holds 28
   reports); annotate findings down from 62 to 0; audit-all at 0
   unharvested; T95 retired (`debcf51`); race ten times, coverage 100.0%,
   lint 0 issues, govulncheck clean; BuildFlow 85 success, 0 failed, 0
   errors; the origin red diagnosed with the CI's own formatter version.

## b) PARTIALLY DONE

1. **Origin `master` has been red for twelve hours.** Works: the cause is
   known, the fix is local, and the CI's formatter version passes on the
   edited tree (exit 0, about 09:35). Open: a push and a read of the CI run
   on the new tip; 49 commits are local. Blocker: pushing is the owner's or
   the daemon's, and the daemon has been silent since 21:35 yesterday, while
   this repo's SSH path to GitHub was hanging this morning. Effort: S, one
   push.
   **→ routed to TODO_LIST, the "Owner: push" row**
2. **The `AGENTS.md` budget is a convention, not a gate.** Works: the file
   is at 219 lines and the real budget is written down. Open: T102 (a test
   that fails `go test` past 219) and T60 (the deployed BuildFlow step
   counts one line more; cause not located). Blocker: none. Effort: S each.
   **→ routed to TODO_LIST, the "Guard test for the `AGENTS.md` line budget" row**
3. **This report's own gates.** Works: every gate of the ritual that reads
   the tree is green with this file in it, BuildFlow in full included (the
   last two bullets of the Verified list). Open: govulncheck was not re-run
   after the file; it reads Go modules, not markdown. Blocker: none.
   Effort: done.

## c) NOT STARTED

Stopped by scope or by an owner instruction; nothing here is blocked by a
defect.

- The v0.10.0 release cut (T98) and the consumer sweep after it (T99): both
  wait for the owner's instruction, and the release also waits on the answer
  to `§g.2`.
- T102 and T103 exist as rows only; no test was written.
- The upstream docs-gates proposal (`archive` and routed rows): an idea in
  the ROADMAP, no issue filed.
- The BuildFlow filings (T85, T97): each needs verify-before-filing at
  source first.
- A red-master alarm (T78): waits on the destination (`§g.3`).
- The remaining rows (T42, T52, T53, T60, T79, T80, T86 to T90, T100):
  outside this session; every premise was re-checked on 2026-12-12.
- BuildFlow under a binary newer than the deployed one (T60).

## d) TOTALLY FUCKED UP

Nothing destructive shipped. Items 1 and 2 are new since the 05:07 report,
items 3 to 5 answer "what did you forget" and "what could you have done
better", and item 6 carries the 05:07 list forward.

1. **The public badge has been red for twelve hours.** Run 49023171985 on
   `a59c1f4` (lint job, step "Check formatting (dprint)") failed at 21:37 on
   2026-12-12; nothing was pushed since, and 49 commits sit locally.
   Severity: a public repository shows a failing badge; no code is broken,
   the test and coverage jobs of that run were green, and today's Fuzz and
   Stress runs passed. Root cause: the daemon pushed between a markdown edit
   and its `dprint fmt`. Mitigation: the fix is in local master and passes
   the CI's formatter version; the push is not mine to do. This is the third
   window of the unread-red class that T78 exists for.
2. **I wrote a wrong hour five times.** The 05:07 report and the T101 row
   said the badge went red at 20:35. That is the API's UTC clock; in CET the
   run was created at 21:35 and the lint job failed at 21:37, so the 05:07
   report's "eight and a half hours" was seven and a half. Found before
   09:22 by re-reading the run for this report. Fixed in T101 and in four
   dated notes; a grep of the archive finds the wrong hour nowhere else. Root
   cause: I read the API's creation time as local time while every other
   clock time in that report is CET. Rule in `§e.3`.
3. **The self-review came after the reports, not before.** The stale tool
   name was noticed at the end of the 05:07 pass and left unfixed; the wrong
   hour was not noticed at all. Both surfaced only because this pass re-read
   my own output against the source. Cost: one report and one living row
   carried a false time for about four hours; nothing was built on either.
4. **This continuation wrote nothing for its first three hours.** The
   request came at about 06:00, the first command ran at 06:09:38, the first
   edits landed before 09:22 and the pre-flight at 09:31:51. I spent the
   time reading and re-verifying before touching anything. Where the
   wall-clock went is not measured. Cost: a report asked for now is about
   four hours late. Rule in `§e.5`.
5. **What I forgot in the session.** Each is closed; the cost is named.
   - The full `buildflow` run after the `AGENTS.md` edit: cost one failed
     findings gate, found by the next full run, fixed the same night.
   - The pre-flight before the `TODO_LIST.md` header edit: no damage
     measured, because the battery stayed green; the step was still
     skipped.
   - The arrow sweep when a harvest retires rows: rows T51 and T92 to T94
     went, their archived arrows stayed, and two items turned up unharvested
     one battery run later.
   - The `.gitignore` entry before the tool that writes its ledger into the
     repo root: cost one committed local file (`dcea2b8`), trashed in
     `7bf7501`.
   - The scheduled runs before the 05:07 report: read an hour later, both
     green.
   - The scratch in `/tmp`: 33 entries (32 logs and one downloaded
     formatter) were still there when this continuation began; the three
     scratch clones were already gone.
   - The stale `annotate-*.py` sentence: noticed, planned for "on sight",
     left undone at 05:59, fixed this morning.
6. **Carried from the 05:07 report, none repeated since:** verdicts written
   ahead of the facts (`§d.2` there), one false evidence clause (`§d.3`),
   a 43-minute subagent stall (`§d.7`), and a re-wrap script that damaged a
   report once (`§d.8`). Each was caught and corrected in that session.
7. **The environment fought back.** `git fetch` over SSH hung with a
   stale multiplexing socket while seven other sessions' fetches on this
   host sat stuck, the oldest for two and a half hours; I read the remote
   state over the HTTPS API instead, and the fetch worked again at 09:23.
   Not a repository defect. Listed because the daemon's silence may share
   the cause, which I did not establish.

**Did you lie to me?** No intended lie. Three statements I wrote were false
when written and were corrected in the same session: the two the 05:07
report records, and the hour in item 2. None reached an archived verdict.
One class of claim in this report rests on the session's earlier runs
rather than on a fresh command, and the Not verified list says which.

## e) WHAT WE SHOULD IMPROVE

New since the 05:07 report, ranked by what each would have saved.

1. **Guard the `AGENTS.md` budget with a test (T102).** The cap is enforced
   by one BuildFlow step and otherwise by remembering. A one-line test turns
   the next slip into a red `go test` instead of a red findings gate one
   full run later. The file sits at 219 of 219 lines, so the next addition
   will trip it.
2. **Harden the two markdown gates (T103).** `scanMarkdownFile` skips to the
   end of the file after a fence that never closes and reports nothing;
   `itemCarriesVerdict` accepts any strike, with or without a verdict. CI
   runs these two tests and not the docs-gates battery, so in CI both cases
   pass green. Impact: a swallowed report tail or a verdict-less strike
   reaches the archive unseen.
3. **Stamp a time zone on every time taken from an API.** The GitHub API
   answers in UTC and this repo's reports speak CET; one unstamped hour
   became five wrong statements (`§d.2`). Write "21:37 CET" or "20:37 UTC",
   never a bare clock time, and prefer the job's own completion time over
   the run's creation time.
4. **Run the self-review before the first report of a session.** Two
   defects in my own output were found only by the second pass (`§d.3`).
5. **Write a requested report first and verify after.** Verification can
   follow as dated lines; a late report cannot be un-lated (`§d.4`).
6. **Wire the docs-gates battery into CI.** It is a ghost system: the
   battery exists, a session runs it by hand, nothing scheduled does. It
   found four red gates on one report this session. Value: high; integrate
   (the ROADMAP raw idea exists, row 6 of `§f`).
7. **One formatter version for CI and local.** CI checks with dprint 0.57.4
   and the repo formats with nixpkgs 0.65.0. They agree today and the red
   badge was a missed `fmt`, not a version clash; only the CI version
   decides the badge. Owner call in the ROADMAP.
8. **Let `docs-gates archive` accept routed reports.** An upstream proposal,
   now a ROADMAP raw idea. Value: one command instead of a five-step manual
   move per report.
9. **Delete scratch per step, not per session.** 33 entries waited in
   `/tmp` for the next context to find.
10. **A report per phase, not per session.** The session ran from 17:51
    yesterday into this morning in one context and was cut by its length at
    05:59 with the self-review unwritten. A report after each phase would
    have made that cut harmless.

**Carried from the 05:07 report (`§e.1` to `§e.7`) and where each lives
now:**

- `buildflow` after every `AGENTS.md` edit: the notes (File-by-file map)
  and T102.
- Grep the reports for retired row IDs at the end of a harvest: README,
  arrow rule 1.
- Verdicts after the step they describe: README, verdict-timing paragraph.
- Re-read each marker before the report: `§e.4` here; no other home.
- `.gitignore` before the tool that writes state: the notes, pre-flight
  bullet.
- Verify a CI red with the CI's tool version: ROADMAP, Local dprint
  pinning posture.
- Exact replacements instead of re-wrapping scripts: the reports only.

**Ghost systems (present, never wired):**

- The docs-gates battery (`§e.6`).
- `docs-gates freshness --land-parity`: listed in the tool's help; neither
  this continuation nor the 05:07 report's Verified list calls it. Its
  value is not established; leave it.
- `docs-gates archive`: usable only on reports without routed rows, which
  is none of this session's five (`§e.8`).

**Split brains (one fact, two places):**

- `annotate-*.py` against `annotate.go`: fixed this morning.
- "maximum 220 lines" against "budget 219 `wc -l` lines": both stand in one
  paragraph of the notes; T102 would pin the number that is enforced.
- The red-since time lived in T101 and in the 05:07 report and was wrong in
  both; both are corrected (`§d.2`).
- Two checkers for "a struck item carries a verdict", the repo test and the
  docs-gates annotate gate, with different strength (T103).
- Two ROADMAP bullets are both titled "CI hardening ideas (unscoped)".
  Seen while routing this report's arrows; not read further, not merged.

**Removed something useful?** Nothing found. The five paths deleted since
origin are the old locations of the moved reports; T95 and T51, T92 to T94
were done work; the committed ledger was local state.

**Scope creep:** the plan had nine steps. The extras were the GitHub render
check, the line-count drill and the full BuildFlow run, each triggered by a
gate finding or by a gap in a Verified list. The one unplanned edit with
side effects was the `AGENTS.md` pointer sentence that broke the line
budget. The timestamp correction was not planned either; it repairs my own
output.

**Tests:** coverage 100.0%, race ten times green, daily fuzz and stress
green; no library test was red or flaky in anything this session ran. The
gaps are all in the doc guards: T103, T79, T102, and the battery outside
CI.

**Re-verification of inherited claims:** in this continuation I re-read
against their source the two markdown gate functions, the writer's marker
kinds, the line-budget paragraph, three docs-gates functions and the
archive help text, seven commit hashes, the remote tip and the run list.
One failed: the hour. The Go battery numbers above are the session's own
earlier runs, read back from their logs.

## f) Things to get done next (ranked, 33 rows)

Every open row of the living docs, plus the three routed by this report. I
found no 34th that is not padding; the deferred raw ideas (further jitter
strategies, `OnSuccess`, the documentation site) wait on a recorded decision
or on a v1.0 tag and are not listed. Every row names the living line that
owns it.

| #  | Task                                                                                                                                                                                                                        | Size | Impact / note                                            |
| -- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---- | -------------------------------------------------------- |
| 1  | Owner: push `master` (49 commits ahead, origin red since 2026-12-12 21:37 CET) and read the CI run on the new tip **→ routed to TODO_LIST, the "Owner: push" row**                                                          | S    | Critical; public badge red for twelve hours              |
| 2  | Owner: confirm or revert the `go 1.27` re-pin **→ routed to ROADMAP Open questions, the "go-pin endgame" record**                                                                                                           | S    | Critical; unblocks rows 3 and 4                          |
| 3  | Owner: cut v0.10.0 (minor bump: the re-pin raises the minimum Go version) **→ routed to TODO_LIST, the "Owner: cut v0.10.0" row**                                                                                           | M    | High; needs an owner instruction                         |
| 4  | Consumer sweep after v0.10.0 (go-cqrs-lite `middleware/`, ritual suites with `-race`) **→ routed to TODO_LIST, the "Consumer sweep after v0.10.0" row**                                                                     | M    | High; blocked by row 3                                   |
| 5  | CI red-master alarm: required checks, a merge queue, or a watchdog workflow **→ routed to TODO_LIST, the "CI red-master alarm: required checks, a merge queue, or a watchdog workflow that pings on non-green master" row** | M    | High; third unread red window; the destination is `§g.3` |
| 6  | Scheduled CI job that runs the docs-gates battery **→ routed to ROADMAP raw ideas, the "Doc-freshness scheduled CI job" entry**                                                                                             | M    | High; today it runs only when a session remembers        |
| 7  | Guard test for the `AGENTS.md` line budget **→ routed to TODO_LIST, the "Guard test for the `AGENTS.md` line budget" row**                                                                                                  | S    | Medium; the file is at 219 of 219 lines                  |
| 8  | Harden the two markdown gates (unclosed fence, strike without a verdict) **→ routed to TODO_LIST, the "Harden two markdown gates that pass silently today" row**                                                            | S    | Medium; both pass green in CI today                      |
| 9  | One dprint version for CI and local **→ routed to ROADMAP Open questions, the "Local dprint pinning posture" question**                                                                                                     | S    | Medium; owner call                                       |
| 10 | `docs-gates archive` and routed rows: file the upstream proposal **→ routed to ROADMAP raw ideas, the "`docs-gates archive` and routed rows" entry**                                                                        | M    | Medium; repo: docs-gates; saves a five-step manual move  |
| 11 | Rebuild the BuildFlow binary, then re-check the `AGENTS.md` line count **→ routed to TODO_LIST, the "Rebuild/reinstall the BuildFlow binary after concurrent sessions settle" row**                                         | S    | Medium; decides `§b.2`                                   |
| 12 | Daemon runs the repo guard tests before each commit (fleet tooling) **→ routed to ROADMAP Open questions, the "Should the auto-commit daemon run repo guard tests pre-commit" question**                                    | M    | Medium; three fossilized red states so far               |
| 13 | Daemon commit-message policy: one reviewable change per hash **→ routed to ROADMAP Open questions, the "Daemon commit-message policy" question**                                                                            | S    | Medium; `done at` hashes name heuristic batches          |
| 14 | Dependabot: merge the PRs, disable the watchers, or keep the watchlist **→ routed to ROADMAP Open questions, the "Dependabot: merge path or noise" question**                                                               | S    | Medium; owner call                                       |
| 15 | SECURITY.md: decide the response-time numbers **→ routed to ROADMAP Open questions, the "SECURITY.md response-time numbers" question**                                                                                      | S    | Medium; public document, agent-invented numbers          |
| 16 | Tools-pin topology: keep the nested `tools/` module or fold it in **→ routed to ROADMAP Open questions, the "Tools-pin topology: keep the nested `tools/` module or fold it in" question**                                  | S    | Medium; gates a guard for the `tools/go.mod` go line     |
| 17 | File the two BuildFlow issues after verify-before-filing **→ routed to TODO_LIST, the "File the two BuildFlow issues (verify-before-filing first, at source)" row**                                                         | M    | Medium; two reproduced defects                           |
| 18 | Table-driven self-tests for the docs-gate scanner edges **→ routed to TODO_LIST, the "Table-driven self-tests for the docs-gate scanner edges" row**                                                                        | M    | Medium; sibling of row 8                                 |
| 19 | Extend marker gating to `docs/planning/archived/*.md` **→ routed to TODO_LIST, the "Extend marker gating to `docs/planning/archived/*.md`" row**                                                                            | S    | Medium; four annotated plans stand outside the gate      |
| 20 | go-paperless: retire the chain-digging workaround in its consumer docs **→ routed to TODO_LIST, the "go-paperless: retire the `errors.AsType` chain-digging workaround in its consumer docs" row**                          | S    | Low; other repo                                          |
| 21 | `ExampleDoWithValue` error-surface example showing the promoted code **→ routed to TODO_LIST, the "`ExampleDoWithValue` error-surface example: show the promoted outermost code on failure" row**                           | S    | Low; companion to the promotion docs                     |
| 22 | Adopt `errorfamilytest.AssertCode` and `AssertFamily` in the promotion tests **→ routed to TODO_LIST, the "Adopt `errorfamilytest.AssertCode`/`AssertFamily` in the promotion tests" row**                                  | S    | Low; no new dependency                                   |
| 23 | Benchmark the extra terminal-error allocation **→ routed to TODO_LIST, the "Benchmark the extra terminal-error allocation" row**                                                                                            | S    | Low; cost unmeasured                                     |
| 24 | Stress harness: fold the `DoWithValue` check into the same loop **→ routed to TODO_LIST, the "Stress harness: fold the `DoWithValue` consistency check into the same loop" row**                                            | S    | Low; halves the harness cost                             |
| 25 | go-cqrs-lite: remove the stale trailing comment in `middleware/v4/go.mod` **→ routed to TODO_LIST, the "Remove the stale trailing comment" row**                                                                            | S    | Low; other repo                                          |
| 26 | File the BuildFlow run-noise observations upstream after verify-before-filing **→ routed to TODO_LIST, the "File the BuildFlow run-noise observations upstream after verify-before-filing" row**                            | S    | Low; repo: BuildFlow                                     |
| 27 | Dependabot watchlist: the next actions-group PR and the `/tools` bump flow **→ routed to TODO_LIST, the "Dependabot watchlist: observe the post-merge auto-rebase when the next actions-group PR opens" row**               | S    | Low; the policy question is row 14                       |
| 28 | Per-push flake net: raise CI repetition or keep nightly-only **→ routed to ROADMAP Open questions, the "Per-push flake net: raise CI repetition or keep nightly-only" question**                                            | S    | Low; 1 to 2 extra minutes per push                       |
| 29 | Fleet lychee policy: authenticated checks or namespace exclusion **→ routed to ROADMAP Open questions, the "Fleet lychee policy: authenticated checks or namespace exclusion" question**                                    | S    | Low; owner call                                          |
| 30 | Fleet audit of the committed BuildFlow skip dispositions **→ routed to ROADMAP Open questions, the "Fleet audit of `.buildflow.yml` skips" question**                                                                       | S    | Low; owner call                                          |
| 31 | Index and backlog conventions for planning files **→ routed to TODO_LIST, the "Index/backlog conventions: a State convention for planning-file rows" row**                                                                  | S    | Low                                                      |
| 32 | Sweep archived plans for `done at` hashes that resolve to nothing **→ routed to TODO_LIST, the "hashes that point at unreachable pre-amend objects" row**                                                                   | S    | Low                                                      |
| 33 | Read the two ROADMAP bullets that share a title and merge or separate them **→ routed to ROADMAP raw ideas, the "CI hardening ideas (unscoped, harvested 2026-09-16" entry**                                                | S    | Low; possible split brain, not read yet                  |

## g) Questions I can NOT figure out myself

1. **Do you push `master` now, or do I keep waiting for the daemon?** The
   badge has been red since 21:37 yesterday and 49 commits sit locally,
   among them the one-line formatting fix; the CI's formatter version
   passes on this tree. I cannot push without your instruction. The daemon's
   last push is the one that went red, and its path to GitHub was hanging
   this morning, so waiting may not be safe today.
2. **Does the `go 1.27` re-pin stand?** Asked on 2026-12-11, on 2026-12-12
   and in the 05:07 report. The decision stands by inference (your fleet
   sweep of 2026-11-29, the first-party stack). An explicit yes unblocks
   the v0.10.0 cut and the consumer sweep; a no reverts the sweep and moves
   go-error-family back to v0.11.0.
3. **Where should a red-master alarm go?** T78 names the mechanisms. A
   watchdog needs a destination (issue, e-mail, chat webhook) that only you
   can choose; this repository has no notification wiring to copy, and this
   window is the third.

_Point-in-time snapshot started 2026-12-13 09:31 CET. Nothing was committed,
pushed or tagged by the session; the auto-commit daemon owns the commits._
