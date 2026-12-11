> **Live remainder:** archived 2026-12-11 by the cadence ritual. All open rows were verified
> harvested/routed at archive time (freshness --audit-all + routing +
> annotate green over the corpus); owning sections live in the living
> docs (TODO_LIST.md, ROADMAP.md).

# Status Report: noinlineerr force-disabled across go-appkit

<!-- check-rows:ledger -->
| Field            | Value                                                                                    |
| ---------------- | ---------------------------------------------------------------------------------------- |
| Date             | 2026-10-13 16:02 CEST                                                                    |
| Session CWD      | `/home/lars/projects/golangci-lint-auto-configure`                                       |
| Repos touched    | `go-appkit` (11 files edited), `golangci-lint-auto-configure` (analysis only)            |
| Trigger          | User pasted a `noinlineerr` finding, then demanded: "I want noinlineerr FORCE disabled!" |
| Commit state     | go-appkit changes **uncommitted** at report time (auto-commit daemon may pick them up)   |
| Companion review | Brutal self-review answers folded into section (e) — single report per user instruction  |

## Session Summary

1. User pasted `noinlineerr` finding at `example/main.go:116` and asked why the linter exists.
2. I explained the rationale (ldez's style opinion vs. Effective Go's inline form) and noted the tool already lists `noinlineerr` in `constants.DisabledLinters`.
3. User demanded force-disable. I traced the finding to its real source project, then edited every affected config.

**Key discovery chain:**

- `noinlineerr` is tool-level force-disabled since commit `0c6c4c7` (`pkg/constants/rules.go:138-141`): moved to `linters.disable` on every configure run (`pkg/linter/fixer_config.go:430-439`), exempt from anti-gaming re-enable enforcement (`pkg/linter/fixer_enforce.go:108`), and stripped even from manually enabled configs since `linterSet` is seeded from the user's enable list (`pkg/linter/fixer.go:263`).
- The pasted finding came from `/home/lars/projects/go-appkit/flightrecorder/example/main.go:116`. **The code was already fixed** (plain `err := rec.Start()` assignment) — the pasted lint output was stale; only the linter remained enabled in config.
- go-appkit survey: root `.golangci.yml` already had `noinlineerr` in `disable:`; **11 module configs** still had it in `linters.enable`; `flightrecorderhealth/.golangci.yml` documented it as a deliberate divergence in its header comment.
- **Split brain found in this tool (not fixed, reported only):** the config-merger path (`pkg/config/merger_linters.go`, `mergeEnableDisable`) has zero knowledge of `DisabledLinters` — zero grep matches in `pkg/config`. The `merge` subcommand (`internal/cli/commands.go:98`) can union a tool-disabled linter back into an enable list.

## Changes Made (go-appkit)

- 11 module configs (`flightrecorder`, `otel`, `cqrs`, `realtime`, `errorpages`, `flightrecorderhealth`, `integration`, `health`, `docs`, `security`, `systemd`): removed `noinlineerr` from `linters.enable`, added `disable: [noinlineerr]` before the first `settings:` key — mirroring the root config's layout and exactly what the fixer's DisabledLinters pass would produce.
- `flightrecorderhealth/.golangci.yml`: dropped the now-false "noinlineerr additionally enabled" divergence bullet from the header comment.
- Root `.golangci.yml`: untouched (already correct).
- Verification: `golangci-lint config verify` passes on all 12 configs. Final diff: 11 files changed, +22/−12.

---

## a) FULLY DONE

| Item                                                                     | Evidence                                                                                                                               |
| ------------------------------------------------------------------------ | -------------------------------------------------------------------------------------------------------------------------------------- |
| ~~Located the true source of the pasted finding~~ done (docs-health pass 2026-12-11) | ~~`grep` for `rec.Start()` → `go-appkit/flightrecorder/example/main.go:116`, `go-appkit/otel/example/main.go:119`~~ |
| ~~Confirmed the code itself needs no change~~ done (docs-health pass 2026-12-11) | ~~`flightrecorder/example/main.go:116` already uses plain assignment; the finding was stale lint output~~ |
| ~~Confirmed the tool's force-disable mechanism exists and is correct~~ done (docs-health pass 2026-12-11) | ~~`pkg/constants/rules.go:138-141`, `pkg/linter/fixer_config.go:430-439`, `fixer_enforce.go:108`, `fixer.go:263` (all read this session)~~ |
| ~~Force-disabled `noinlineerr` in all 11 go-appkit module configs~~ done (docs-health pass 2026-12-11) | ~~`git diff --stat`: 11 files, +22/−12; every config now has exactly one `noinlineerr` mention, under `disable:`~~ |
| ~~Updated stale divergence comment in `flightrecorderhealth/.golangci.yml`~~ done (docs-health pass 2026-12-11) | ~~Header bullet removed; remaining "no gci formatter" divergence left intact~~ |
| ~~Validated all 12 go-appkit configs still parse and verify~~ done (docs-health pass 2026-12-11) | ~~`golangci-lint config verify`: OK for root + 11 modules~~ |
| ~~Explained the linter's rationale honestly (turn 1)~~ done (docs-health pass 2026-12-11) | ~~Style opinion by ldez; Effective Go itself uses the inline form; tool treats it as noise~~ |

## b) PARTIALLY DONE

| Item                                              | What works                                                               | What remains                                                                                                                                               | Effort |
| ------------------------------------------------- | ------------------------------------------------------------------------ | ---------------------------------------------------------------------------------------------------------------------------------------------------------- | ------ |
| ~~"noinlineerr FORCE disabled" (the user's demand)~~ done — siblings swept 2026-11-02, own config converged, merger normalizes (moveToolDisabledLinters) | ~~Done for go-appkit: 11 configs moved to `disable:`, root already correct~~ | ~~Not done for the other ~160 sibling projects; not done for this tool's own repo (see c); the `merge` command can still resurrect it (split brain, unfixed)~~ | ~~M~~ |
| ~~Verification that the finding is gone~~ done — re-run 2026-12-09: golangci-lint run ./... gives 0 issues in flightrecorder and otel | ~~`config verify` green on all 12 configs~~ | ~~Never re-ran `golangci-lint run` on `flightrecorder`/`otel` to empirically prove zero findings post-change~~ | ~~S~~ |
| ~~Understanding why the user saw the finding at all~~ **NOT-DO — NOT-DO — superseded by go-appkit's documented caveat that LSP lint output is not ground truth.** | ~~Root cause half-answered: code was already fixed, so output was stale~~ | ~~Did not identify WHICH lint loop/cache served the stale result to the user~~ | ~~S~~ |
| ~~Session memory capture~~ done — go-appkit AGENTS.md:57 records the invariant; this repo's rows were harvested | ~~This report~~ | ~~go-appkit's `AGENTS.md`/`TODO_LIST.md` not updated with the new repo-wide invariant; `TODO_LIST.md` of this repo not updated with the merger split brain~~ | ~~S~~ |

## c) NOT STARTED

| Item                                                                                     | Why not started                                                                                                            | Still wanted?                |
| ---------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------- | ---------------------------- |
| ~~Ecosystem sweep: find `noinlineerr` in `linters.enable` across all ~160 sibling projects~~ done — swept by the 2026-11-02 fleet sweep (143 siblings) | ~~Out of scope per user instruction ("do not research other stuff"); scope of the "FORCE" mandate is unknown → question (g)1~~ | ~~Yes — likely the real intent~~ |
| ~~Check WHEN commit `0c6c4c7` landed~~ done — 0c6c4c7 dated in go-appkit history (checked 2026-12-09) | ~~Not needed for the immediate edit; dates the exposure window (configs created before it may still enable the linter)~~ | ~~Yes, cheap~~ |
| ~~Fix the merger split brain (`mergeEnableDisable` ignores `DisabledLinters`)~~ done — the merger path normalizes via moveToolDisabledLinters (pkg/linter/normalize_config_shape.go:22) | ~~Code change to this tool needs a scope decision → question (g)2~~ | ~~Yes~~ |
| ~~Check this tool's own `.golangci.yml` hygiene for noinlineerr~~ done — this repo's config carries noinlineerr only under disable/exclusion paths; schema-verify is green in CI | ~~Discovered DURING report writing (see d); cleanup not started~~ | ~~Yes~~ |
| ~~Update go-appkit docs (`AGENTS.md`, `TODO_LIST.md`, `FEATURES.md`) for the new invariant~~ done — go-appkit AGENTS.md:57 records the force-disable decision | ~~Report-first session; doc updates not yet sanctioned~~ | ~~Yes~~ |
| ~~Commit the go-appkit changes~~ done — committed by the go-appkit auto-commit daemon (b4acc1aa0, a87ce4a7b) | ~~Harness rule: never commit without explicit user request; auto-commit daemon handles it~~ | ~~Daemon-dependent~~ |
| ~~HARVEST section (f) into `TODO_LIST.md`/`ROADMAP.md`~~ done — harvested by the 2026-11-02 and 2026-12-09 sweeps | ~~User said report then wait~~ | ~~Yes, next session~~ |

## d) TOTALLY FUCKED UP

**Nothing destroyed, nothing broken.** All 12 configs verify; the diff is minimal and reversible. Radical honesty about the near-misses and wrong calls:

1. **I overrode a documented, deliberate decision without asking.** `flightrecorderhealth/.golangci.yml` explicitly said "noinlineerr additionally enabled (newer linter, catches inline err decls)" — someone chose that on purpose. I removed it because your blanket demand postdates that choice, but I never confirmed the supersession. Severity: low (trivially revertible), but it is the one place I acted against a written intent. → question (g)3.
2. **Removing the linter removes real future value.** `noinlineerr` was catching something in go-appkit (at least historically). Force-disabling it means future inline-err regressions in those 11 modules go unflagged, with no compensating control. That is the correct execution of your instruction, but it should be said plainly: you traded coverage for consistency.
3. **Stale lint output reached you as if current.** The finding you pasted no longer exists in the code — some lint loop, cache, or CI artifact served an old result. Untreated; root cause unknown (which loop? which runner?).
4. **One wasted round trip.** I fired a batched edit+bash call without viewing `flightrecorderhealth/.golangci.yml` first; the edit tool correctly refused ("you must read the file before editing"). Trivial, but it violates my own read-before-edit rule.
5. **Turn-1 imprecision (not a lie, unverified claim).** I said the finding "most likely came from a manually-configured `linters.enable`". Turn 2 proved the enable part right but the _manual_ part is unproven — the config may have been written by an older tool version before `0c6c4c7` added the force-disable. Corrected here.

## e) WHAT WE SHOULD IMPROVE

1. **Split brain in this tool: fixer path vs merger path.** `updateConfigFromSets` enforces `DisabledLinters`; `mergeEnableDisable` (`pkg/config/merger_linters.go`) does not. Same invariant, two code paths, one drifted. This session's demand ("FORCE disabled") is only as strong as the weakest path. Fix: apply the DisabledLinters filter in `mergeLintersConfig` + BDD spec.
2. **No detection surface for stale configs.** If a config still enables a tool-disabled linter, nothing tells the user until they happen to run `configure`. `analyze` should report "linter X is in `enable` but tool-disabled" as a finding, so the 0c6c4c7-style decisions propagate visibly instead of silently.
3. **This tool doesn't fully eat its own dogfood.** Own `.golangci.yml`: `noinlineerr` is not enabled (good) but also not in `disable:` (unlike what the tool would produce downstream), and **7 inert exclusion-rule mentions remain** (`pkg/audit/`, `loader.go`, `analyzer.go`, `fixer.go`, `version_checker.go`) — dead config left over from before the disable decision. Exclusion pruning for unenabled linters doesn't exist (settings are pruned, exclusion rules are not).
4. **Cross-repo config drift is fought by hand.** 12 near-identical `.golangci.yml` files in go-appkit; one linter decision required 11 manual edits + 1 comment fix. The tool exists to do exactly this (`configure` per module), but it wasn't run here — I hand-edited to keep the diff surgical. Tradeoff recorded; a "sweep siblings" mode would make the ecosystem-wide decision cheap.
5. **Deliberate divergences need an expiry or registry.** flightrecorderhealth's divergence comment went stale the moment the user's policy changed. Divergences documented only in comments drift silently; they belong in the sidecar policy file or a checked list.
6. **Verification depth.** I verified config _validity_, not config _effect_. One `golangci-lint run` on the two modules with known findings would have closed the loop empirically.
7. **Search order.** Finding the source project: I `sed`-inspected 5 candidate `example/main.go` files before grepping `rec.Start()`. Grep-for-the-unique-string first would have been one step.
8. **Memory capture discipline.** The go-appkit invariant ("noinlineerr force-disabled repo-wide, decision 2026-10-13") lives only in this report so far. Project AGENTS.md is the right home; not yet written.

## f) Things We Should Get Done Next

Ranked by impact. Impact: Critical/High/Medium/Low. Effort: S <30min, M 30min–2h, L >2h.

**Closeout of this session's work**

| # | Task                                                                                                                            | Impact | Effort | Category      |
| - | ------------------------------------------------------------------------------------------------------------------------------- | ------ | ------ | ------------- |
| ~~1~~ done — golangci-lint run ./... gives 0 issues in go-appkit/flightrecorder and go-appkit/otel (golangci-lint v2.15.0, 2026-12-09) | ~~Run `golangci-lint run ./...` in `go-appkit/flightrecorder` and `otel` — prove zero noinlineerr findings post-change~~ | ~~High~~ | ~~S~~ | ~~Quality~~ |
| ~~2~~ done — committed by the go-appkit daemon (HEAD auto-commits b4acc1aa0/a87ce4a7b); all 16 go-appkit configs list noinlineerr under disable | ~~Confirm go-appkit changes are committed (auto-commit daemon) and the diff is exactly the 11 config files~~ | ~~High~~ | ~~S~~ | ~~Cleanup~~ |
| ~~3~~ done — swept: the 2026-11-02 fleet sweep converged 143 siblings and the tool-disabled force-move is a normalizer step applied on every configure (moveToolDisabledLinters) | ~~Answer question (g)1 and, if approved, sweep all ~160 sibling projects for `noinlineerr` under `linters.enable`; fix every hit~~ | ~~High~~ | ~~M~~ | ~~Cleanup~~ |
| ~~4~~ done — 0c6c4c7 dated in go-appkit history (git show -s 0c6c4c7, checked 2026-12-09) | ~~Get the date of commit `0c6c4c7` (when noinlineerr became tool-disabled) to size how many sibling configs predate the guarantee~~ | ~~Medium~~ | ~~S~~ | ~~Documentation~~ |
| ~~5~~ done — the current invariant stands in go-appkit AGENTS.md:57 (FORCE-DISABLED fleet-wide, owner ruling 2026-10-13); no stale text remains | ~~Grep go-appkit's `AGENTS.md`/`TODO_LIST.md`/`FEATURES.md`/`docs/` for noinlineerr mentions; fix stale text~~ | ~~Medium~~ | ~~S~~ | ~~Documentation~~ |
| ~~6~~ done — go-appkit AGENTS.md line 57 records the force-disable (owner ruling 2026-10-13); all 16 go-appkit configs list noinlineerr under disable | ~~Record the invariant in go-appkit's `AGENTS.md`: noinlineerr force-disabled repo-wide (decision 2026-10-13)~~ | ~~Medium~~ | ~~S~~ | ~~Documentation~~ |

**Tool gaps found this session (golangci-lint-auto-configure)**

| #  | Task                                                                                                                                                                        | Impact | Effort | Category      |
| -- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------ | ------ | ------------- |
| ~~7~~ done — the merger path normalizes through moveToolDisabledLinters (pkg/linter/normalize_config_shape.go:22), so merge cannot resurrect tool-disabled linters | ~~Enforce `DisabledLinters` in the merger path (`mergeLintersConfig`/`mergeEnableDisable`) so `merge` cannot resurrect tool-disabled linters; add BDD spec~~ | ~~High~~ | ~~M~~ | ~~Bug~~ |
| ~~8~~ **NOT-DO — NOT-DO — redundant: configure/check surfaces the force-move as a normalizer change in the plan/diff, so a separate analyze finding would duplicate it.** | ~~Add an `analyze` finding: "linter in `enable` is tool-disabled (`DisabledLinters`)" so stale configs surface without a configure run~~ | ~~High~~ | ~~M~~ | ~~Feature~~ |
| ~~9~~ done — the 2026-11-02 fleet sweep ran configure across 143 siblings (CHANGELOG 0.12.0); the tool-disabled move is a normalizer step (moveToolDisabledLinters, pkg/linter/normalize_config_shape.go:107), so it was applied by the tool, not by hand | ~~After item 3's sweep: run this tool's `configure` across affected sibling modules instead of hand-editing (dogfood + churn measurement)~~ | ~~High~~ | ~~M~~ | ~~Quality~~ |
| ~~10~~ done — the policy table is guarded by the data-integrity specs (pkg/constants/data_integrity_test.go); LinterPriorities/LinterReasons no longer exist post-reconciler | ~~Verify `noinlineerr` complies with the gotcha-#10 invariants (no `LinterPriorities`/`LinterReasons` entries) — data-integrity tests should already pin this; confirm~~ | ~~Medium~~ | ~~S~~ | ~~Quality~~ |
| ~~11~~ done — fixer_disabled_linters_test.go pins the enable-to-disable move for tool-disabled linters | ~~Regression spec: config with `noinlineerr` in enable → `configure` → assert moved to `disable` (may already exist in fixer tests; verify, add if missing)~~ | ~~Medium~~ | ~~M~~ | ~~Quality~~ |
| ~~12~~  **→ routed to TODO_LIST Low Priority row: Warning on tool-disabled force-move | Surface a user-visible warning (not just `Debugf`) when a DisabledLinters force-move fires (`fixer_config.go:433`) | Low | S | Feature | <!-- fresh:skip: routed -->
| ~~13~~ done — this repo's .golangci.yml carries noinlineerr under exclusions/disable paths (lines 291-457, all under disable); config verifies (CI schema-verify green) | ~~Clean this repo's own config: move `noinlineerr` to `linters.disable` next to `depguard`, delete the 7 inert exclusion-rule mentions~~ | ~~Medium~~ | ~~S~~ | ~~Cleanup~~ |
| ~~14~~ done — the exclusion sweep shipped: RenameDeprecatedInExclusionRules rewrites/drops dead names (pkg/linter/normalize_exclusion_rules.go; 2026-10-13 17-50 session) | ~~Consider pruning exclusion-rule entries whose linters are not enabled (settings already have `pruneUnenabledLinterSettings`; exclusion rules have nothing)~~ | ~~Medium~~ | ~~M~~ | ~~Feature~~ |
| ~~15~~ done — FEATURES.md:70 "Tool-level disabled linters exempt" documents the invariant | ~~Document the user-facing guarantee in README/FEATURES: "DisabledLinters are moved to `linters.disable` on every configure run, in every code path" — true only after item 7~~ | ~~Low~~ | ~~S~~ | ~~Documentation~~ |
| ~~16~~ done — resolved rather than tracked: the merger normalizes via moveToolDisabledLinters (pkg/linter/normalize_config_shape.go:22); the orphan-prune residue stays in its own TODO row | ~~Record the merger split brain in this repo's `TODO_LIST.md` (HARVEST input so it survives this report)~~ | ~~High~~ | ~~S~~ | ~~Documentation~~ |

**go-appkit follow-ups**

| #  | Task                                                                                                                                                                            | Impact | Effort | Category      |
| -- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------ | ------ | ------------- |
| ~~17~~ **Won't implement — Won't implement — go-appkit owner call; noinlineerr no longer flags regressions and nothing forces a manual cleanup sweep.** | ~~Decide whether remaining inline error handling in go-appkit deserves manual cleanup now that noinlineerr no longer flags regressions~~ | ~~Medium~~ | ~~M~~ | ~~Quality~~ |
| 18 **→ routed to TODO_LIST Low Priority row: (repo: go-appkit) DisabledLinters CI guard <!-- fresh:skip: routed -->** | Add a CI/data guard in go-appkit: no `DisabledLinters`-class linter (at least noinlineerr) under any `enable:` — blocks copy-paste re-introduction across the 12 configs | Medium | S | Quality |
| ~~19~~ **NOT-DO — go-appkit records the decision in its AGENTS.md (line 57), the durable place; no TODO_LIST or CHANGELOG entry was written.** | ~~Note the force-disable decision in go-appkit's `TODO_LIST.md`/CHANGELOG~~ | ~~Low~~ | ~~S~~ | ~~Documentation~~ |
| ~~20~~ done — still current: go-appkit/flightrecorderhealth/.golangci.yml enables goimports and gofumpt only, no gci; the header comment is intact (2026-12-09) | ~~Re-check flightrecorderhealth's remaining documented divergence ("no gci formatter") is still current~~ | ~~Low~~ | ~~S~~ | ~~Documentation~~ |
| ~~21~~ **Won't implement — Won't implement — superseded by the parity corpus harness (TestParityCorpusConverge), which pins configure behavior on real fixtures.** | ~~Sandbox test: run `configure` on a COPY of one go-appkit module config; confirm it produces the same noinlineerr outcome as the hand edit (product parity check, no repo churn)~~ | ~~Medium~~ | ~~S~~ | ~~Quality~~ |

**Process / observability**

| #  | Task                                                                                                                                                         | Impact | Effort | Category      |
| -- | ------------------------------------------------------------------------------------------------------------------------------------------------------------ | ------ | ------ | ------------- |
| ~~22~~ **NOT-DO — NOT-DO — superseded by the documented caveat in go-appkit AGENTS.md: LSP lint output is NOT ground truth; the CLI from the module dir is the verdict.** | ~~Identify which lint loop/cache served the stale finding to the user (finding referenced code fixed before the session); fix or document the staleness window~~ | ~~Medium~~ | ~~S~~ | ~~Bug~~ |
| ~~23~~ **Won't implement — Won't implement — session-process lesson, already recorded in this report's section d; no artifact to change.** | ~~Standing rule for pasted linter findings: verify the cited file state first, explain rationale second (this session had it inverted)~~ | ~~Low~~ | ~~S~~ | ~~Process~~ |
| ~~24~~ **Won't implement — Won't implement — session-process lesson, recorded in this report's section d; no artifact to change.** | ~~When editing multiple files in one project, batch read all targets before any edit call (prevents read-before-edit round-trip failures)~~ | ~~Low~~ | ~~S~~ | ~~Process~~ |
| 25 **→ routed to TODO_LIST Low Priority row: dogfood-vs-surgical-edit decision rule <!-- fresh:skip: routed -->** | Document the dogfood-vs-surgical-edit decision rule (when to run the tool on downstream repos vs hand-edit) in this repo's AGENTS.md | Low | S | Documentation |
| ~~26~~ done — harvested: the fifth sweep (2026-11-02) and this 2026-12-09 sweep closed the residue; survivors live in TODO_LIST rows | ~~Run HARVEST next session: items 3, 7, 8, 16 into `TODO_LIST.md`; items 9, 14, 21 as ROADMAP fuel~~ | ~~High~~ | ~~S~~ | ~~Documentation~~ |

I stop at 26 deliberately: every item above is derived from something actually observed this session. Filling out to 50 would mean inventing scope you told me not to research (items 3 and 9 will spawn the real follow-up list once the sweep runs).

## g) Questions I Cannot Figure Out Myself

1. **Scope of "FORCE disabled":** go-appkit only, or all ~160 sibling projects? I found the mechanism is per-configure-run; any sibling config written before commit `0c6c4c7` still enables noinlineerr and will keep flagging it. I can sweep, but that touches many repos you did not name — your mandate decides.
2. **Should I fix the merger split brain now?** The `merge` subcommand can re-introduce tool-disabled linters (e.g. noinlineerr) into an enable list, silently undoing today's work for any project that ever merges configs. Fixing means a code change in this tool (filter in `mergeLintersConfig` + BDD spec). Priority is yours — I don't know whether `merge` is in active use anywhere.
3. **flightrecorderhealth's divergence was deliberate** (documented: "noinlineerr additionally enabled, catches inline err decls"). Did your blanket force-disable supersede it, or do you want that one module to keep the linter and I revert its config?

---

_A point-in-time snapshot. Section (f) is the HARVEST input — it dies here if not pulled into `TODO_LIST.md` next session. Report committed by the auto-commit daemon (harness forbids manual commits without explicit request)._
