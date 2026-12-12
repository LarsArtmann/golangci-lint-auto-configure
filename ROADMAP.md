# Roadmap

Long-term direction and raw ideas not yet refined into bounded tasks. Actionable,
scoped work lives in `TODO_LIST.md`; shipped features live in `FEATURES.md`.

---

## Themes

### 1. Validation & schema alignment (ongoing)

- **`LinterMinVersions` accuracy audit** — cross-check `since` values against
  upstream golangci-lint release notes (the codegen generator helps but the
  hand-curated version gates still need periodic verification).
- **`DeprecatedLinters` target audit** — verify every replacement points to a
  linter that exists in the current golangci-lint v2. (Partially covered by
  `data_integrity_test.go`, but not against upstream accuracy.)
- **Schema-version sync as a discipline** — the `min-length` incident
  (2026-09-11) showed the gap between the generator's schema snapshot (v2.13)
  and the tool's advertised minimum (v2.12.0 since 2026-10-07). The concrete CI gate lives in
  TODO_LIST; the durable idea is treating "every injected default must verify
  against the minimum supported golangci-lint" as an invariant, not a one-off fix.

### 2. Config propagation & settings refresh

- **Formatter-side capability probe** — `RemoveUnknownFormatters` symmetrical to the
  linter gate; whether any formatter record (e.g. `swaggo`) names a formatter absent
  from stock binaries is unverified (2026-10-16 issue #15 closeout).
- **Sidecar `never-enable` accepting a deprecated linter name** (translate to the
  successor at load) — design only; today a deprecated name in `never-enable`
  matches nothing (2026-10-13 exclusion-sweep report f40).
- **Settings refresh scope** — `--force-settings` covers `configure`; the
  detect/recommend paths do not accept it yet, so analysis-only runs can still
  surface stale settings they cannot fix.
- **Settings-key exhaustiveness** — unknown-key soft warnings exist at load
  time; a complementary "known keys the tool _should_ manage but doesn't" audit
  (driven by `cmd/generate-settings` output) would catch silently-unmanaged
  settings.
- **Exclusion-merge control & observability** (routed from the 2026-07-31
  50-item list, never refined) — a `--reset-exclusions` flag (replace all
  exclusion rules with defaults), a `--validate-merge` dry-run (which rules
  would merge, which linters get added), and versioned default exclusion rules
  ("v1 defaults" vs "v2 defaults"). One coherent theme: make RuleKey merging
  visible and reversible instead of implicit. (Shipped along the way:
  `--show-merged-rules` logging, and exclusion-rule merges recorded in the
  audit ledger as `exclusion-rule-merged` — pinned by
  `exclusion_merge_ledger_internal_test.go`.)
- **Comment-preserving YAML round-trip** — `yaml.Node`-based save path that
  preserves comments and blank lines (current `SaveConfig` reorders/reformats);
  pairs naturally with a `--indent` override flag. Fuzz tests for
  `detectYAMLIndent` and `mergeExclusionLinters` (duplicate-heavy/randomized
  inputs must never panic) belong to the same robustness theme.
- **`run.go` hardening tail** (routed from the 2026-09-28 Go-1.27 session) —
  treat `1.27.0` ≡ `1.27` as a no-op rewrite (avoid churn on zero-patch
  specs); rescue go.mod-driven overspecification (a `go 1.27.1` directive
  can still push `run.go` past the binary); an `analyze`/`report`/`validate`
  `--fix` affordance for the classified `run.go` error; fuzz
  `NormalizeGoMajorMinor`/`CompareGoMajorMinor`; a doctor-style diagnostic
  that prints local Go vs golangci-lint build Go side by side.
- **Schema-verify coverage beyond the fixture** — the CI schema gate proves
  the generated fixture verifies; extending the same `golangci-lint config
  verify` pass to `examples/*.golangci.yml` and `test.golangci.yml` would
  close the remaining unverified in-repo configs.

### 3. CLI layer testability

- **Narrow interface adoption** — `CommandResult` + the `Flags` struct landed
  (2026-07-26); some CLI functions still accept the concrete `*config.Loader`
  where the `ConfigReader`/`ConfigWriter` sub-interfaces would make every code
  path mockable.
- **`internal/cli` suite performance** — profile, parallelize, trim sleeps
  (the 116s → 48s parallel `-race` win landed 2026-09-13; remaining idea is
  trimming the serial `cmd/` tail).

### 4. Build automation & process maturity

- **Auto-commit daemon quality** — the daemon mixes file types into generic
  commits, bumped go.mod/go.sum without `vendorHash.nix` (breaking `nix build`
  for all clones), and produces `heuristic` messages that are now public
  history. The vendorHash guard shipped 2026-09-11 (scripts + CI drift check);
  the remaining theme is making daemon commits deliberate (Renovate-style PRs,
  file-type-scoped messages, or push heartbeats).
- **Status report lifecycle cadence** — the 2026-09-11 and 2026-10-07
  docs-health sweeps archived the fully-resolved 2026-06/07 reports (38 live
  reports remain as of the 10-07 sweep); the standing rule (quarterly, or
  keep-latest-N, `docs/status/README.md`) keeps `docs/status/` containing
  only live residue.
- **Multi-system flake checks** — `nix flake check --all-systems` currently
  omits aarch64-linux/darwin targets; either gate explicitly or extend.
- **BuildFlow upstream feedback** — file the language-filter issue (the
  "9 tools unavailable" health check counts JS/TS+Python tool absence as
  failures for a Go-only repo) and the findings-gate advisory-vs-blocking
  design question; both are external, low-effort, and unblocked
  (routed from the 2026-09-13 pareto session).

### 5. Error handling governance (largely complete)

- **Swallowed-error audit cadence** — quarterly `erraudit` re-check (last full
  re-check 2026-10-07: 81 findings, all triaged as intentional/idiomatic; next
  due ~2027-01). Exit code governance remains best-in-class: a single
  `os.Exit()` in `Main()` via `errorfamily.ExitCode()`.
- ~~**Error-code registry**~~ — shipped (M28): `pkg/errors/codes.go` +
  convention tests, every used code registered and template-locked.

### 6. Public-repo operations & launch

The repo went public 2026-09-09 and got metadata + CI rehabilitation
2026-09-11. Remaining launch-tier ideas, gated on user decisions:

- **Website launch** — homepage field is deliberately empty; a docs site would
  fill it (website-launch pattern exists for sibling repos).
- **Demo GIF/asciinema in README** — the tool's before/after config diff is
  inherently visual; no demo asset exists.
- **Announcement** (r/golang, HN, X) — depends on support posture: officially
  maintained OSS (triaged issues, response expectations) vs portfolio code.
- **Community tier** — issue/PR templates are the cheap part; Discussions was
  decided against (sibling consistency), revisit only if the support posture
  changes.

---

## Open questions (user-gated, not tasks)

Each open question below now has a one-page decision memo in
`docs/decisions/` (2026-10-07) with options, costs, and a recommendation —
answering is a 5-minute read per memo:

- **OTEL scope** (decided 2026-11-02): traces shipped, strictly opt-in
  (`--otel` / `GOLANGCI_LINT_AUTO_CONFIGURE_OTEL`, OTLP/HTTP only, SDK
  isolated in `pkg/telemetry`); gRPC transport, metrics, and log signals
  stay parked until a real consumer asks for them.
- **Git history sanitization**: sibling-project references exist in pre-cleanup
  history (accepted 2026-09-09). Reopen as a `git filter-repo` purge, or close
  as "acceptable forever"? Everything downstream (gitleaks scope, announcement)
  depends on this. **Update 2026-09-11**: full-history gitleaks scan
  (`gitleaks git . --log-opts=--all`) over 1,117 commits / 9.95 MB found
  **zero secrets** — the exposure is limited to sibling project _names_ (all
  public repos), so the security dimension is closed; only the
  name-privacy/announcement dimension remains open.
- **gohumanize strategy**: project-specific (current, dep-gated on
  `dustin/go-humanize`) vs everywhere (requires custom-binary story for stock
  golangci-lint users). Analysis in `docs/archive/status/2026-08-05_04-14…md`; decision
  blocked since 2026-08-05. Open sub-question (2026-12-08 report f45): should
  `gohumanize` be recommended at all when no `.custom-gcl.yml` exists (it cannot be
  adopted otherwise)?
- **Daemon-mangled commit messages**: several mid-2026-07 commits have
  truncated/garbled messages (`5b91141`, `df5f006`, `dc2b0d6` era). Rewrite via
  rebase (public-history risk), annotate via `git notes`, or leave as-is?
- **Homepage + announcement posture** (routed 2026-09-14, pareto plan T27.2):
  both the website launch (homepage field is deliberately empty, theme 6) and
  any public announcement (r/golang, HN, X) gate on one decision — is this
  officially maintained OSS (triaged issues, response expectations, launch
  support) or portfolio code? Decide the posture first; the homepage, the
  announcement, and the gohumanize strategy all inherit from it.
- **Cross-repo write authorization** (routed 2026-10-07 from the 09-14 pareto
  wrap-up, g3): 8 sibling repos have uncommitted `min-length` → `min-len`
  repairs from the 2026-09-13 sweep; committing them needs per-repo push
  authorization. Also covers the fleet sweep follow-ups in TODO_LIST.
- **Withheld-plugin advisory posture** (2026-12-08 report §g.3): keep the one
  configure-run warning, gate it on `.custom-gcl.yml` existing, or remove it — if
  removed, delete `Unsupported` from `DesiredConfig`, `ConvergeResult`,
  `linter.Evaluation` and `warnUnsupportedRecommendations` as one coherent removal.
- **Homebrew/Scoop tap publishing posture** (routed 2026-10-07 from the
  release-hardening reports): `.goreleaser.yaml` has homebrew_casks/scoop
  blocks wired with `skip_upload: true` and a PAT slot in `release.yml` —
  publish (create the tap repos, flip the flags, own the first cask), or
  delete the dead blocks? Deciding also cleans up the release-page footer,
  which still advertises the non-working install methods.
- **BuildFlow posture** (2026-12-12 report §g.1): the repo deliberately has no
  `.buildflow.yml` (gotcha 31(f): invoke with `CGO_ENABLED=1`), but the
  2026-12-11 session hit three BuildFlow-side papercuts — a false-green
  golangci-lint step, SQLITE_BUSY-eaten run records breaking `--failed-only`,
  and steps ignoring `.lychee.toml`/history exclusions. Add a minimal
  `.buildflow.yml` (env pin + `fail_on` policy + explicit excludes) even
  though it duplicates provider defaults, or keep these as BuildFlow-repo
  work behind the consolidated TODO_LIST row?

---

## Explicit non-goals

- **Re-implementing golangci-lint** — this tool configures and optimizes
  golangci-lint; it does not replace its analysis engine.
- **A GUI** — the CLI + report outputs (HTML/JSON/SARIF) are the interface.
- **CBOR support** — report types are JSON-only; CBOR is not a target.
- **Active v1 config feature development** — v1 config support is
  maintenance-only (0 live v1 configs across 160 sibling projects, 99.4% are
  v2). The v1→v2 migrator (`migrate` subcommand) is kept functional but no new
  v1 features will be added. Bug fixes only.
- **Promoting the sidecar policy file** — `.golangci-lint-auto-configure.yml`
  has 0 adoption across 160 projects. The feature stays functional (backward
  compatible) but will not be actively promoted. The `--pragmatic` flag is the
  preferred friction-reduction mechanism going forward.
- **Splitting the repository** — decided NO (2026-09-14, ratifying
  `docs/archive/PROJECT_SPLIT_EXECUTIVE_REPORT.md`): one responsibility,
  packages coupled to exactly that purpose. Reopen only if a genuinely
  independent second consumer of a whole package family appears.
- **Extracting `pkg/detection` / `pkg/constants` into sibling libraries
  (for now)** — `docs/archive/PARTS.md` rated these HIGH in April 2026, but
  no second consumer appeared in 4+ months. Revisit only when one does;
  until then, extraction's release/maintenance burden outweighs the value.
- **CUE / external policy files for merge strategies** — declined in the
  reconciler plan (`docs/planning/2026-10-13_17-45_SUPERB-declarative-reconciler.md`,
  line 327): compile-time safety on curated values beats serializability
  (harvested 2026-12-09 from the 2026-10-14 legacy-engine deletion report).
- **Key-level merge surgery** — merge strategies stay path-level; nested
  settings keep coarse semantics (same plan, line 328).
- **A typed `OutputConfig.Formats`** — investigated and deliberately kept as
  `map[string]any`. This tool round-trips arbitrary user config; a typed struct
  would risk dropping unknown YAML fields. The flexibility is the feature.
