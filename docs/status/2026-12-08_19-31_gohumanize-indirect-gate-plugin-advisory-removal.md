# Status Report — gohumanize Phantom Recommendation, Plugin Advisory Removal, Renderer never-enable

**Date:** 2026-12-08 19:31 (Tuesday)
**Session trigger:** BuildFlow finding on `~/projects/testing` —
`gohumanize is recommended for this project but golangci-lint v2.15.0 does not include it; no enable entry was written (warning)`
**Session span:** ~1h50m (17:41 → 19:31)
**Outcome:** 15 files changed (+276 / −223), full suite green, `golangci-lint run ./...` 0 issues, 5 distinct root causes fixed.

---

## 0. Executive Summary

The user asked two things: _"`~/projects/go-humanize-linter/` is my linter and not in the official config, right?"_ and _"Only recommend official config ones."_

**Answer to the question:** correct — verified live. `/nix/store/…-golangci-lint-2.15.0/bin/golangci-lint linters | grep humanize` returns nothing; `gohumanize` ships only as a module plugin via `golangci-lint custom`. So no stock binary can run it, and no config naming it can load.

**What the finding actually was:** five independent defects stacked on top of each other.

| # | Defect                                                                                                                                | Consequence                                                                                                                                                                 |
| - | ------------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| 1 | Tech gates counted **`// indirect`** requirements as "the project uses this library"                                                  | `reports-system` (`~/projects/testing`) has `github.com/dustin/go-humanize v1.1.0 // indirect` and **zero** imports of it — yet qualified for the gohumanize recommendation |
| 2 | A withheld plugin recommendation was emitted as an **`unsupported-recommendation` finding**                                           | Findings carry no repair, so BuildFlow reported it on every scan, forever, burying real drift                                                                               |
| 3 | `capabilityBlocked` **hand-copied** `shouldRender`'s gate list and had drifted (no retirement / interval gates)                       | On `.bf-jscpd-worktree` the "unsupported" list held **22 names, 18 of them dead v1 linters** (`deadcode`, `golint`, `gomnd`, `gas`, `gosimple`, `structcheck`, …)           |
| 4 | `never-enable` was **documented** (AGENTS.md gotcha / detail #2, DOMAIN_LANGUAGE) as a renderer gate but was **never enforced there** | A sidecar `never-enable:` entry blocked nothing on the enable side; the "strongest protection signal" was decorative                                                        |
| 5 | `pkg/errors` code-registry gate was **already red on master** (`scanner.scan` registered, nothing constructs it)                      | Unrelated pre-existing failure surfaced the moment I ran the full suite                                                                                                     |

**Double-layer staleness (important):** my very first local reproduction of the user's exact command (`analyze --format finding`, `configure --check`) produced **0 findings** with the working tree. The finding the user saw came from **BuildFlow's pinned snapshot** of this repo (AGENTS.md gotcha 32), not from the local checkout. Per gotcha 32 the rule is "suspect binary staleness FIRST" — but here two independent problems existed: the phantom gate (real, now fixed) _and_ the stale pin (needs a BuildFlow flake bump). Fixing only one would have left the report firing.

---

## a) FULLY DONE

### a.1 Detection — direct vs indirect dependencies

`pkg/detection/detector_gomod.go`

- `goModInfo` gained `directImports []string`; `processGoModLine` splits on `isIndirectRequirement(line)` (matches go.mod's `// indirect` marker).
- New `hasAnyDirectImport(goModInfo, targets)` — the only matcher tech gates may use.
- `analyzeGoModWithError` now returns `(goModInfo, error)` instead of `(string, []string, error)` (8 call sites updated).

`pkg/detection/detector.go:160-200`

- `HasGoHumanize`, `HasClickHouse`, `HasArangoDB` → `hasAnyDirectImport`.
- `hasSwaggoInGoMod` → `hasAnyDirectImport` (a swaggo indirect means this module never writes annotations).
- `detect()` keeps the **full** import set for project-type classification (deliberate scope cut, see §b.1).

**Proof:** `~/projects/testing` `configure --check --priority optional` now prints **nothing** about gohumanize (before: phantom finding). A fixture whose `go.mod` has the direct require still yields exactly one correct advisory.

### a.2 The repair-less finding is gone

`pkg/finding/evaluation.go` (−63 lines)

- Deleted `RuleIDUnsupportedRecommendation`, `unsupportedRecommendationFindings`, `unsupportedRecommendationFinding`.
- `EvaluationToFindings` now emits only deviation findings + `suppressed-re-enable`.
- Deleted `pkg/finding/evaluation_unsupported_test.go` (90 lines of specs for the removed rule).
- Rationale recorded in code: a withheld plugin recommendation has no repair, so as a finding it repeats on every scan forever.

### a.3 Renderer — never-enable actually gates, and the capability report can never drift again

`pkg/linter/desired.go`

- `desiredRequest.neverEnable` + `WithNeverEnable(...)` + `neverEnabled(request, name)`.
- `shouldRender` split into `intentAdmits` (tier, **retirement**, user disable, never-enable, priority) and `environmentAdmits` (already-enabled, capability probe, tool interval, language interval) — `funlen` was 37 > 30 after the additions, so the split is also the lint fix.
- `capabilityBlocked` is now **defined** as `shouldRender` with `binaryKnown` lifted (plus the "manual enable ⇒ heal normalizer's job" guard) instead of a hand-maintained copy. This is the anti-drift fix for defect 3.
- Retirement gate: `record.Retired()` — superseded OR removed-without-replacement. This also closes a **latent landmine**: on a fail-open probe (empty binary vocabulary) the capability gate is lifted, and the 18 dead v1 records would have been written into `linters.enable`, making the config unloadable ("unknown linters").

`pkg/types/policy.go:201` — new `LinterPolicy.Retired()`.

`pkg/linter/converge.go` — `ConvergeOptions.NeverEnable`; `renderDesired` passes `WithNeverEnable`.
`pkg/linter/fixer_converge.go:315` — `NeverEnable: f.pol.IsNeverEnable` in `convergeOptions` (nil-safe, the policy method guards a nil receiver).
`pkg/linter/evaluation.go`, `pkg/linter/converge.go`, `pkg/finding/detector.go` — comments corrected to the new contract (no finding; one configure-time warning; retirement gate).

### a.4 Dead error-code registry entries

`pkg/errors/codes.go` — removed `evaluation.unsupported_finding` (unused after a.2) and `scanner.scan` (dead at HEAD, see §d.4). `TestRegisteredCodesAreUsedAndShaped` green.

### a.5 Specs

- **New** `pkg/detection/detector_indirect_test.go` (85 lines): `require` block fixture helper + table proving direct opens / indirect shuts the gate for go-humanize, ClickHouse, ArangoDB.
- **Extended** `pkg/linter/desired_capability_test.go` (+29 lines, 3 specs):
  1. never-enable silences the unsupported report;
  2. never-enable blocks the recommendation itself (previously it did **not** — this spec would have failed at `1ccf05d`);
  3. removed v1 linters (`deadcode`, `golint`, `gomnd`, `structcheck`) are never reported as unsupported plugin recommendations.

### a.6 Living docs

- `AGENTS.md` gotcha 8(b): "single configure-run warning, never a finding" + `intentAdmits`/`Retired()` note; gotcha-8 spec list still accurate.
- `AGENTS.md` detail #1 (gohumanize): direct dependency required (with the `reports-system` evidence), the new advisory contract, no `unsupported-recommendation` finding.
- `AGENTS.md` detail #2 (never-enable): renderer enforcement via `ConvergeOptions.NeverEnable` → `WithNeverEnable` → `intentAdmits`, with the honest note that the renderer never consulted it before 2026-12-08.
- `FEATURES.md` gohumanize row: DIRECT requirement + one configure-run warning instead of a recurring finding.

### a.7 Verification performed

| Check                           | Command                                                             | Result                                                            |
| ------------------------------- | ------------------------------------------------------------------- | ----------------------------------------------------------------- |
| Build                           | `go build ./...`                                                    | OK                                                                |
| Full suite                      | `CGO_ENABLED=1 go test ./pkg/... ./internal/... ./cmd/... -count=1` | all `ok` (`pkg/linter` 96.9 s, `internal/cli` 55.1 s)             |
| Lint                            | `golangci-lint run --config=.golangci.yml --timeout=10m ./...`      | **0 issues**                                                      |
| Format                          | `gofmt -l pkg/ internal/ cmd/`                                      | empty                                                             |
| e2e: indirect dep               | `~/projects/testing configure --check --priority optional`          | no gohumanize mention                                             |
| e2e: direct dep, stock binary   | `/dev/shm` fixture with direct require                              | exactly **1** advisory (gohumanize); the 4 dead-v1 names are gone |
| e2e: written config still loads | `golangci-lint config verify` on the converged fixture              | clean (gohumanize never written)                                  |

---

## b) PARTIALLY DONE

1. **Project-type classification still uses indirect deps.** `hasHTTPFramework`/`hasCLIFramework` consume the full import set, so a library whose cobra/lipgloss arrives transitively is classified CLI/Web. Same defect class as #1 above, deliberately **not** changed: fixing it reclassifies an unknown number of fleet repos and changes which presets/recommendations apply. Needs a decision (see §g.2).
2. **The fail-open landmine is fixed but only reasoned about.** Weakest link: I never simulated an empty `BinaryKnown` end-to-end (only unit-level). The retirement gate provably excludes the 18 dead records in the renderer, but no e2e spec drives "probe fails → config still loadable".
3. **No spec pins the _absence_ of the removed finding.** I deleted its specs and added none asserting "`EvaluationToFindings` emits nothing for a non-empty `Unsupported`". The behavior is correct today and nothing will catch a regression that re-adds it.
4. **`Unsupported` still exists in three structs** (`DesiredConfig`, `ConvergeResult`, `linter.Evaluation`) purely to feed one configure-time warning. If §g.3 says "drop the advisory", all three plus `warnUnsupportedRecommendations` should go.
5. **Docs:** AGENTS/FEATURES updated; `docs/DOMAIN_LANGUAGE.md` was checked and is already accurate (Never-Enable row), but the **Next-Enable architecture claim** in it now has real enforcement for the first time — worth a sentence.
6. **No ADR.** The "withheld plugin recommendations are advisory, never findings" ruling lives only in code comments + AGENTS.md; there is no ADR recording it beside ADR-017.
7. **`hasSwaggoInGoMod` change is untested** (direct-vs-indirect for swaggo); detection specs cover the three driver libraries only.
8. **`--pragmatic`, `--preset`, `--force-settings` paths** were exercised only by the full suite, not by a deliberate e2e run with a sidecar present.

---

## c) NOT STARTED

1. **BuildFlow pin refresh** (AGENTS.md gotcha 32 loop) — the only way the user's original finding stops: push master → `nix flake update golangci-lint-auto-configure && nix build && nix run .#reinstall` in `~/projects/BuildFlow` → `BUILDFLOW_NO_RESULT_CACHE=1 buildflow -s golangci-lint-auto-configure`. Blocked on the user's push decision.
2. **Fleet regeneration.** No repo beyond `reports-system` / `.bf-jscpd-worktree` was re-run, so configs that previously got a dead-v1 advisory (or — worse — a fail-open probe wrote a dead linter) were not healed. `RemoveUnknownLinters` heals on the next configure pass, but that pass has not happened.
3. **`nix build` / `nix flake check` / `nix fmt`** — the repo's canonical build is Nix; I only ran `go build` + gofmt. treefmt (gofumpt/golines via Nix) was not run.
4. **`-race` run** (AGENTS.md prefers `ginkgo -r -p -race`).
5. **CHANGELOG entry** — not written (this repo does keep one; `/home/lars/.config/crush/AGENTS.md`'s no-CHANGELOG rule applies to _crush-config_, not here).
6. **Commit hygiene** — see §d.1: 12 daemon commits with meaningless messages exist; no squashed semantic commit.
7. **Release consideration** — this is a behavior change (finding removed) that consumers (BuildFlow!) notice; no version bump decision made.
8. **Report/HTML/SARIF inspection** — golden test passes, but I never eyeballed whether any report renders a rule catalogue that referenced `unsupported-recommendation`.
9. **`docs/status` index row** — added at the end of this session (this report).

---

## d) TOTALLY FUCKED UP / MESSY

1. **Commit history is garbage.** The auto-commit daemon (expected behavior per house rules) landed my work as **12 commits** with the message `chore: auto-commit N changed file(s) (heuristic)` — `e3b3e1f` → `e78c191`. One file per commit, including a commit titled _"0 changed file(s)"_ that deletes `pkg/finding/evaluation_unsupported_test.go`. I never authored a semantic commit because the user never asked for one, but the result is history nobody can bisect or read. Needs `git reset --soft` + one commit (requires permission — §g.1).
2. **Python `str.replace` as an edit tool.** I patched `pkg/linter/desired.go` and `pkg/linter/fixer_converge.go` via throwaway `python3` heredocs for speed. One regex removal ate the first `println` argument line and left `warnUnsupportedRecommendations` syntactically broken (`unexpected ), expected :=`). Caught by `go build`, fixed in one edit — but the `edit` tool would have made the mistake impossible.
3. **Four debug rebuild cycles (~15 min) chasing a non-bug.** I concluded the advisory "never fires" and instrumented the renderer three times before finding the real reason: the CLI's effective `--priority` was **High (1)**, so a Medium-priority linter (gohumanize = 2) is filtered before the capability gate is ever consulted. My in-package `Evaluate` probe used `LinterPriorityOptional`, which is why the two disagreed. Lesson: print the _effective_ flag value first, not the code under suspicion.
4. **I removed an unrelated dead registry entry.** `scanner.scan` was already unused at `HEAD` (`git grep` proves it) — the errors convention gate was red on master before this session. Removing it was the smallest way to unblock my verification, but it is scope creep buried in the same change as a behavior fix.
5. **`/dev/shm` litter.** `glac`, `glac2`…`glac5`, `glacdbg1-4`, `dep-probe.CubE`, `out.txt` left behind (tmpfs, so they evaporate on reboot, but sloppy).
6. **I initially mis-scoped the user's report.** I assumed the finding reproduced locally; it did not (pinned snapshot). I only stated the BuildFlow-pin half of the explanation at the very end. The local phantom _did_ exist — but behind a different code path (`NewDeviationDetector`, which no CLI subcommand uses), so "I reproduced it" was never true and I should have said so immediately.
7. **A spec I wrote would have been misleading if shallow:** my first `detector_indirect_test.go` derived its `want` from the length of a `require` string (`want := len(require) < …`). It passed, but it asserted nothing readable. Rewritten with an explicit `want bool` column before I let it stand.

---

## e) WHAT WE SHOULD IMPROVE

1. **Never hand-copy a gate list.** Defect 3 existed because `capabilityBlocked` duplicated `shouldRender`. The derivation is now structural (lift one field, delegate), and that shape should be the house rule: _a predicate that must agree with another predicate must be derived from it, never restated._
2. **Provenance for every recommendation.** "Recommended", "withheld (binary cannot run it)", "suppressed (never-enable)", "suppressed (cycle)" and "retired" are five different states that all look like `not in enable`. One type with an explicit outcome would make `Unsupported`/`Suppressed`/`CycleSuppressed` (three parallel slices) unnecessary.
3. **`Retired()` belongs in the data layer, not the renderer.** It is a property of curated policy (the record is dead), yet it is enforced in one consumer. The categorizer, migration and preset code all read the same table and each re-derives "is this linter alive?" by hand.
4. **Findings must be actionable by construction.** A finding nobody can repair is a scanner defect. Codify it: _every rule ID must have either an autofix path or a documented manual action_ — `unsupported-recommendation` had neither.
5. **Pin absence, not just presence.** Deleting a feature means writing the spec that says it stays deleted (I skipped that, §b.3).
6. **Snapshot the desired enable set.** One golden file of `Desired(stockEnv()).EnableLinters` would have caught the 18-retired-records rendering immediately, instead of me finding it by instrumenting.
7. **The `--priority` default is a silent filter.** The advisory is invisible at the default `high` while visible at `optional`; nothing in the output says "3 recommendations were filtered by priority". Reports should state the threshold in effect.
8. **Effective-flag introspection.** The CLI's `--priority` is parsed → mapped → clamped in at least three places (`prepareFixerRun`, `computeDryRunState`, `convergeOptions`). One `fmt`-printed effective-flags line in `--verbose` would have saved this session 15 minutes.
9. **Direct/indirect is a project fact, not a per-linter detail.** `HasGoHumanize`/`HasClickHouse`/`HasArangoDB`/swaggo all reinvent "does this module depend on X (directly)". One `Dependency(module) DependencyKind` API would centralize it — and would make §b.1 a one-line change.
10. **Guard the fail-open path with a test**, because "empty probe = gates lifted" is the single most dangerous branch in the renderer.

---

## f) NEXT STEPS (50)

**Correctness / tests**

1. Add a `pkg/finding` spec asserting `EvaluationToFindings` returns **only** deviation + suppressed findings when `Unsupported` is non-empty.
2. Add an e2e spec that a fail-open probe (`BinaryKnown == nil`) never renders a retired record (`deadcode`, `golint`). **→ routed to TODO_LIST Low Priority row: Spec fail-open probe never renders a retired record <!-- fresh:skip: routed -->**
3. Add a swaggo direct-vs-indirect spec to `pkg/detection/detector_indirect_test.go`.
4. Add a golden snapshot of `Desired(stockEnv()).EnableLinters` (and one for `--pragmatic`).
5. Spec the single-line `require foo v1 // indirect` form (my fixture only writes require blocks).
6. Spec `never-enable` + `--force-settings` interaction (does the settings strategy still emit settings for a never-enabled linter?).
7. Spec `never-enable` + preset (`--preset house`) — presets bypass the priority filter but must not bypass never-enable.
8. Run `ginkgo -r -p -race --skip-package=cmd/` and confirm green.
~~9. Run `nix build` and `nix flake check`.~~ done — nix build and nix flake check green on e602079 in a clean clone (2026-12-09; 8 checks pass, x86_64-linux)
~~10. Run `nix fmt` and commit any treefmt delta.~~ done — the treefmt check inside nix flake check is green on e602079 (2026-12-09); no treefmt delta to commit

**Behavioral decisions**
11. Decide §g.2 (project-type detection on direct deps only).
12. Decide §g.3 (keep / gate / drop the withheld-plugin advisory).
13. If dropped: delete `Unsupported` from `DesiredConfig`, `ConvergeResult`, `linter.Evaluation` and `warnUnsupportedRecommendations` (one coherent removal). **→ routed to ROADMAP Open questions row: Withheld-plugin advisory posture <!-- fresh:skip: routed -->**
14. Make the advisory mention `--priority` when the threshold filtered other candidates.
15. Consider surfacing "N recommendations withheld (plugin-only)" as a one-line summary instead of per-linter warnings.

**Data layer**
16. Move `Retired()` consumption into the categorizer's linter classification so all consumers agree. **→ routed to TODO_LIST Low Priority row: Move Retired() into the categorizer classification <!-- fresh:skip: routed -->**
17. Audit the policy table for other records with `SupersessionReason` but no `SupersededBy` (removed) and confirm each is intentional.
18. Add a data-integrity spec: every record with `SupersededBy == ""` and `SupersessionReason != ""` must not be renderable.
19. Consider a `Removed` explicit field instead of inferring retirement from `SupersessionReason`.
20. Re-check `MinGolangCILintVersion` derivation now that retired records are excluded (unchanged today at v2.12.0, but the derivation must stay honest).

**Fleet / consumers**
21. Push master (user decision) and bump BuildFlow's flake input; verify the original finding disappears.
22. Run a fleet sweep (`golangci-lint-auto-configure configure --check`) over the ~150 sibling repos to see which ones previously received a dead-v1 or phantom-gohumanize advisory.
23. Heal any config where a fail-open probe wrote a dead linter (search for v1 names in `linters.enable`).
24. Re-run `~/projects/testing` after the push to confirm the BuildFlow step is clean.

**Docs**
25. Add the `docs/status` index row for this report.
26. Write `CHANGELOG.md` entry (behavior change: finding removed; direct-dep gate; never-enable enforced).
27. Write ADR: "withheld plugin recommendations are advisory, never findings".
28. Write ADR (or amend ADR-017): "never-enable is enforced by the renderer, not only the disable overlay". **→ routed to TODO_LIST Low Priority row: Amend ADR-017 renderer never-enable <!-- fresh:skip: routed -->**
29. Add a sentence to `docs/DOMAIN_LANGUAGE.md` Never-Enable row about the renderer enforcement date.
30. Update `README.md` if it documents the finding rule/output formats.
31. Add the "a finding without a repair is a defect" rule to AGENTS.md (a generalizing gotcha, not a one-off).

**Code hygiene**
32. Squash the 12 daemon commits into one semantic commit (permission needed).
~~33. Remove `/dev/shm` scratch binaries and the `dep-probe` fixture dir.~~ done — the scratch binaries (glac, glac2–glac5, glacdbg1–4) and the dep-probe.CubE fixture dir were trashed on 2026-12-09
34. Consider `.gitignore`/house rule for debug binaries (build to `./bin/` instead of `/dev/shm`).
35. Replace the remaining `//nolint` free-for-alls in scripts with the documented validator directive only (unchanged, verify).
36. Split `intentAdmits` further if it grows past the funlen budget again (it is at ~35 lines).

**Verification infrastructure**
37. Add a `--verbose` "effective flags" line (`priority`, `pragmatic`, `force-settings`, `check/dry-run`, config path).
38. Add a CI job that runs the capability gate with a **custom** binary carrying gohumanize (the e2e spec currently auto-skips).
39. Add a fail-open regression job that stubs an empty probe and runs `config verify` on the output.
40. Assert in CI that no rule ID is referenced outside `pkg/finding` (dead-rule detection).
41. Add a spec that every `RuleID*` constant has a documented repair or is explicitly advisory. **→ routed to TODO_LIST Low Priority row: RuleID* documented-repair spec <!-- fresh:skip: routed -->**

**Longer-horizon**
42. Unify `Enabled/Disabled/Unsupported/Suppressed/CycleSuppressed` into one `Recommendation{Name, Outcome, Reason}` slice.
43. Introduce a `Dependency(module) Kind{Direct, Indirect, Absent}` detection API used by every gate (kills §b.1 and §e.9).
44. Make the policy table's validity windows verifiable against a pinned upstream schema (extend `cmd/generate-schema-fixture`).
45. Evaluate whether `gohumanize` should be recommended at all when no `.custom-gcl.yml` exists (it cannot be adopted otherwise). **→ routed to ROADMAP Open questions row: gohumanize strategy sub-question (custom-gcl) <!-- fresh:skip: routed -->**
46. Document in `docs/references/` how a user adopts a plugin linter (custom binary recipe), since we no longer emit a finding pointing at it.
47. Consider emitting the advisory into the HTML report (not as a finding) so `report` users still see it.
48. Re-audit `erraudit --type-aware` (quarterly due ~2027-01; check for `context_loss` noise in the new code).
49. Re-check coverage (CI gate ≥ 65%) after −63 lines of tested code removal.
50. Decide whether this warrants a patch release (v0.12.x) so BuildFlow can pin a tag instead of a master rev.

---

## g) QUESTIONS I CANNOT ANSWER MYSELF

1. **Commit history:** the daemon landed this work as 12 `chore: auto-commit …` commits. Squash them into one semantic commit (`git reset --soft 1ccf05d` + one message) — or leave master's history as the daemon wrote it?
2. **Project-type detection** still counts `// indirect` deps, so a library with a transitively-arrived cobra/lipgloss can be classified CLI/Web (same defect class as the one I just fixed, but fleet-wide blast radius: it changes which presets/recommendations apply). Fix it now, or file it?
3. **The withheld-plugin advisory:** keep the one configure-run warning, make it conditional on a `.custom-gcl.yml` existing (i.e. only nag when adoption is actually possible), or remove it entirely so plugin linters are silently never mentioned?

---

## Appendix — Session diff (committed by the auto-commit daemon, `1ccf05d..e78c191`)

```
AGENTS.md                                  |  6 +-
FEATURES.md                                |  2 +-
pkg/detection/detector.go                  | 25 ++++----
pkg/detection/detector_gomod.go            | 45 ++++++++++-----
pkg/detection/detector_indirect_test.go    | 85 ++++++++++++++++++++++++++++
pkg/errors/codes.go                        | 27 ++++----
pkg/finding/detector.go                    |  7 ++-
pkg/finding/evaluation.go                  | 69 ++--------------------
pkg/finding/evaluation_unsupported_test.go | 90 -----------------------------
pkg/linter/converge.go                     |  7 ++-
pkg/linter/desired.go                      | 91 +++++++++++++++++++++++-------
pkg/linter/desired_capability_test.go      | 29 ++++++++++
pkg/linter/evaluation.go                   |  5 +-
pkg/linter/fixer_converge.go               |  1 +
pkg/types/policy.go                        | 10 ++++
15 files changed, 276 insertions(+), 223 deletions(-)
```
