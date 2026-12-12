# Status Report — go-retry — v0.7.1 Shipped + Docs-Health AUDIT: Annotation-Rendering Catastrophe Found and Repaired

**Written:** 2026-09-17 20:32 CEST
**Session window:** 2026-09-17 ~17:15 → 20:32 CEST (single agent session)
**Scope:** two mandates in one pass — (1) resolve the v0.7.1 split brain the
owner was asked about at 13:19 (answer: release, with the allowlist SHA-keying
picked up first), and (2) execute the `docs-health` skill over every
`2026-0*` file: VERIFY, HARVEST, ANNOTATE, ARCHIVE.
**Baseline at turn start:** master `46290ca`, tree clean, latest tag `v0.7.0`,
`./scripts/check-compare-links.sh` red ("MISSING tag v0.7.1" ×2) — the
split brain live exactly as the 13:19 report described.
**End state at write time:** tree clean at `23854d1`, all pushed; `v0.7.1`
tagged on `082842a`, live on the module proxy, GitHub Release published and
marked Latest; zero active reports in `docs/status/` (all three archived);
every archived annotation verified to render on GitHub.
**Self-checks run before writing:** `date`; fresh `git log`/`git status`;
`gh release list`; `gh run list`; full-file GFM renders of all three new
archives; dprint check; compare-links; `go test -race -shuffle=on -count=3`.

---

## a) FULLY DONE

| #    | Item                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                               | Evidence                                                                                                                                      |
| ---- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | --------------------------------------------------------------------------------------------------------------------------------------------- |
| a.1  | **Allowlist SHA-keying implemented** — `actionInputAllowlist` re-keyed by `action@SHA` (6 pinned actions), so a re-pin fails `TestRemoteActionInputsAreAllowlisted` until inputs are re-verified from the new action.yml. **Probe-proven failing** on a simulated re-pin (mutated key SHA), then restored green. Closes the rename blind spot (09:36 `§b.2`)                                                                                                                                                                                                                                                       | `workflows_test.go`; probe failure output observed; shipped in `082842a`                                                                      |
| a.2  | **v0.7.1 released end-to-end** — full battery green pre-tag (gofmt, vet, `go test ./... -race -count=10`, golangci-lint 0 issues, coverage **100.0%** via `go test -cover ./...`, actionlint from the tools pin, dprint, fuzz seeds, tidy no-diff both modules, `go mod verify`, local `govulncheck ./...` on root AND `tools/` — no vulnerabilities); CI green on the exact tagged commit (`082842a`, run 35244685306); annotated tag `v0.7.1` pushed; tag-CI green (run 35246693129)                                                                                                                             | `082842a`; tag `v0.7.1`; runs 35244685306 / 35246693129                                                                                       |
| a.3  | **Post-push verification complete** — `go list -m -versions` shows v0.7.1; clean-room `go get github.com/larsartmann/go-retry@v0.7.1` in `/tmp/release-verify` resolves with go-error-family v0.10.1; pkg.go.dev page generated; **T37 CLOSED** — `ExampleBackoff`, `ExampleComputeDelay`, and `ExampleDo_withOptions` all render on the v0.7.1 page                                                                                                                                                                                                                                                               | proxy `go list`; clean-room module; pkg.go.dev `@v0.7.1` page                                                                                 |
| a.4  | **GitHub Release published** — `gh release create v0.7.1 --latest` (FULL release per the standing 0.x decision), notes composed from the `[0.7.1]` CHANGELOG section per the CONTRIBUTING skeleton (classification opener, `go get`, Documentation / Guarantees / CI & tooling sections, full-changelog link)                                                                                                                                                                                                                                                                                                      | https://github.com/LarsArtmann/go-retry/releases/tag/v0.7.1                                                                                   |
| a.5  | **The interrupted ROADMAP cut finished** — current-release line → v0.7.1, compat-matrix `v0.7.1` row, docs-site precondition #3 note; plus the README Development block modernized (tools-pin install command, canonical `go test -cover` coverage line) and the banned `doc.go:1-9` line citation removed — all in the release commit `082842a`                                                                                                                                                                                                                                                                   | `ROADMAP.md`, `README.md`; `082842a`                                                                                                          |
| a.6  | **Annotation-rendering catastrophe discovered, diagnosed, and repaired.** GitHub-side verification (via GitHub's own GFM API renderer — the authoritative check) found **741 strikethrough spans across 11 archived files rendering as literal `~~`**, in 3 bug classes: (1) space-preceded closers (`text. ~~**— done**`), (2) lone `~` inside spans (`~40`, `~1 h`, `~20 lines`), (3) closers never written at all. All repaired (93 closer gluings, 8 tilde→`≈` swaps, 6 missing closers inserted, 1 mid-code-span split merged); full-file renders now 1:1 everywhere except 6 deliberate inline-code literals | paragraph-level render diffs; `docs/status/README.md` rendering rules; repaired files: 14-48, 16-55, 03-30, 21-48, 22-09, 08-22, 12-20, 12-57 |
| a.7  | **HARVEST executed with verify-before-routing** — all ~40 `[NEW]` items of the 08:47 report plus the 09:36/13:19 §f tails verified against code/repo first; routed: TODO_LIST **T45–T54** (10 new rows, each with evidence + source), ROADMAP 3 owner Open questions + 1 raw idea (doc-freshness CI); ~20 items closed as done/NOT-DO with evidence instead of becoming junk backlog (e.g. dependabot config verified, `reports/` refs clean, tidy-no-diff already documented, bump-trace IS the checklist)                                                                                                        | `TODO_LIST.md`, `ROADMAP.md`; per-item verdicts in the three archived reports                                                                 |
| a.8  | **TODO_LIST rebuilt** — the trailing "Executed 2026-09-17" paragraph (structural decay: completed work duplicating CHANGELOG) deleted; T37 row closed (verified done); T42 updated to fold the `/tools` first-PR bump-flow step; "Last harvested" line added; now 100% open work                                                                                                                                                                                                                                                                                                                                   | `TODO_LIST.md`                                                                                                                                |
| a.9  | **All three active reports annotated inline and archived** — 08:47 (`§b`–`§g`, incl. all ~40 `[NEW]` §f items), 09:36 (`§b`–`§g`), 13:19 (`§b`–`§g`; the release questions answered by the owner and executed same-day); `git mv` to `docs/status/archived/`; `docs/status/` holds only `archived/` + `README.md`                                                                                                                                                                                                                                                                                                  | `docs/status/archived/2026-09-17_*` (3 new files); index updated                                                                              |
| a.10 | **Annotation convention hardened** — `docs/status/README.md` gains the three strikethrough rendering rules, a "how to read an archived report" legend, and the verify-before-routing HARVEST note (resolves 08:47 `§f.5`/`§f.24`/`§f.37`/`§f.48` and 13:19 `§f.16` — the latter found FAR more damage than expected)                                                                                                                                                                                                                                                                                               | `docs/status/README.md`                                                                                                                       |
| a.11 | **Living docs synced to the new reality** — CHANGELOG `[0.7.1]` allowlist entry extended for SHA-keying; FEATURES allowlist row + fresh CI runner evidence; AGENTS allowlist gotcha rewritten for the `action@SHA` keying and `govulncheck ./...` added to the Session Ritual; CONTRIBUTING annotate-as-you-land bullet warns about daemon/dprint markdown reformatting                                                                                                                                                                                                                                            | `CHANGELOG.md`, `FEATURES.md`, `AGENTS.md`, `CONTRIBUTING.md`                                                                                 |
| a.12 | **Daemon race handled correctly** — the daemon swept the release train into a heuristic commit mid-edit; its batch was amended to a real message while unpushed (the sanctioned move), pushed as `082842a`. An earlier intermediate daemon commit (`60c9134`) landed half the test change and went **red on CI** (wsl_v5) for ~2 h — diagnosed, confirmed already-fixed by `082842a`, closed                                                                                                                                                                                                                       | `git log`; run 35226779473 (red) vs 35244685306 (green)                                                                                       |
| a.13 | **Final gates green** — dprint check, compare-links ("all tag pairs resolve" — the split brain fully closed), `go test -race -shuffle=on -count=3` green, golangci-lint 0 issues, archive marker-completeness check clean (only the HTML report lacks `~~` markers — its Status-column design is routed into T45)                                                                                                                                                                                                                                                                                                  | CLI output at close                                                                                                                           |

## b) PARTIALLY DONE

1. **T37 closed, but the pkg.go.dev "Latest" banner quirk persists** — the
   v0.7.1 page shows both "Latest" and "not in the latest version" (known
   cosmetic, documented since the 03:30 report). Nothing to do; noted for
   the record. → closed 2026-10-27: no recurrence recorded since v0.7.1;
   pkg.go.dev-side cosmetic that self-resolves as versions advance.
2. **Archived-file verification was render-focused, not claim-focused.** This
   pass verified every archived file's _markup renders_ and spot-checked
   footers/pointers, but did NOT re-verify every factual claim inside all 14
   archived + 3 planning files the way the 08:47 session did. I leaned on
   that session's full audit (same day). A claim-level re-sweep of older
   archives remains undone (low value — they are point-in-time snapshots).
   **Won't implement — archived files are point-in-time snapshots; the
   same-day 08:47 audit plus the standing archive gates (`docs_test.go`,
   shipped v0.8.0) carry the value a re-sweep would add (closed 2026-10-27).**
3. **Drift-rate second point recorded, but informal.** This audit is the
   second docs-health point; the scores live only in the inline health
   report (the skill forbids writing it to a file), so no numeric baseline
   file exists to compute a rate against. The qualitative rate is visible:
   1 Critical split brain + 741 rendering spans + 4 Medium in ~11 h across
   three daemon-dominated sessions.
   → resolved by accumulation: further audit points landed 2026-10-08/09
   and 2026-10-27; the trend lives in those reports' annotations, not a
   numeric file (the skill forbids writing scores to files).
4. **The three owner Open questions sit in ROADMAP awaiting answers** (dprint
   pinning posture, tools-pin topology, daemon commit-message policy) —
   asked, routed, unanswered; they gate T47's design and every future
   report's annotation style.
   → routed to ROADMAP → Open questions — all three still standing there
   (re-verified 2026-10-27), joined by the go-pin-endgame and per-push-flake-net
   questions added since.
5. **T42 watchlist** — still open by design (needs the next Dependabot PR);
   now also carries the `/tools` bump-flow execution step.
   → routed to TODO_LIST.md (T42, still open — no Dependabot PR observed
   through 2026-10-27).
6. **Consumer propagation for v0.7.1 deliberately skipped** — library code is
   byte-identical to v0.7.0, so `go-cqrs-lite/middleware/v4` gains nothing
   from a bump; a cheap consumer-sweep re-run against v0.7.1 was also
   skipped as redundant. Recorded here so the skip is a decision, not an
   oversight. **Won't implement — v0.7.1 was byte-identical to v0.7.0; the
   question closed permanently with the v0.8.0 consumer sweep (2026-10-09,
   go-cqrs-lite bump `065b2e9c5`, all suites `-race` green).**

## c) NOT STARTED

1. ~~**T45** — marker-completeness gate for `docs/status/archived/` (+ index
   State-cell recheck, HTML-report strikethrough design call, annotation-
   convention guard). Highest-value routing this pass: the 741-span
   catastrophe existed precisely because no gate reads the archive.~~ done
   at `519a6b3` (v0.8.0: `TestArchivedReportItemsCarryVerdicts` plus the
   strike/code-span gates in `docs_test.go`; HTML design call closed as
   out-of-scope-by-design).
2. ~~**T46** — `scripts/check-docs.sh` one-command doc gate + Session Ritual
   wiring.~~ done 2026-09-18 (verified live 2026-10-27: `scripts/check-docs.sh`
   runs the guard tests, dprint, and compare-links; recorded in CHANGELOG
   `[0.8.0]` and the AGENTS Session Ritual).
3. ~~**T47** — gate the `tools/` module (vet + lint); design depends on the
   topology answer.~~ done 2026-10-08 — `go -C tools vet ./...` verified live
   in `ci.yml` ("Vet the tools module" step, re-verified 2026-10-27); first
   green tag-CI runs 37836295244/37836297624 (v0.8.0). golangci-lint for
   `tools/` stays deferred on the topology answer (ROADMAP).
4. ~~**T48** — canonical coverage-recipe decision + full CONTRIBUTING drift
   sweep.~~ done 2026-10-09 at `f02e613` — CONTRIBUTING carries the canonical
   coverage-claim format (closing the two-recipes drift) plus the
   config-disposition guard-tests section.
5. ~~**T49** — AGENTS gotcha prune to <20 rows.~~ done 2026-10-09 at
   `d76d439` (22 → 20 by merging duplicate rows); re-verified at 20 rows on
   2026-10-27, with the one-in-one-out rule now written into the AGENTS.md
   header.
6. ~~**T50** — SECURITY.md posture audit.~~ done 2026-10-27 — SECURITY.md
   gained the Security Practices section and a response-time line, every
   claim verified against `ci.yml` and `dependabot.yml`; the SLA numbers
   await owner sign-off (ROADMAP open question, 2026-10-27).
7. **T51** — safe probe fixtures for guard drills.
   → routed to TODO_LIST.md (T51, still open 2026-10-27).
   **done 2026-12-12: retired as satisfied by the drill rule in `CONTRIBUTING.md` (copy the tree, mutate the copy); see §f.7.**
8. **T52** — index/backlog conventions (planning State column, standing
   Verdict/Status format, planning README decision).
   → routed to TODO_LIST.md (T52, still open 2026-10-27).
9. **T53** — annotate dangling pre-amend hashes in archived plans.
   → routed to TODO_LIST.md (T53, still open 2026-10-27).
10. **T54** — living-doc Go-version ↔ `go.mod` consistency guard + dependency-
    contract assertion decision.
    → routed to TODO_LIST.md (T54, narrowed: the dependency-floor half
    landed 2026-10-08 as `TestErrorFamilyFloorStaysWithinGoPin`; the
    docs-match half is still open).
11. **Doc-freshness scheduled CI job** — ROADMAP raw idea, unscoped.
    → routed to ROADMAP.md raw ideas (still standing 2026-10-27, now naming
    the shipped gates it would schedule).
12. ~~**Third docs-health point** — the next AUDIT would make the drift rate
    computable as a trend.~~ done 2026-10-27 — this audit is the third
    point; its scores live in the session's inline health report (the skill
    forbids writing them to a file).

## d) TOTALLY FUCKED UP (honest ledger)

1. **I repaired 741 broken spans and then immediately wrote 4 new broken
   ones myself.** My own annotations struck original item text that
   contained lone tildes (`~40-row`, `~10`, `~30`) — the exact bug class I
   had just spent an hour eradicating. My own render check caught them
   before commit, but the irony is the lesson: **verify your own
   annotations with the same gate you apply to everyone else's.** The
   check-what-you-just-wrote step should have been automatic, not
   discovered by a "final" verification pass.
2. **I nearly trusted a false "0 dels" reading.** My first GitHub render
   call used a wrong endpoint (`POST /markdown/render` — 404) and I read
   its empty output as "zero strikethroughs render". The numbers were
   implausible (a file the earlier count showed as 60/60 suddenly 0/60)
   and the error JSON in the file gave it away. One careless conclusion
   from a mis-invoked tool, one round trip from a wrong rewrite.
3. **Three buggy iterations on bespoke verification scripts.** The
   span-matching checker failed three ways in sequence (code-placeholder
   tokens never matching rendered text, HTML tags polluting the canonical
   form, regex pairing producing phantom spans on odd-shaped files). Each
   bug produced a plausible-looking WRONG damage estimate (741 → 763 →
   305 broken). The paragraph-level render-diff — the method that was
   actually reliable — should have been the first tool I built, not the
   fourth.
4. **A red master for ~2 hours.** The daemon committed and pushed the
   half-finished test file (`60c9134`) before my wsl_v5 fix existed, and
   CI's lint job went red on master (run 35226779473). Root cause is mine:
   I ran golangci-lint only at battery time, not immediately after writing
   the new test code — in a repo where the daemon sweeps and pushes every
   few minutes, every edit window is a potential push. Lint-first on new
   code, not battery-first.
5. **Two wasted question-tool calls** (schema requires an explicit `type`
   field I omitted twice) before the owner could answer the release
   question — pure round-trip waste on a documented API shape.
6. **The agentic_fetch tool failed twice on the pkg.go.dev page** (tool-side
   JSON errors) and I retried it instead of immediately switching to the
   plain fetch tool that worked. Minor, but retrying a broken path is the
   pattern the error-handling rules warn about.
7. **I routed T45–T54 but did not implement the two P1s** (marker gate,
   check-docs.sh) even though the session's central finding — 741
   undetected broken spans — is precisely the hole they close. Defensible
   (harvest routes, it doesn't implement; the session was already huge),
   but the irony of routing a gate for the damage I just spent hours
   repairing, instead of writing it, is worth stating out loud.

## e) WHAT WE SHOULD IMPROVE

1. **Render-verify annotations at write time.** The GFM API render is
   seconds-cheap and authoritative; the annotate flow should end with it
   every time (the /tmp verification logic should graduate into the T45
   marker gate rather than living in throwaway scripts).
2. **Paragraph-level render-diff is the only measurement to trust.** Marker
   counts mislead (backticked literals), span-regex pairing hallucinates
   phantom breaks; per-paragraph del-count vs marker-count found every real
   bug with zero false positives.
3. **Lint new test code immediately, before any daemon window.** The red
   master cost nothing permanent but violated the repo's own
   green-master expectation for two hours.
4. **Check the tool's own error surface before reading its output as
   data.** The 404 JSON sitting in the "rendered HTML" file was the tell;
   one `head` would have saved the false conclusion.
5. **When the owner answers a staged question (release or roll back), fold
   the answer into the same pass** — which this session did right: the
   13:19 questions were answered, executed, and annotated within hours
   instead of rotting as a stale fork in the ROADMAP.
6. **Treat `~` in prose as a rendering hazard in this repo** — approximations
   should default to `≈` in any text that might ever be struck through.

## f) UP TO 50 THINGS WE SHOULD GET DONE NEXT

Ordered by impact; the first block is the open TODO_LIST verbatim.

1. ~~**T45 (P1)** — marker-completeness gate for `docs/status/archived/`;
   fold in the index State-cell recheck, the HTML `<del>`-vs-exemption
   design call, and graduate this session's paragraph render-diff into it.~~
   done at `519a6b3` (v0.8.0: the three gate tests in `docs_test.go`; the
   HTML design call closed as out-of-scope-by-design).
2. **T46 (P1)** — `scripts/check-docs.sh` orchestrating dprint + marker gate
   - compare-links; add to the AGENTS Session Ritual.
     → resolved 2026-09-18: shipped as `scripts/check-docs.sh` and wired into
     the AGENTS Session Ritual (verified live 2026-10-27; CHANGELOG `[0.8.0]`).
3. ~~**T47 (P2)** — gate the `tools/` module (`go -C tools vet ./...` + lint)
   in CI and the ritual; shape depends on the topology answer.~~ done
   2026-10-08: the vet step is live in `ci.yml` (re-verified 2026-10-27;
   first green tag-CI runs 37836295244/37836297624); the lint half stays
   deferred on the tools-pin topology answer (ROADMAP).
4. ~~**T48 (P3)** — one canonical coverage recipe across README/CONTRIBUTING/
   FEATURES + full CONTRIBUTING drift sweep.~~ done 2026-10-09 at `f02e613`
   (CONTRIBUTING carries the canonical coverage-claim format).
5. ~~**T49 (P3)** — AGENTS gotcha prune to <20 rows (the budget is full).~~
   done 2026-10-09 at `d76d439` (22 → 20); re-verified at 20 rows on
   2026-10-27 with the one-in-one-out rule written into the AGENTS.md header.
6. ~~**T50 (P3)** — SECURITY.md posture audit vs the grown supply-chain
   surface (tools module, dprint action, three Dependabot groups).~~ done
   2026-10-27 (Security Practices section; claims verified against `ci.yml`
   and `dependabot.yml`; SLA numbers await owner sign-off — ROADMAP OQ).
7. ~~**T51 (P3)** — safe probe fixtures so guard drills never touch live~~ done — retired 2026-12-12 as satisfied by the drill rule in `CONTRIBUTING.md` (copy the tree, mutate the copy, run the guard there); T51 left the TODO_LIST in the 2026-12-12 harvest
   ~~`.github/workflows/`.~~
   ~~→ routed to TODO_LIST.md (T51, still open 2026-10-27).~~
8. **T52 (P3)** — index/backlog conventions (planning State column, standing
   Verdict/Status format, planning README, keep "Last harvested" current).
   → routed to TODO_LIST.md (T52, still open 2026-10-27).
9. **T53 (P3)** — annotate archived plans' dangling pre-amend hashes.
   → routed to TODO_LIST.md (T53, still open 2026-10-27).
10. **T54 (P3)** — living-doc Go-version ↔ `go.mod` guard extension + the
    dependency-contract assertion decision.
    → routed to TODO_LIST.md (T54, narrowed — the dependency-floor half
    landed 2026-10-08; the docs-match half is still open).
11. **T42** — next Dependabot PR: observe auto-rebase AND execute the
    `/tools` bump flow end-to-end (bump-trace append), then retire.
    → routed to TODO_LIST.md (T42, still open — no Dependabot PR observed
    through 2026-10-27).
12. ~~Add a **flake-watch task**: one observed transient test FAIL during a
    daemon git sweep (non-reproducible ×3 shuffled — suspect a
    workflow/corpus-reading test racing file writes); decide between
    hardening the test and accepting the noise.~~ resolved 2026-10-08:
    root-caused as two real flakes and fixed (`2ca73e9` per-attempt bounds,
    `96f174e` pre-canceled 5-second pattern); the class is now swept
    nightly by `.github/workflows/stress.yml` (`404a79a`).
13. Answer the three ROADMAP Open questions (dprint pinning, tools topology,
    daemon commit policy) — each unblocks routed work.
    → routed to ROADMAP → Open questions — all three still standing there
    (re-verified 2026-10-27); owner decisions, not agent tasks.
14. ~~Wire the **GFM render check into the annotation ritual docs** (the
    index documents the rules; the ritual should name the check).~~
    superseded: the static strike/code-span gates shipped in `docs_test.go`
    (v0.8.0) and run on every CI test job plus `./scripts/check-docs.sh`;
    the GFM API render-diff stays a disposable manual deep-verify
    (deliberate — recorded in the 2026-09-18 report `§b.2`/`§g.2`).
15. ~~Third docs-health point (trend, not snapshot).~~ done 2026-10-27 —
    this audit is the third point; scores live in its inline health report
    (never written to a file).
16. ~~Consider a dprint/lint rule or script that flags lone `~` adjacent to
    `~~` spans in `docs/` (mechanize improvement e.6).~~ done at `519a6b3`
    — covered by `TestMarkdownStrikethroughSpansRender` (the static gate
    detects the lone-tilde class repo-wide; no dprint rule needed).
17. ~~Sweep the plans' micro-tables (Status columns) with the same paragraph
    render-diff — this pass verified status reports and one plan fully;
    the other two plans got full-file counts only.~~ covered by the static
    gates (they scan every repo `.md` including `docs/planning/`, v0.8.0);
    the 2026-10-08 plan was annotated and archived under them 2026-10-27. **resolved — covered by the static gates.**
18. ~~Verify the archived HTML report renders its Status column correctly on
    GitHub (it is HTML — GitHub sanitizes some markup; never actually
    checked).~~ resolved: closed by T45's design call — the HTML report is
    out of scope by design (zero `<del>` spans; parse-validated instead;
    recorded in `docs_test.go` and the status index).
19. ~~Record whether `docs/planning/` gets its own README (folded into T52,
    but needs the actual decision).~~ → routed to TODO_LIST.md (T52, still
    open 2026-10-27 — no planning README exists).
20. ~~After the next daemon-heavy session, sample three `done at` citations
    and confirm they resolve (the heuristic-commit weakness is documented;
    resolution is untested).~~ done 2026-10-27 — sampled three 05:53-report
    citations (`047f075`, `f65ee77`, `a0a3968`); all resolve via
    `git cat-file`.
21. ~~Re-run the go-cqrs-lite consumer sweep once against the v0.7.1 tag for
    the record (skip is defensible — byte-identical — but one green run
    closes the question permanently).~~ superseded: the v0.8.0 sweep
    executed 2026-10-09 (middleware bump `065b2e9c5`, all nine suite lines
    `ok` under `-race`); v0.7.1 was byte-identical to v0.7.0.
22. ~~Confirm `gh release view v0.7.1` notes render the compare link and code
    fences correctly on the Releases page (composed via API, eyeballed
    only as text).~~ verified 2026-10-27 — notes live (1610 chars) with
    both code fences present in the body.
23. ~~Update CONTRIBUTING's release skeleton if the v0.7.1 notes shape
    differed from the recorded one (it did not — verify and close).~~
    verified 2026-10-09 (`f02e613` review): no difference; skeleton stands.
24. ~~Add the pkg.go.dev "Latest banner" quirk to DOMAIN_LANGUAGE or a FAQ
    note if it keeps generating questions (third occurrence on record).~~
    **Won't implement — no recurrence recorded since v0.7.1; a
    pkg.go.dev-side cosmetic that self-resolves as versions advance.**
25. ~~Decide whether `docs/status/README.md`'s new rendering rules section
    should also live in CONTRIBUTING (one more copy = drift risk; current
    single-source is deliberate — confirm and leave).~~ verified
    2026-10-27: single-source stands — the guard tests' comments point at
    this README; CONTRIBUTING links, never copies.
26. ~~When T45 lands, backfill it as the standing gate in the Session Ritual
    and re-run it over the full archive once (should pass — it was
    render-verified this pass, but the gate must prove it mechanically).~~
    done at `519a6b3` — `TestArchivedReportItemsCarryVerdicts` and the
    strike/code-span gates run over the full archive on every CI test job
    and via `./scripts/check-docs.sh`; green through 2026-10-27.

(Items 27–50 intentionally left empty: the remaining 08:47 `[NEW]` backlog is
fully accounted for above; padding the list would duplicate routed work.)

## g) QUESTIONS I CAN **NOT** FIGURE OUT MYSELF

1. **Daemon commit-message policy (third ask — now blocking report quality).**
   Every `done at <hash>` citation from daemon-swept work points at a
   heuristic "chore: auto-commit" batch. Do you want (a) explicit per-task
   commits authorized for agent sessions generally, (b) the daemon
   configured to skip doc/toolchain files, or (c) citations written as
   "(daemon batch)" permanently? I cannot change host/daemon config from
   here; (a) I can do on my own authority only where you grant it.
   → routed to ROADMAP → Open questions (still unanswered 2026-10-27).
2. **Tools-pin topology (unblocks T47's design).** Keep the nested `tools/`
   module (current, CI-proven, but outside every root quality gate until
   T47 adds its own), or fold the pins into the library module and relax
   the guarded `go 1.26` directive to `go 1.26.0`? The supply-chain-vs-
   one-less-module trade-off is yours to re-weigh; T47 is cheap either way
   but its shape differs.
   → routed to ROADMAP → Open questions (still standing 2026-10-27; T47's
   vet half shipped anyway on 2026-10-08, the lint half stays deferred on
   this answer).
3. **Is the observed transient test failure worth hardening?** During the
   daemon's final sweep, `go test -race -count=1` failed once and never
   reproduced (shuffled ×3 + targeted guard-test reruns green; likely a
   file-reading test racing git operations). Options: accept as noise, or
   authorize a small hardening task (retry-once on transient file errors in
   the workflow-reading test). I cannot judge your flakiness tolerance.
   → resolved 2026-10-08: root-caused as two real flakes and fixed
   (`2ca73e9` per-attempt bounds, `96f174e` pre-canceled 5-second pattern);
   the class is swept nightly by `.github/workflows/stress.yml` (`404a79a`).

---

_Point-in-time snapshot written 2026-09-17 20:32 CEST. Section (f) is the
primary HARVEST input for `TODO_LIST.md`/`ROADMAP.md` (T45–T54 already
routed there this session); this file gets inline annotations as work lands —
never rewritten. Baseline `46290ca` → `23854d1` + tag `v0.7.1` on `082842a`._
