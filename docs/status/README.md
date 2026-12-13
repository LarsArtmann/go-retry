# Status reports

Point-in-time session snapshots. **A report is never edited to stay current.**
When its items resolve, it is annotated inline (`~~item~~ done at <hash>` /
`→ routed to <file>` / `**Won't implement — reason**`) and then moved here.
The living docs — `TODO_LIST.md`, `ROADMAP.md`, `CHANGELOG.md`, `FEATURES.md`
— are the only current sources; never read an archived report as a backlog.

**Annotation/archive convention** (decided 2026-09-13): hand-written inline
markers use explicit variants — `done at <short-hash>`, `→ routed to
<destination>`, `**Won't implement — reason**`; the docs-health skill's
`assets/annotate.go` writer (run with `go run`; kinds `h`/`v`/`p`/`w`/`n`/`r`/`s`)
remains the tool for batch numbered-table/prose runs. Narrative sections that
carry their own resolution (ledgers, retro notes) are deliberately left
unmarked. HARVEST routes items forward with **verify-before-routing** — a
harvested item's premise is checked against code before it becomes a TODO row.

Two archive-edit rules live here so they are policy, not anecdote:
**format-only repairs** — in `archived/`, fixing pairing, backticks, and
table padding is legitimate; supplying missing table content never is, even
when the value seems inferable (near-miss 2026-09-18 §d.3). And the
gesture-set extension rule: when a new verdict phrasing fails
`TestArchivedReportItemsCarryVerdicts`, the fix is a conscious extension of
the recognizer in `docs_test.go` in the same change — never a rewording of
the archive to fit today's patterns.

**Concurrent sessions (decided 2026-12-12):** when two sessions annotate the
same report, verdicts are additive. A verdict already on an item stands; a
later session appends its own next to it, or a dated correction, and never
rewrites the first. The annotation writer refuses lines that already carry a
verdict, so a second pass re-runs its dry-run and skips those lines instead
of forcing the write.

**Verdict timing (learned 2026-12-13):** a verdict is written after the step
it describes and read back against the run it cites, never from the plan.
Verdicts worded ahead of the facts put an archive date and a "measured
green" into reports that were still open at the time.

**Archive ritual (decided 2026-12-13):** a routed row stays unstruck and its
arrow quotes the current title of the living row it names. The move is done
by hand, in this order: `docs-gates rows --strict` and `docs-gates rows
--bare` on the report, a `> **Live remainder:**` banner above the title that
names the owning sections, `git mv`, an index row, then the battery.
`docs-gates archive` skips any report whose `§f` still carries routed rows.
A table that is a reference and not a list of items (the file map of the
2026-12-12 report) carries `<!-- check-rows:ledger -->` instead of verdicts.

**Arrow rules (each paid for once in the 2026-12-13 pass):**

1. **A retired or retitled `TODO_LIST.md` row stales every archived arrow
   that names it.** The next `docs-gates run .` lists the ones that no longer
   resolve under audit-all; close them in the same change with a dated verdict
   that says where the work went.
2. **Never quote a title in a note appended beside a routed arrow.** The route
   check reads the quoted text as the arrow's destination and reports it
   missing.
3. **Strike nothing on a line that begins with `~`.** Next to the strike's
   opener, `~23:50` opens a tilde code fence; write `≈` first (strikethrough
   rule 2 below).

**How to read an archived report** (2026-09-17): `~~struck text~~ done at` `hash` marks the item shipped; `**Won't implement — reason**` and
`NOT-DO/DUPLICATE` mark it closed without shipping; `→ routed to <file>`
means the open work moved to a living doc (follow the pointer, not the
archive); untouched numbered items are still open. Table rows carrying
`Verdict`/`Status` columns express the same verdicts column-wise.

**Strikethrough rendering rules** (learned 2026-09-17 the hard way — three
bug classes left raw `~~` visible on GitHub across 8 archived files, since
repaired; verified via GitHub's GFM API renderer):

1. A closing `~~` must sit **directly after the struck text's last
   character** — a space before it (`text. ~~**— done**`) prevents the closer
   from binding, and the whole span renders literally. Write
   `text.~~ **— done**`.
2. **No single `~` inside a span** (`~20 lines`, `~1 h`): a lone tilde kills
   the pairing. Write `≈20` instead.
3. **Every span must close in the same paragraph** — an opener without its
   closer swallows the following text into the strike (and a `~~` mentioned
   inside backticks is inert, which is fine for convention examples like
   `` `~~item~~` ``).

These rules are enforced by the repo-doc guard tests in `docs_test.go`
(strike classes, per-cell code spans, archive marker completeness,
index↔archive consistency); run them via `./scripts/check-docs.sh`. The one
archived HTML report is out of scope by design: it carries no strikethrough
or list markup (zero `<del>` spans; its Status column is HTML) and is
parse-validated instead.

| Report                                                                                                                                                                                                  | Session                                                                                                       | State                                                                                                                                                                                                                                       |
| ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| [2026-12-12 05:17 — pin guards hardened, CI conforms to the fleet policy, oversized files split](archived/2026-12-12_05-17_pin-guards-hardened-ci-conforms-oversized-files-split.md)                    | Steps A–D of a nine-step plan: pin-guard hardening, CI trigger conformance, the file split                    | Fully annotated 2026-12-13 (`§b`/`§f`/`§g` verdicts; `§c` closed by one dated note; `§a`/`§d`/`§e` narrative left as-is); open tails routed to `TODO_LIST.md` (T52, T53, T60, T78–T80, T85–T90, T97) / `ROADMAP.md` questions and raw ideas |
| [2026-12-11 22:30 — go pin re-pinned to 1.27, three red guards green, action allowlist re-verified](archived/2026-12-11_22-30_go-pin-re-pinned-to-1.27-guards-green-allowlist-re-verified.md)           | Deliberate `go 1.27` re-pin; the three pin guards green; action-input allowlist re-verified                   | Fully annotated 2026-12-13 (`§b`–`§g` verdicts; `§a`/`§d`/`§e` narrative left as-is); open tails routed to `TODO_LIST.md` (T42, T52, T53, T60, T78–T80, T85–T90, T97–T99) / `ROADMAP.md` questions                                          |
| [2026-10-28 00:20 — v0.9.0 published end-to-end, consumer sweep baselined](archived/2026-10-28_00-20_v090-published-consumer-sweep-baselined.md)                                                        | The v0.9.0 release train; T77 consumer sweep baseline                                                         | Fully annotated 2026-12-12 (`§b`–`§g` verdicts; `§a`/`§d`/`§e` narrative left as-is); open tails routed to `TODO_LIST.md` (T42, T52, T53, T78–T80, T85, T99, T100) / `ROADMAP.md` questions                                                 |
| [2026-10-27 22:10 — docs-health AUDIT: six reports annotated and archived, backlog rebuilt, BuildFlow config gone](archived/2026-10-27_22-10_docs-health-audit-six-reports-archived-backlog-rebuilt.md) | Six reports annotated and archived; `TODO_LIST.md` rebuilt; the owner removed the repo-level BuildFlow config | Fully annotated 2026-12-12 (`§b`–`§g` verdicts, all 50 `§f` rows); open tails routed to `TODO_LIST.md` (T42, T52, T53, T60, T78–T80, T85–T90) / `ROADMAP.md` questions and raw ideas                                                        |
| [2026-10-27 22:08 — BuildFlow config removed, upstream #77 filed](archived/2026-10-27_22-08_buildflow-config-removed-upstream-77-filed.md)                                                              | The owner's no-`.buildflow.yml` decision executed; BuildFlow#77 filed (closed 2026-11-04)                     | Fully annotated 2026-12-12 (`§b`–`§g` verdicts; `§a`/`§d`/`§e` narrative left as-is); open tails routed to `TODO_LIST.md` (T85) / `ROADMAP.md` questions                                                                                    |
| [2026-10-27 20:43 — issue #3 shipped, go pin rescued twice, daemon deletions fought](archived/2026-10-27_20-43_issue-3-shipped-go-pin-rescued-daemon-fought.md)                                         | Last-attempt code promotion (issue #3); 12-day red master fixed                                               | Fully annotated 2026-10-27 (`§b`–`§g` verdicts; `§a`/`§d`/`§e` narrative left as-is); open tails routed to `TODO_LIST.md` (T77+) / `ROADMAP.md` questions; the `.buildflow.yml` posture was superseded the same evening (owner removal)     |
| [2026-10-09 04:06 — art-dupl clones deduplicated, accept directives wired](archived/2026-10-09_04-06_art-dupl-dedup-and-accept-directives.md)                                                           | Test-helper dedup; `//art-dupl:accept` directives                                                             | Fully annotated 2026-10-27 (`§b`–`§g` verdicts); BuildFlow-side items marked external; open work routed to `TODO_LIST.md` (T60, T92–T94)                                                                                                    |
| [2026-10-09 02:14 — Pareto plan executed, v0.8.0 released](archived/2026-10-09_02-14_pareto-plan-executed-v080-released.md)                                                                             | All 27 plan tasks; v0.8.0 shipped end-to-end                                                                  | Fully annotated 2026-10-27 (`§b`–`§g` verdicts, all 36 `§f` rows); open tails routed to `TODO_LIST.md` / `ROADMAP.md`                                                                                                                       |
| [2026-10-08 21:26 — BuildFlow gate green, go-directive flip-flop root-caused](archived/2026-10-08_21-26_buildflow-gate-green-go-directive-root-caused.md)                                               | The go-pin war: two hidden rewriters dispositioned                                                            | Fully annotated (§b/§c rows 2026-10-09; `§f`/`§g` 2026-10-27 — all 40 `§f` rows dispositioned); the dispositions were superseded by the 2026-10-27 owner removal of repo-level BuildFlow config                                             |
| [2026-09-18 05:41 — T45–T47 executed: docs gates shipped](archived/2026-09-18_05-41_t45-t47-docs-gates-executed.md)                                                                                     | Marker gate, check-docs.sh, tools vetting                                                                     | Fully annotated 2026-10-27 (`§b`–`§g` verdicts); open tails routed to `TODO_LIST.md` (T79–T81) / `ROADMAP.md`                                                                                                                               |
| [2026-09-17 20:32 — v0.7.1 shipped + annotation-rendering catastrophe repaired](archived/2026-09-17_20-32_v071-shipped-and-annotation-rendering-catastrophe-repaired.md)                                | 741 broken strike spans repaired; T45–T54 routed                                                              | Fully annotated 2026-10-27 (`§b`–`§g` verdicts; T45–T50 and the T54 floor half landed, the rest routed to `TODO_LIST.md`/`ROADMAP.md`)                                                                                                      |
| [2026-09-17 13:19 — v0.7.1 release half-cut, interrupted](archived/2026-09-17_13-19_v0.7.1-release-half-cut-interrupted-status.md)                                                                      | Release cut interrupted mid-flight; split brain documented                                                    | Fully annotated 2026-09-17 (`§b`–`§g` verdicts; `§a`/`§d`/`§e` narrative left as-is) — the release finished the same day (`082842a`, tag `v0.7.1`); open tails routed to `TODO_LIST.md`/`ROADMAP.md`                                        |
| [2026-09-17 09:36 — T34–T44 executed: tools pin, CI dprint, input-allowlist guard](archived/2026-09-17_09-36_t34-t44-executed-tools-pin-ci-dprint-and-input-allowlist.md)                               | Harvested backlog executed; nested tools module; CI gates                                                     | Fully annotated 2026-09-17 (`§b`–`§g` verdicts); open tails routed to `TODO_LIST.md` (T42, T45–T54) / `ROADMAP.md`                                                                                                                          |
| [2026-09-17 08:47 — docs-health AUDIT: go-directive fix, full archive, living-doc rebuild](archived/2026-09-17_08-47_docs-health-audit-go-directive-fix-archive-and-living-doc-rebuild.md)              | Full 2026-0* audit; go.mod guard; TODO_LIST reseed                                                            | Fully annotated 2026-09-17 (all ~40 `[NEW]` §f items verified, routed, or closed; `§b.1` rendering gap found real and fixed)                                                                                                                |
| [2026-09-17 05:53 — Pareto plan fully executed: v0.6.1 + v0.7.0 shipped, options migration landed](archived/2026-09-17_05-53_pareto-plan-fully-executed-v061-v070-shipped.md)                           | Options migration, dual release, CI parity + fuzz drill                                                       | Fully annotated 2026-09-17 (`§b`–`§g` verdicts; `§a`/`§d`/`§e` narrative left as-is); open tails routed to `TODO_LIST.md` (T34–T44) / `ROADMAP.md`                                                                                          |
| [2026-09-16 16:55 — docs-health pass 3: annotation, archive & living-doc reseed](archived/2026-09-16_16-55_docs-health-pass3-annotation-archive-and-living-doc-reseed.md)                               | Docs-health audit, TODO_LIST reseed, formatter identified                                                     | Fully annotated 2026-09-17 (`§b`–`§g` verdicts); work traced to the 2026-09-16 Pareto plan                                                                                                                                                  |
| [2026-09-14 03:30 — Pareto plan executed: v0.6.0 released, CI hardened, v1.0 track decided](archived/2026-09-14_03-30_pareto-plan-executed-v060-released-and-v1-track-decided.md)                       | M1–M26 execution: v0.6.0 ship, actionlint gate, v1.0 API audit                                                | Fully annotated (§f.1–50 + §g 2026-09-16; §b/§c backfilled 2026-09-17)                                                                                                                                                                      |
| [2026-09-13 14:48 — docs-health pass 2: annotation, archive & CI hardening](archived/2026-09-13_14-48_docs-health-pass2-annotation-archive-and-ci-hardening.md)                                         | CI incident + PR #1 + pass-2 audit                                                                            | Fully annotated (§f.1–50 from the pass; §b/§c/§f/§g leftovers backfilled 2026-09-17)                                                                                                                                                        |
| [2026-09-13 12:57 — T9–T15 execution & brutal self-review](archived/2026-09-13_12-57_t9-t15-execution-status.md)                                                                                        | Executed TODO T9–T15 end to end                                                                               | Fully annotated; open tails routed to `TODO_LIST.md` (T16–T21) / `ROADMAP.md`                                                                                                                                                               |
| [2026-09-13 12:20 — docs-health audit v0.5: annotation & archive](archived/2026-09-13_12-20_docs-health-audit-v05-annotation-and-archive.md)                                                            | Annotated + archived all nine 2026-0* files; rebuilt living docs                                              | Fully annotated; open tails routed to `TODO_LIST.md` / `ROADMAP.md`                                                                                                                                                                         |
| [2026-08-22 01:20 — v0.4.0 hardening executed](archived/2026-08-22_01-20_go-retry-v0.4.0-hardening-executed.md)                                                                                         | Cap fix, deadline/cancel split, T9–T15 harvest                                                                | Fully annotated (T9–T15 `done at` the 2026-09-13 hashes)                                                                                                                                                                                    |
| [2026-08-08 11:22 — docs-health audit & living-doc rebuild](archived/2026-08-08_11-22_docs-health-audit-and-living-doc-rebuild.md)                                                                      | Jitter decision + full audit                                                                                  | Fully annotated                                                                                                                                                                                                                             |
| [2026-08-08 11:12 — jitter-deferral decision](archived/2026-08-08_11-12_jitter-deferral-decision.md)                                                                                                    | Deferred configurable jitter                                                                                  | Fully annotated                                                                                                                                                                                                                             |
| [2026-08-07 09:18 — comprehensive session status](archived/2026-08-07_09-18_comprehensive-session-status.md)                                                                                            | v0.3.x era work                                                                                               | Fully annotated                                                                                                                                                                                                                             |
| [2026-08-07 08:39 — backoff validation & unfixed panics (HTML)](archived/2026-08-07_08-39_backoff-validation-and-unfixed-panics.html)                                                                   | B1/B2/B3 panic investigation                                                                                  | Fully annotated (Status column); parse-validated 2026-09-13                                                                                                                                                                                 |
| [2026-08-03 22:09 — post-publish cleanup, release & stale docs](archived/2026-08-03_22-09_post-publish-cleanup-release-and-stale-docs.md)                                                               | v0.1.0 aftermath                                                                                              | Fully annotated                                                                                                                                                                                                                             |
| [2026-08-03 21:48 — MIT switch & public GitHub launch](archived/2026-08-03_21-48_mit-switch-and-public-github-launch.md)                                                                                | Public launch                                                                                                 | Fully annotated                                                                                                                                                                                                                             |
| [2026-08-03 21:21 — docs-health audit & self-review](archived/2026-08-03_21-21_docs-health-audit-and-self-review.md)                                                                                    | First docs audit                                                                                              | Fully annotated                                                                                                                                                                                                                             |

Planning snapshots live in [`docs/planning/archived/`](../planning/archived/)
(four files: the 2026-08-21 cap-and-semantics hardening plan, the
2026-09-13 CI-trust/v1-track Pareto plan, the 2026-09-16 doc-currency /
options-migration / dual-release Pareto plan, and the 2026-10-08
post-gate-restoration backlog Pareto plan — all fully annotated; the
2026-10-08 plan was executed same-day on 2026-10-09 and its 27 M-rows
verdict-annotated 2026-10-27).
