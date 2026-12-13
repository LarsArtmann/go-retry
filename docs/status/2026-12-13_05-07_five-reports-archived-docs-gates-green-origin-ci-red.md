# Status 2026-12-13 05:07 — five reports archived, docs-gates green, origin CI still red

**Created:** 2026-12-13 05:07 · Crush (DeepSeek-V4.1-Flash) session · backlog
basis: steps E to I of the nine-step plan in the 2026-12-12 05:17 report
(now archived) plus what this continuation found on the way.

Session scope: the owner's standing instruction (read, understand, research,
reflect; break the work into steps, execute and verify them one at a time;
keep going until everything works), applied to the tail of the 2026-12-12
plan. The session ran from the late afternoon of 2026-12-12 (its first
commit is 17:51) to 01:05 on 2026-12-13 and again from 04:15 to 05:07; the
earlier part is recorded in the archived 2026-12-12 05:17 report and its
verdicts, and this report re-verifies the claims it relies on instead of
repeating them. Nothing outside that plan was researched, except where a
gate finding demanded it.

**Verified here** (commands run in this session; exit codes read from the
terminal, not from memory). Repo state at writing: master `dcea2b8`, 43
commits ahead of `origin/master` (`a59c1f4`).

- `docs-gates run .` exits 0 with all ten gates PASS: audit-all replays 27
  reports and finds 0 unharvested items; the annotate gate reads 1,385 struck
  items in 33 files and reports 0 findings; cadence reads ARCHIVE-HEALTHY.
  Measured first at 01:02 and again after every later edit to a living doc,
  and as the last step after this report landed.
- Go battery on `d8d1fc3`: `gofmt -l .` prints nothing; `go vet ./...` and
  `go -C tools vet ./...` exit 0; `go test ./... -race -count=10` exits 0;
  `go test -cover ./...` prints `coverage: 100.0% of statements`;
  `golangci-lint run ./...` prints `0 issues.`; `golangci-lint config
  verify` exits 0. No Go file changed after that commit.
- `./scripts/check-docs.sh` exits 0: doc guard tests, dprint, compare links
  ("docs battery: all green").
- `GOTOOLCHAIN=go1.27.5 govulncheck ./...` and the same with `-C tools` both
  print "No vulnerabilities found."
- `BUILDFLOW_NO_RESULT_CACHE=1 buildflow --format finding` at `ba6eea6`:
  exit 0, "85 success, 0 failed, 0 skipped", 6 warnings and 0 errors (the
  same six the 2026-12-12 report dispositioned: erraudit twice, securitymd,
  stdlib2lo three times).
- Origin CI: `gh run view 49023171985` shows the lint job failed at "Check
  formatting (dprint)" on `a59c1f4`; the coverage and test jobs succeeded.
- The CI-pinned formatter, dprint 0.57.4 (downloaded from its GitHub
  release), fails `check` on a scratch clone of `a59c1f4` (exit 20,
  `docs/engineering-notes.md`) and passes on local HEAD `d8d1fc3` (exit 0).
  `git diff --name-status a59c1f4..HEAD` lists no Go, workflow or module
  file: markdown files, `tools/LICENSE`, and the ledger of `§d.6` (added
  and trashed again).
- Both row gates (`docs-gates rows --strict`, `rows --bare`) exit clean on
  each of the five reports before the move.
- The annotation writer's output on the 2026-12-11 and 2026-12-12 reports is
  additive: with whitespace and strike markers removed, the old text is an
  ordered subsequence of the new. The hashes the verdicts cite (`70ae0ef`,
  `f03837a`, `c0fab05`) resolve with `git show --stat`. All 82 quoted arrow
  titles in the five reports exist in the living docs.
- GitHub's GFM API renders the five archived reports with 586 `<del>` spans,
  no raw `~~` outside code and no `<pre>` block (no accidental fence).
- Line-count drill for `AGENTS.md`: BuildFlow's go-structure-linter step
  reports 221 lines on a clone of `2710976` (220 by `wc -l`); the standalone
  linter `bdf521e4` passes the same tree.
- goreportcard.com serves the sunset notice (fetched 2026-12-13).
- The 12 newest `ci.yml` runs: every failing job ran under two minutes and
  failed at a named step (coverage floor, race test or lint), never a
  timeout.

**Not verified here:**

- CI on the current local master. It is not pushed: I may not push, and the
  daemon has not pushed since 2026-12-12 20:35. That the push turns the
  badge green rests on the local dprint 0.57.4 run and on the absence of
  code changes, not on a GitHub run. Corrected 2026-12-13 09:30: every
  "20:35" in this report is the API's UTC clock time; in CET the run that
  went red was created at 21:35 and its lint job failed at 21:37.
- The row gates ran on the five reports moved tonight only. 16 of the 22
  older archived reports fail both row gates by design (pre-canon `§a`
  tables and unstruck "Open" rows) and were left alone; the battery does not
  read them.
- No claim-level re-verification of archived report contents (closed
  history), and no factual re-sweep of the 23 reports archived before
  tonight.
- BuildFlow under a binary newer than `b4156bb`: not run (T60). Whether the
  line-count discrepancy is the old binary or a defect in BuildFlow is open.
- Today's scheduled Stress run (04:33 UTC) had not started at writing; the
  Fuzz run of 03:26 UTC was still running.

## a) FULLY DONE

1. **The two leftover verdicts are written.** The 2026-10-28 00:20 report
   `§b.2`: `~23:50` and `~2 min` became `≈23:50` and `≈2 min` (a strike
   opening next to a leading tilde creates a code fence; the status README
   sanctions the repair), then the writer struck the item. The 2026-10-27
   22:10 report `§b.2` (the writer refuses it, its own text holds two tildes
   in a code span) carries a hand-appended dated verdict.
2. **The archive repair is finished.** The annotate gate read 13 findings at
   00:05 and reads 0 since 00:50 (62 at the start of the late session). 12
   struck items in five archived reports carry a marker word the gate can
   read, each checked against the repository before it was written (the
   `WithRandomSource` landing, the stay-count-based decision, the 30-minute
   fuzz campaign, the corpus-mirror guard, the markdown walk that covers
   `docs/planning/`). One archived line got back the opening backtick it had
   lost at its first commit, which is what let dprint strip its spaces on
   every pass. Five more items closed: two "explicitly closed" rows in the
   2026-09-13 12:20 report, one superseded row in its 14:48 report, and the
   two bench rows in the 2026-09-17 05:53 report.
3. **Audit-all reads 0 unharvested.** The harvest of 2026-12-12 had retired
   `TODO_LIST.md` rows T51, T92, T93 and T94 and left archived arrows naming
   them; the battery surfaced two as unharvested. Both are now struck with
   evidence, and twelve dated notes close the sibling arrows in those
   reports and in the 2026-09-18 05:41 report.
4. **The 2026-12-11 and 2026-12-12 reports are annotated** (84 `§f` rows and
   24 prose items through the docs-health writer, by a subagent; verified
   here as listed under Verified). Three verdicts that the map had worded
   ahead of the facts ("annotated and archived (2026-12-12)", "measured
   green") were corrected to the real dates after the facts landed.
5. **Five reports are archived**: 2026-10-27 22:08, 2026-10-27 22:10,
   2026-10-28 00:20, 2026-12-11 22:30 and 2026-12-12 05:17. Each carries a
   Live-remainder banner that names the owning sections, passed both row
   gates before the move, was moved with `git mv` and has an index row in
   `docs/status/README.md`. Daemon commit `7e78863` records the renames. The
   archive now holds 28 reports; `docs/status/` holds the index and this
   report.
6. **The docs-gates battery is green** (ten gates, exit 0). The 2026-12-11
   report had four of its gates red.
7. **T95 is retired** from `TODO_LIST.md`; the header now reads eleven rows
   closed and four added. Daemon commit `debcf51`.
8. **The durable rules are written down**: the archive ritual and three arrow
   rules in `docs/status/README.md`; what the two tools do and refuse, and
   the real `AGENTS.md` budget, in `docs/engineering-notes.md`; one pointer
   sentence in the `AGENTS.md` annotate bullet.
9. **The full battery passes** (see Verified): race ten times, coverage
   100.0%, lint 0 issues, doc battery, govulncheck root and `tools/`.
10. **The full BuildFlow run passes with 0 errors**, run once without the
    result cache. Its first run tonight failed on one finding, fixed in the
    same session (`§d.4`).
11. **The origin CI red is diagnosed with the CI's own tool version**: dprint
    0.57.4 fails on the pushed commit and passes on local HEAD, and nothing
    but markdown changed in between.
12. **GitHub-side rendering of the five archived reports is verified** (586
    `<del>` spans, no raw strike markers, no accidental code fence).

## b) PARTIALLY DONE

1. **Origin `master` is still red.** Works: the cause is known, the fix is
   local, and the CI's formatter version passes on local HEAD. Open: a push
   and a read of the run on the new tip. Blocker: pushing needs the owner or
   the daemon (43 commits ahead at writing). Effort: S, one push.
   **→ routed to TODO_LIST, the "Owner: push" row**
2. **BuildFlow's line count of `AGENTS.md` is explained only halfway.** The
   step counts one line more than `wc -l` and than the standalone linter;
   whether the binary `b4156bb` or BuildFlow itself is the cause is not
   located. Workaround: keep `wc -l AGENTS.md` at 219. Blocker: none;
   re-check after the rebuild. Effort: S.
   **→ routed to TODO_LIST, the "Rebuild/reinstall the BuildFlow binary after concurrent sessions settle" row**

## c) NOT STARTED

Stopped by scope or by an owner instruction, none blocked by a defect:

- The v0.10.0 release cut (T98) and the consumer sweep after it (T99): both
  need the owner's instruction.
- The upstream BuildFlow filings (T85, T97): each needs verify-before-filing
  at source first.
- The remaining `TODO_LIST.md` rows (T42, T52, T53, T78 to T80, T86 to T90,
  T100): outside this session's plan; every premise was re-checked on
  2026-12-12.

## d) TOTALLY FUCKED UP

Nothing destructive shipped; every item below was caught in this session.

1. **Red master on GitHub for eight and a half hours and counting.** Run
   49023171985 (`a59c1f4`, lint job, "Check formatting (dprint)") went red
   on 2026-12-12 20:35 and nothing was pushed since. Corrected 2026-12-13
   09:30: 20:35 is UTC; the lint job failed at 21:37 CET, so the window was
   seven and a half hours at 05:07. Severity: a public
   repository shows a failing badge; no code is broken and the test and
   coverage jobs were green. Root cause: the daemon pushed between a markdown
   edit and its `dprint fmt`. Mitigation: the fix is in local master; the
   push is not mine to do. This is the third occurrence of the unread-red
   class that T78 exists for.
2. **Verdicts were written ahead of the facts.** At 00:35 the annotations of
   the 2026-12-11 and 2026-12-12 reports already said the three older
   reports were "annotated and archived (2026-12-12)" and that docs-gates was
   "measured green". The move happened at about 01:00 and green was first
   measured at 01:02. Severity: had the session stopped in between, the
   archive would carry two false verdicts. Root cause: my verdict map
   described the plan, not the state. Mitigation: corrected to the real
   dates once the facts landed. Lesson: a verdict that describes a later
   step is written after that step.
3. **One evidence clause I wrote was false.** The 2026-09-13 14:48 report's
   timeout item got "the 12 newest runs each finished within two minutes",
   read off a run list that included four 30-minute fuzz campaigns and older
   CI runs of up to 15 minutes. Caught on a re-read of tonight's markers;
   replaced with what the job data shows (no failing job near the timeout).
4. **My own `AGENTS.md` edit failed the BuildFlow findings gate.** Two added
   pointer lines brought the file to 220 `wc -l` lines and BuildFlow
   reported 221. The doc battery and `go test` were green; only the full
   `buildflow` run saw it. Fixed to 219; the off-by-one is now in the notes.
5. **The harvest retired `TODO_LIST.md` rows without sweeping the arrows
   that named them.** Two archived items went unharvested and were found only
   by the next battery run. Closed tonight; the sweep is now a rule.
6. **A local state file entered the history.** The pre-flight wrote its
   ledger `.docs-gates-preflight.json` into the repo root and the daemon
   committed it (`dcea2b8`) minutes before `.gitignore` listed it. Trashed
   right after; the ignore entry stands.
7. **A subagent lost 43 minutes to a dead local model proxy** (connection
   refused), wrote nothing, and completed the job after a resume.
8. **A re-wrap script of mine damaged this report once.** It treated
   consecutive list items as one paragraph and dropped the bullet markers;
   caught by reading the file back and fixed by rewriting it before anything
   else read it.

## e) WHAT WE SHOULD IMPROVE

1. **Run the full `buildflow` after every `AGENTS.md` edit.** The line budget
   is enforced there and nowhere else; impact: one failed gate per slip.
   Written into the notes; consider a one-line guard test that counts 219.
2. **End every harvest with a grep of `docs/status` for the retired row
   IDs.** Impact: stale arrows surface one battery run later, as unharvested
   items that look like someone else's. Now arrow rule 1 in the status
   README.
3. **Write verdicts after the step they describe.** Impact: false archive
   entries when a session is interrupted (`§d.2`).
4. **Re-read each marker written for a gate before the report.** The false
   clause in `§d.3` passed the gate it was written for, because the gate
   checks the marker word, not the evidence.
5. **List local state files in `.gitignore` before running the tool that
   writes them.** With the daemon committing every few minutes, "untracked"
   lasts minutes.
6. **Verify a CI red with the CI's pinned tool version.** The repo formats
   with nixpkgs dprint 0.65.0 and CI checks with 0.57.4; tonight both agree,
   but only the second one decides the badge. The pinned-version question is
   already a ROADMAP open question.
7. **Edit a document with exact replacements, never by re-wrapping it with a
   script.** The damage in `§d.8` came from joining lines by rule instead of
   replacing known text.

## f) Things to get done next (ranked)

Every row names the living-doc line that owns it; only row 1 is new work.

| #  | Task                                                                                                                                                                                                                        | Size | Impact / note                                                          |
| -- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---- | ---------------------------------------------------------------------- |
| 1  | Owner: push `master` (43 commits ahead, origin CI red since 2026-12-12 20:35 UTC, 21:35 CET) and read the CI run on the new tip **→ routed to TODO_LIST, the "Owner: push" row**                                            | S    | Critical; the badge is red, the fix is local                           |
| 2  | Owner: cut v0.10.0 (minor bump: the `go 1.27` re-pin raises the minimum Go version) **→ routed to TODO_LIST, the "Owner: cut v0.10.0" row**                                                                                 | M    | High; needs an owner instruction                                       |
| 3  | Consumer sweep after v0.10.0 (go-cqrs-lite `middleware/`, ritual suites with `-race`) **→ routed to TODO_LIST, the "Consumer sweep after v0.10.0" row**                                                                     | M    | High; blocked by row 2                                                 |
| 4  | CI red-master alarm: required checks, a merge queue, or a watchdog workflow **→ routed to TODO_LIST, the "CI red-master alarm: required checks, a merge queue, or a watchdog workflow that pings on non-green master" row** | M    | High; third unread red window                                          |
| 5  | Rebuild the BuildFlow binary, then re-check the `AGENTS.md` line count **→ routed to TODO_LIST, the "Rebuild/reinstall the BuildFlow binary after concurrent sessions settle" row**                                         | S    | Medium; decides whether `§b.2` is a stale binary or a BuildFlow defect |
| 6  | File the BuildFlow run-noise observations upstream after verify-before-filing **→ routed to TODO_LIST, the "File the BuildFlow run-noise observations upstream after verify-before-filing" row**                            | S    | Medium; repo: BuildFlow                                                |
| 7  | File the two BuildFlow issues after verify-before-filing **→ routed to TODO_LIST, the "File the two BuildFlow issues (verify-before-filing first, at source)" row**                                                         | M    | Medium; two reproduced defects                                         |
| 8  | go-paperless: retire the chain-digging workaround in its consumer docs **→ routed to TODO_LIST, the "go-paperless: retire the `errors.AsType` chain-digging workaround in its consumer docs" row**                          | S    | Low; other repo                                                        |
| 9  | `ExampleDoWithValue` error-surface example showing the promoted code **→ routed to TODO_LIST, the "`ExampleDoWithValue` error-surface example: show the promoted outermost code on failure" row**                           | S    | Low; companion to the promotion docs                                   |
| 10 | Adopt `errorfamilytest.AssertCode` and `AssertFamily` in the promotion tests **→ routed to TODO_LIST, the "Adopt `errorfamilytest.AssertCode`/`AssertFamily` in the promotion tests" row**                                  | S    | Low; no new dependency                                                 |
| 11 | Benchmark the extra terminal-error allocation **→ routed to TODO_LIST, the "Benchmark the extra terminal-error allocation" row**                                                                                            | S    | Low; cost unmeasured                                                   |
| 12 | Stress harness: fold the `DoWithValue` check into the same loop **→ routed to TODO_LIST, the "Stress harness: fold the `DoWithValue` consistency check into the same loop" row**                                            | S    | Low; halves the harness cost                                           |
| 13 | Table-driven self-tests for the docs-gate scanner edges **→ routed to TODO_LIST, the "Table-driven self-tests for the docs-gate scanner edges" row**                                                                        | M    | Medium; a parser regression fails green today                          |
| 14 | Extend marker gating to `docs/planning/archived/*.md` **→ routed to TODO_LIST, the "Extend marker gating to `docs/planning/archived/*.md`" row**                                                                            | S    | Medium; four annotated plans stand outside the gate                    |
| 15 | Dependabot watchlist: the next actions-group PR and the `/tools` bump flow **→ routed to TODO_LIST, the "Dependabot watchlist: observe the post-merge auto-rebase when the next actions-group PR opens" row**               | S    | Low; the policy question sits in row 20                                |
| 16 | Index and backlog conventions for planning files **→ routed to TODO_LIST, the "Index/backlog conventions: a State convention for planning-file rows" row**                                                                  | S    | Low                                                                    |
| 17 | Sweep archived plans for `done at` hashes that resolve to nothing **→ routed to TODO_LIST, the "hashes that point at unreachable pre-amend objects" row**                                                                   | S    | Low                                                                    |
| 18 | go-cqrs-lite: remove the stale trailing comment in `middleware/v4/go.mod` **→ routed to TODO_LIST, the "Remove the stale trailing comment" row**                                                                            | S    | Low; other repo                                                        |
| 19 | SECURITY.md: decide the quoted response-time numbers **→ routed to ROADMAP Open questions, the "SECURITY.md response-time numbers" question**                                                                               | S    | Medium; public document, agent-invented numbers                        |
| 20 | Dependabot: merge path, disable, or watchlist **→ routed to ROADMAP Open questions, the "merge path or noise" question**                                                                                                    | S    | Medium; four PRs closed unmerged                                       |
| 21 | Tools-pin topology: keep the nested `tools/` module or fold it in **→ routed to ROADMAP Open questions, the "keep the nested `tools/` module or fold it in" question**                                                      | S    | Medium; gates a guard for `tools/go.mod`                               |
| 22 | Local dprint pinning posture (CI 0.57.4 against nixpkgs 0.65.0) **→ routed to ROADMAP Open questions, the "Local dprint pinning posture" question**                                                                         | S    | Low; both versions agree tonight                                       |
| 23 | Doc-freshness scheduled CI job that runs the docs-gates battery **→ routed to ROADMAP raw ideas, the "Doc-freshness scheduled CI job" entry**                                                                               | M    | Medium; five weeks of red gates went unread                            |

## g) Questions I can NOT figure out myself

1. **Do you push `master` now, or should I keep waiting for the daemon?**
   Origin has shown a red badge since 2026-12-12 20:35 UTC (21:35 CET); 43
   commits sit locally, among them the one-line formatting fix. I verified
   with the CI's own dprint 0.57.4 that the pushed commit fails and local
   passes, and that no Go, workflow or module file changed in between. I
   cannot push without your instruction. If the answer is "wait", T101 says
   so and retires itself when the daemon pushes.
2. **Does the `go 1.27` re-pin stand?** Unchanged since 2026-12-11: the
   decision stands by inference (your 2026-11-29 fleet sweep, the root
   directive since 2026-11-04, the first-party stack), and the ROADMAP
   record says so. An explicit yes closes it; a "hold 1.26" reverts the
   sweep and moves go-error-family back to v0.11.0.
3. **Where should a red-master alarm go?** T78 names the mechanisms (required
   checks, merge queue, watchdog). A watchdog needs a destination (issue,
   e-mail, chat webhook) that only you can choose; this repository has no
   notification wiring to copy.
4. **Which numbers belong in SECURITY.md?** The response-time line was
   agent-invented; keep, adjust or drop it (ROADMAP open question).
