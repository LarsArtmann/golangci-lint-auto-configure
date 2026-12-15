# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/).

## [Unreleased]

### Changed

- **golangci-lint v2.16.0 release alignment.** The recommended version
  (`ExpectedGolangCILintVersion`) is now v2.16.0, closing the "v2.16.0
  detected but v2.15.0 is recommended" warning on current binaries.
  The schema snapshot moved to the v2.16.0 tag file (gains predeclared's
  new `mode` option; exhaustive's struct reverts to the key set the
  v2.16.0 binary actually validates — its renamed v2.15-era aliases warn
  at runtime and fail `config verify`). All four CI golangci-lint pins
  run v2.16.0 and the e2e pin matrix gained the v2.16.0 cell. The
  "newer than expected" version-checker spec now derives its version
  from the constant, so a recommendation bump can never break it again.
  Upstream shipped no new linters, deprecations, or breaking config
  changes in v2.16.0.
- TODO_LIST purge (2026-12-09): DONE 2026-11-02: fleet sweep converged all 143 eligible siblings (108 converged+pushed, 22 verified no-op, 15 post-push schema heals) — `docs/status/archived/2026-11-02_13-12_fleet-sweep-complete-143-repos.md`. Remaining tail: local siblings need `git pull --ff-only` catch-up (command in the report) — done (fleet sweep of all 143 eligible siblings shipped in v0.12.0 (CHANGELOG 0.12.0, Fleet convergence sweep complete; report docs/status/archived/2026-11-02_13-12_fleet-sweep-complete-143-repos.md); the local catch-up tail is tracked by the fleet catch-up TODO row)
- TODO_LIST purge (2026-12-09): DONE 2026-11-02: `RemoveStaleTechGatedLinters` normalizer shipped and the fleet sweep retracted every stale entry (post-sweep GitHub: 0 arangolint, 2 clickhouselint where the tech genuinely exists) — done (shipped in v0.12.0 (CHANGELOG 0.12.0, fleet convergence sweep: stale tech-gated linter retraction, normalizer pkg/linter RemoveStaleTechGatedLinters))

## [0.12.0] - 2026-11-02

### Added

- **Release pipeline hardening.** Releases are signed with cosign v3's
  required bundle format (one `.sigstore.json` per artifact; no separate
  `.sig`/`.pem`), a dispatchable workflow backfills signatures and SBOMs onto
  an already-published release, `post-release-verify.sh` now checks signature
  bundles, SBOM assets, the GHCR tag, and the Homebrew cask, and a GHCR
  cleanup workflow deletes stray image tags without ever touching a version
  that carries other tags. Dependency-bot branches get `vendorHash.nix`
  committed straight to the PR, so Dependabot go_modules updates are green
  and mergeable instead of red by construction.
-
- **Managed-settings refresh: curated blocks that the tool wrote and the
  curation has since evolved now update in place, without touching user
  tuning.** Provenance is a historical-hash table
  (`constants.ManagedSettingsHistory`): a settings block whose canonical
  hash matches a recorded older curated generation is proven tool-written
  and stale, so the default strategy plans one update to the current
  curated default (audited as `refreshed-managed-settings`); any other
  existing block remains user-owned and untouched, and `--force-settings`
  keeps its overwrite path. The table replaces the sketched comment-stamp
  design, which the YAML writer's comment loss would have destroyed on the
  first save. The seed generation is the v0.11.x wrapcheck default, so
  every fleet config carrying the pre-errorfamily-exemption regexps
  refreshes on the next configure pass.
- **Fleet convergence sweep complete: all 143 eligible sibling repos
  converged, pushed, and verified on GitHub (2026-11-02).** 108 repos
  received the full convergence (stale tech-gated linter retraction,
  deprecated-linter sweep, issue caps → 0, curated settings alignment), 22
  verified as already-converged no-ops, and 15 carried pre-existing v1-era
  settings keys that golangci-lint v2.15's stricter `config verify` rejects —
  each healed with a surgical `fix(config)` commit whose recipes now seed the
  `KnownBadSettingsKeys` policy deliberation. The sweep also proved the
  committed-hook class of false-positive verifications (`--no-verify` +
  remote-head confirmation is now the recorded protocol) and surfaced an
  inverted upstream schema drift: the v2.15.0 binary enforces exhaustive
  setting names that the v2.15.0 committed jsonschema still lists under the
  old ones. Full per-bucket totals, scars, and the heal inventory:
  `docs/status/archived/2026-11-02_13-12_fleet-sweep-complete-143-repos.md`.
- **Regression-loop detection is back, declaratively.** When the audit
  ledger shows the tool auto-enabled a linter that the user has since
  removed (and the config no longer enables), the converge renderer now
  declines to re-recommend it — the exact remove/re-add loop the ledger
  observed is not recreated. Each decline is surfaced in the run result,
  recorded as a `suppressed-re-enable` audit entry, and accompanied by a
  printed (never auto-written) copy-paste block for the durable
  `never-enable` sidecar section, since the ledger signal is per-machine
  and 90-day-purged. A manual re-enable in the config always wins over
  the suppression; SDK consumers get the same behavior by injecting a
  recorder via `client.Options.Recorder`.
- **Optional OpenTelemetry tracing, strictly opt-in.** `--otel` or
  `GOLANGCI_LINT_AUTO_CONFIGURE_OTEL=1` enables OTLP/HTTP trace export
  (endpoint via the standard `OTEL_EXPORTER_OTLP_*` env vars); default runs
  stay local-only with a noop tracer and zero egress. One root span per
  command (`cli.<command>`) plus engine spans (`fix-config`, `migrate`)
  carry `config.path`, `dry_run`, `priority`, `changes.total`, and error
  family/code on failure. Reusable packages import the OpenTelemetry API
  only; the SDK and exporter live in `pkg/telemetry` at the CLI boundary,
  so embedded SDK consumers (BuildFlow) keep noop tracers unless the host
  registers a provider. Setup/flush failures warn and degrade to noop, and
  the final flush is bounded to 5 seconds.
- **Audit-ledger coverage is now 4/4 mutating paths.** `migrate` writes a
  `config-migrated` entry on real (non-dry) migrations, `configure
  --preset` writes `preset-applied` (preset names in the Linter field), and
  SDK consumers can inject a recorder via `client.Options.Recorder` — which
  also enables `PreviouslyAutoEnabled` regression-loop detection for
  embedded runs. Run-ledger creation and the
  `GOLANGCI_LINT_AUTO_CONFIGURE_NO_AUDIT` env var are centralized in
  `audit.OpenRunLedger` / `audit.EnvVarDisable` (migrate honors the env
  var; it binds no `--no-audit` flag of its own). Dry and check runs still
  record nothing.
- **golangci-lint v2.15.0 is the new baseline.** The CI lint/test jobs and
  all four golangci-lint-action pins run v2.15.0, `ExpectedGolangCILintVersion`
  matches, and the JSON-schema snapshot behind the generated settings
  reference is captured from the v2.15.0 tag (sole new key:
  `exhaustruct_v5.allow-empty-blank-assignments`; the curated minimum stays
  v2.12.0).
- The `migrate` subcommand converts the remaining v1→v2 settings
  transformations the official migration guide prescribes:
  `misspell.ignore-words` → `ignore-rules`, `predeclared.q` →
  `qualified-name`, `predeclared.ignore` string → list, `sloglint.context-only:
  true` → `context: all`, `govet.check-shadowing` → `enable: [shadow]`
  (with the shadow entry deduplicated), and gocritic ruleguard's
  `${configDir}` → `${base-path}`. It also drops keys that no longer exist
  in v2 (`errcheck.exclude`/`errcheck.ignore`, `unused.exported-is-used`,
  `usestdlibvars.os-dev-null`/`syslog-priority`) and carries
  `path-except`/`source` through the `issues.exclude-rules` →
  `linters.exclusions.rules` move instead of silently losing them. It also
  converts the structural v1 sections the guide prescribes: `issues.exclude`
  becomes path-anchored exclusion rules with a `(?i)` prefix (v1 matched
  case-insensitively unless `exclude-case-sensitive: true`),
  `issues.exclude-use-default` becomes the four v2 exclusion presets,
  `issues.exclude-dir-use-default` and `run.skip-dirs-use-default` become the
  guide's default directory exclusions (deduped against user `exclude-dirs`;
  an explicit v1 `false` opts out), and `output.format` compound tokens
  become the `output.formats` map (`colored-line-number` → `text` with
  `colors`, `junit-xml-extended` → `extended`; v2-dropped formats such as
  `github-actions` are dropped). Flag conversions are version-gated so
  re-running `migrate` on a migrated config reports zero fixes. A v1 config
  carrying every legacy key now migrates to a config
  `golangci-lint v2.15.0 config verify` loads clean.
- A new `exhaustivestruct-chain` parity-corpus fixture pins the one-run
  supersession-chain collapse (`exhaustivestruct` → `exhaustruct` →
  `exhaustruct_v5`) including settings ported across both hops.
- The curated wrapcheck defaults now include an `ignore-sig-regexps` entry
  for LarsArtmann classified-error constructors
  (`github\.com/larsartmann/([^/]+/pkg/errors|go-error-family)\.`): wrapcheck
  2.13 (golangci-lint v2.14+ binaries) flags in-module cross-package returns
  from those constructors, which is the house error-handling pattern, not a
  missing wrap — every org consumer (~577 modules) would otherwise flood on
  v2.15.0 binaries.
- `configure` retracts stale project-specific linters: a tech-gated linter
  (arangolint, clickhouselint, gohumanize) that stays in `linters.enable`
  after its dependency left the project can never fire, so the next pass
  removes it and audits the removal as `retracted-project-specific`
  (queryable via `audit --linter`). Undetected technology fails open (the
  entry is kept), and disable entries are never touched — re-adding the
  dependency should find the user's explicit choice.

### Changed

- **Upstream data audit v2.0.0 → v2.15.0.** The supersession table was
  corrected against the official migration guide and v1 deprecation notes:
  `deadcode`, `varcheck`, and `structcheck` now migrate to `unused` (their
  v1 deprecations prescribed unused — the old `staticcheck` mapping silently
  changed the lint surface), `exhaustivestruct` now migrates to
  `exhaustruct` (the old `exhaustive` mapping conflated two different
  linters), and `interfacer`/`nosnakecase` are removed without replacement
  (upstream prescribes none). The deprecated sweep resolves supersession
  chains in one run (`exhaustivestruct → exhaustruct → exhaustruct_v5`
  converges immediately on v2.13+ binaries instead of settling across two
  runs), and successors shared by several predecessors are added exactly
  once with truthful change accounting.
- The `migrate` subcommand renames wrapcheck's v1 camelCase settings keys to
  their v2 kebab-case successors (`ignoreSigs` → `ignore-sigs`,
  `ignoreSigRegexps` → `ignore-sig-regexps`, `ignorePackageGlobs` →
  `ignore-package-globs`, `ignoreInterfaceRegexps` →
  `ignore-interface-regexps`) instead of dropping them — user intent is
  preserved, and `ignoreInterfaceRegexps` was silently lost before.
- wrapcheck's curated settings now exempt the org's classified-error
  constructors: the default `ignore-sig-regexps` carries
  `github\.com/larsartmann/([^/]+/pkg/errors|go-error-family)\.`, because
  wrapcheck 2.13 (shipped in golangci-lint v2.14+ binaries) flags in-module
  cross-package returns from classified-error constructors — the self-repo
  flood alone was 137 findings, and 577 go-error-family consumers flood
  identically on the v2.15 bump. The next `configure` pass renders the
  healed block on every fleet repo, and the parity-corpus goldens were
  regenerated accordingly.
- The E2E pin matrix now also runs against golangci-lint v2.15.0 (the
  latest release), proving configured configs load and `configure --check`
  stays idempotent on the newest binary.
- The pre-release checklist now honors `TMPDIR` for its coverage profile
  and GoReleaser snapshot log instead of hardcoding `/tmp`, so it can run
  on machines whose tmpfs is full.

### Fixed

- Usage errors (unknown flag, bad flag value) now exit 1 (Rejection) instead
  of 75 — cobra flag errors are classified via `SetFlagErrorFunc`, so a typo
  on the command line reads as "user input was wrong", not a transient
  failure worth retrying. Pinned by an exit-code spec alongside the
  `--check`-found-changes Conflict→1 mapping, and `install-hook` gained a
  no-mutation contract spec (writes only `.git/hooks/pre-commit`, never
  `.golangci.yml`).
- **The capability probe is hermetic (ambient-config contamination
  fixed).** The 2026-11-01 audit attributed a "108 of 115 Enabled"
  bare-dir probe to a v2.15.0 output change; reproducing under a clean
  parent directory falsified that — v2.15.0 behaves like v2.14 (Enabled =
  the 5-linter default set), and the real cause was an ambient
  `/tmp/.golangci.yml` discovered by golangci-lint's upward config search
  from the probe's temp cwd. The probe now pins itself to a minimal
  explicit `--config` (version-only), so ambient configs can no longer
  poison the vocabulary or the default-enabled set; the implausible-set
  guard (>half the vocabulary → nil, fail open) remains as defense-in-
  depth.
- The deprecation sweep now also drops
  exclusion rules whose linter list it empties (any scope): golangci-lint
  rejects single-criterion rules at config load ("at least 2 of text,
  source, path, linters" — upstream's `excludeRuleMinConditionsCount = 2`,
  enforced since at least v1.38.0/2021 and in every v2 release), so the
  previously preserved path-only rule shells broke the config on the very
  next lint run.
- `configure --check --diff` no longer writes phantom audit-ledger entries.
  Check mode temporarily saves the converged config to render the diff and
  restores the original right after, but the fixer emitted its audit entries
  during that temporary save — so every drifted check run appended a full
  set of `added-to-enable` entries describing changes that were rolled
  back, poisoning regression-loop detection (`PreviouslyAutoEnabled`) and
  inflating the ledger. Check mode now suppresses the ledger entirely,
  making the documented "dry runs never emit entries" invariant hold.
- The release workflow pins the cosign installer to v2.6.5. The unpinned
  installer picked up cosign v3, which rejects the release signing config
  (keyless service URLs plus `--output-signature`) with "cannot specify
  service URLs and use signing config" — the v0.11.0 tag's release run
  failed after building every artifact. Migrate the signs config to the
  cosign v3 bundle format before unpinning.
- The repo's own lint config is green under wrapcheck 2.13 (shipped in the
  v2.15.0 binary): an `ignore-sig-regexps` entry exempts the in-module
  classified-error constructors (`pkg/errors`, `go-error-family`), whose
  returned errors are the house error-handling pattern, not missing wraps.
  Without it, every local run on a v2.15 binary reported ~137 false
  wrapcheck findings.
- `configure` no longer deletes live settings for linters that run via the
  standard default set. The orphaned-settings prune removed settings blocks
  for any linter outside the enable list — but under `linters.default:
  standard` (the v2 default), default-enabled linters such as `unused` or
  `ineffassign` run WITHOUT being listed, so their settings were live and
  were wrongly pruned as dead weight. The prune now keeps settings for
  linters the analyzer reports as enabled (defaults included) unless they
  are also disabled; under `linters.default: none` the behavior is
  byte-identical. The unused exported `PruneOrphanSettings` normalizer
  (superseded by the closing plan long ago) is removed.

## [0.11.0] - 2026-10-17

### Added

- **Declarative desired-state reconciler is the default configure engine**
  (ADR-017). Configuration is now collect → normalize → render → plan →
  apply, with every stage pure except the file save. Key properties:
  - **Audit = diff**: every applied change is one ledger entry projected from
    the same `Change` object the applier executed; the audit vocabulary now
    covers `moved-to-disable`, `removed-from-enable`, `pruned-settings`,
    `re-enabled`, `suppressed-re-enable`, `exclusion-linter-renamed`,
    `exclusion-linter-removed`, and `exclusion-rule-merged` with the added
    linters named in the reason.
  - **Findings = diff**: `report --format json/sarif/finding` (and the new
    `config-deviation` detector) consume one desired-state `Evaluation`;
    lint mode and apply mode cannot disagree.
  - **User-disable respect**: linters in `linters.disable` are never
    re-recommended; enable/disable conflicts resolve in favor of enable;
    settings of non-enabled linters are pruned (`pruned-settings`).
  - **Tiers derive from measurement**: the pragmatic-noise tier is derived
    from friction evidence (`types.DeriveTier`, threshold 0.8 nolints/config)
    instead of a hand-maintained map; `--pragmatic` is that threshold's user
    handle.
  - **Redundancy is a typed relation table**: lll→golines and gofmt→gofumpt
    live in `constants.RedundancyRelations` with referential-integrity
    checks, not hardcoded engine branches.
  - **Self-hosted**: this repo's own config ships a divergence sidecar
    (`.golangci-lint-auto-configure.yml`) and re-converges to itself
    (`configure --check` exit 0).
  - The legacy imperative pipeline (and its `SetEngine` opt-out) was deleted
    in this release; the declarative reconciler is the only engine, proven
    byte-identical against the legacy goldens by the parity corpus.
- **Go 1.27 compatibility: `run.go` is now version-aware.** golangci-lint
  refuses to load any config whose `run.go` targets a Go version newer than
  the one it was built with, so a local toolchain ahead of the linter binary
  could produce configs that break linting entirely.
  - `run.go` is written as major.minor only (`1.27`, not `1.27.1`) — patch
    releases do not change language semantics and patch-pinning caused a
    config rewrite on every toolchain bump.
  - The value is capped at the Go version the installed golangci-lint was
    built with (detected from `golangci-lint version`), with a warning that
    recommends upgrading golangci-lint.
  - `configure` now repairs an already-broken config (overspecified `run.go`)
    before analysis, audited as `rescued-run-go`; `--check`/`--dry-run`
    instead fail with a classified, actionable error and leave the file
    untouched.
  - Newly created default configs use the normalized major.minor form too
    and omit `run.go` entirely when the local version is unparsable (devel
    toolchains).
  - A project `go.mod` whose `go` directive targets a newer Go than the
    golangci-lint binary was built with now triggers a warning (all modes).
    `go.mod` is the project's declared language version and is never
    rewritten — the fix is upgrading golangci-lint.
  - The classified run.go error now leads its Fix with the concrete repair
    command (`configure --config <path>`), rendered by every command surface
    (analyze, report, validate); `analyze --verbose` prints a Go-versions
    doctor line (local toolchain vs golangci-lint build Go).

### Changed

- **HTML/JSON reports are evaluation-based.** The HTML report renders the
  desired-state evaluation (enabled/disabled/deviations/suppressed plus
  deviation tables); the JSON report carries `Deviations`, `Suppressed`, and
  a `Converged` summary instead of the old recommendation counts.
  `analyze --format json` is unchanged in this release.
- `ConfigAnalysis` priority counts are derived methods, not serialized
  fields.
- **Deprecated-linter replacement now respects the sidecar `never-enable`
  section.** When the replacement linter is listed under `never-enable`,
  `configure` still removes the deprecated predecessor (deprecation cleanup)
  but does NOT add the replacement and does NOT migrate its settings —
  restoring the documented "never added to `enable`, period" contract.
  (`NeverAutoEnableLinters` deliberately stays bypassed on replacements:
  migrating a linter the user manually enabled is migration, not
  auto-enabling. Trace + rationale: `docs/decisions/2026-10-07-memo-never-enable-replacement-bypass.md`.)
- **ADR-016 documents the declined yaml.Node comment-preserving save path**
  with measured spike evidence (comments survive, blank lines do not, deep
  merge is the real cost) and explicit revisit conditions.
- **Exclusion-merge observability (`--show-merged-rules`).** When a default
  exclusion rule matches an existing rule by `RuleKey` and unions additional
  linters into it, `configure --show-merged-rules` logs each merge (rule key
  + added linters), and every non-dry run records an
  `exclusion-rule-merged` entry in the audit ledger. Previously the merge
  was a silent `changed` counter.
- **Benchmarks modernized to `for b.Loop()`** (12 sites across pkg/types,
  pkg/config, pkg/constants) — the compiler keeps loop-carried values alive
  correctly and gopls modernize warnings are gone. CI now also runs the
  `cmd/coverage-check` test package (it was silently outside the CI test
  scope); coverage total verified 72.6% ≥ 65 with it included.
- **Narrow config interfaces in CLI paths.** Seven leaf helpers
  (config diff/restore, clone, validate-loaded, analyze/report config
  resolution, auto-merge listing, default-config creation) now declare the
  Loader methods they use as small interfaces, making them mockable without
  a full `*config.Loader`. Pass-through helpers keep the concrete type.
- **Error-code registry with convention tests.** All 139 error-family
  codes are now inventoried in `pkg/errors/codes.go` (`RegisteredCodes`);
  convention tests forbid unregistered codes at call sites (a typo would
  silently escape every template lookup), forbid dead registry entries,
  pin the `<domain>.<action>` naming convention, and keep the
  message-template table in lockstep with the registry.
- **CI now schema-verifies every shipped example config.** The
  schema-verify job runs `golangci-lint config verify` over
  `examples/*.golangci.yml` and `test.golangci.yml`. The first run caught
  two invalid examples (a nonexistent `varnamelen.max-name-length` key and
  a `revive` rule named `default`, which is not a valid rule) — both fixed.
- **Upstream data audit (golangci-lint v2.14.0):** `LinterMinVersions`
  `since` values and `DeprecatedLinters` mappings match the live v2.14.0
  linter list exactly (wsl, gomodguard, exhaustruct are the only upstream
  deprecations and all are mapped). New data-integrity specs lock the
  cross-table version agreement and the v2.14.0 deprecation set.
- **Fuzz targets pin the core string/version invariants.**
  `NormalizeGoMajorMinor` (idempotence), `CompareGoMajorMinor`
  (antisymmetry, reflexivity, patch-invariance), `detectYAMLIndent`
  (range + determinism on arbitrary bytes), and `mergeExclusionLinters`
  (exact union + fixed point) each carry a Go fuzz target with property
  invariants; CI runs a 30s-per-target fuzz smoke job
  (`scripts/fuzz-smoke.sh`).
- **Minimum supported golangci-lint raised from v2.10.1 to v2.12.0.** The
  new e2e pin matrix proved the curated goconst default injects
  `ignore-tests`, a settings key that only exists since v2.12.0 — on older
  binaries golangci-lint refuses to load the configured config at all.
  Below-minimum installs now get a classified `version.too_old` refusal with
  an upgrade path instead of a broken config. (`exhaustruct_v5` needs
  v2.13.0 but is never auto-enabled, so it does not constrain the minimum.)
- **Graduated Go experiments are no longer injected into `build-tags`.**
  `goexperiment.jsonv2` graduated in Go 1.27 (encoding/json/v2 is on by
  default), so on a Go 1.27+ toolchain the fixer skips it — previously it
  re-added the inert tag on every configure run, fighting hand-cleaned
  configs. Go 1.26 toolchains (where the experiment gate still applies)
  keep getting the tag. Experiments now carry a `GraduatedIn` release; an
  unparsable local version preserves the old inject-all behavior.
- **Go 1.27 is now the minimum toolchain** (go.mod `go 1.27`).
  `encoding/json/v2` is non-experimental in Go 1.27, so `GOEXPERIMENT=jsonv2`
  is no longer required (still set in flake/CI, inert).
- `linter-autoconfigure-sdk` bumped to v0.7.0 (first release with a
  major.minor `go` directive; v0.6.0's `go 1.27.1` floor forced a patch-level
  directive onto every consumer).
- Recommended golangci-lint version (`ExpectedGolangCILintVersion`) raised
  from v2.12.2 to v2.13.2 — the first line built with Go 1.27.
- Recommended golangci-lint version raised from v2.13.2 to v2.14.0 — aligns
  the warning with the CI pin and the dated schema snapshot (v2.14.0 release
  binaries are built with Go 1.27.0, verified from the upstream release
  workflow).
- **Schema snapshot refreshed and dated.** The generated settings reference
  (`linter_settings_generated.go`) is now regenerated from golangci-lint
  v2.14.0's JSON schema (captured from `jsonschema/golangci.jsonschema.json`
  at tag v2.14.0; committed snapshot verified byte-identical on 2026-10-07).
  The generator's `-schema-version` flag stamps the provenance header, and
  the CI schema-verify drift guard passes `-schema-version=v2.14.0` so the
  regen stays byte-identical. The v2.13→v2.14 schema diff added
  `canonicalheader` and `exhaustruct_v5` settings structs plus six new
  settings keys; none affect curated defaults.
- Docker image: builder base bumped `golang:1.26-alpine` → `golang:1.27-alpine`
  (required by the go.mod directive) and runtime golangci-lint
  `v2.1-alpine` → `v2.14.0-alpine` (the old runtime could not lint Go 1.27
  projects and predates the tool's minimum; the new base aligns the image
  with the CI pin and the dated schema snapshot). The dead commented
  "slim variant" block was removed (no `--target` consumer, no user ask).
- **Config and backup writes are now atomic** (crash-safe temp + fsync +
  rename via `go-atomic-write` v0.6.0, now a direct dependency). Audit of
  every write site and its disposition:
  - `pkg/config` `osFS.WriteFile` (the `.golangci.yml` write path and every
    `createBackup` through the `config.FS` seam): migrated, caller perms
    (0600) preserved; new `config.NewOSFS()` constructor exposes the default
    atomic filesystem.
  - `pkg/migration.SaveConfig` (migration YAML writes, 0600): migrated.
  - `internal/cli` config backup (`.golangci.yml.bak`, 0600): migrated
    (`backupFilePermission` constant replaces the magic literal).
  - Report writers (`pkg/report` JSON, `internal/cli/cmd_report.go`),
    `installhook` git hook (0755, executable), and `cmd/generate-settings`
    (dev codegen): documented-keep — not config-bearing; a crash mid-write
    loses a regenerable artifact, not user data, and the hook's executable
    bit is a deployment concern rather than a durability one.
  Pinned by `TestOsFSWriteFileIsAtomicAndPermPreserving`: no temp-file
  residue, full-content replacement, perms preserved through the rename.

### Added

- Release gate (and CI) now runs the SDK's `jsondeterminism` analyzer over
  the whole module: bare `encoding/json/v2` Marshal calls fail the gate. Its
  first run caught 9 production and 27 test-fixture marshals without
  `json.Deterministic(true)` — report writers, the audit ledger, CLI JSON
  outputs, and schema round-trip tests are now byte-stable (snapshot-friendly,
  diff-friendly).

### Fixed

- **Deprecated linter names are now cleaned out of exclusion rules.** The
  deprecation migration (enable-list swap, settings migration) and the
  pre-flight sweep both left `linters.exclusions.rules[].linters` untouched,
  so a migrated config kept carrying the dead predecessor there — producing a
  deprecation warning on every lint run today and a config-load failure once
  upstream deletes the name. A fleet audit (2026-10-07) found 86 of 157
  sibling configs in that state.
  - The fixer now sweeps exclusion rules on every `configure` run, rewriting
    the deprecated name to its replacement (deduplicated when a rule listed
    both) — independent of the enable-list state, so already-migrated configs
    heal too.
  - Version-gated like the enable-set swap: a name is only rewritten once its
    successor exists in the installed golangci-lint.
  - Linters removed without a replacement (e.g. `ifshort`) are dropped from
    exclusion lists; a rule whose Text/Source pattern was scoped purely to
    such a linter is dropped with it (an unscoped pattern would suppress
    matching findings from every linter), while path-scoped rules survive.
  - Every rename/removal is audited in the ledger as
    `exclusion-linter-renamed` / `exclusion-linter-removed`; `--check` and
    `--dry-run` report the pending cleanup without touching the file.
- **Apply mode could discard redundancy-pass normalizations while reporting
  convergence.** In the two-phase apply, the outcome recorded the declarative
  `Converge` pass's normalizer changes by overwriting the phase-one set
  instead of merging — and the redundancy pass (a formatter-superseded
  linter such as `lll` behind `golines`) runs only inside `Converge`, so its
  removals never reached the recorded outcome. Consumers driving apply from
  findings (BuildFlow's golangci-lint provider) saw apply report "already
  converged" while detection kept planning the same removal: a permanent,
  unrepaired finding. Phase-one and converge normalizer changes are now
  union-merged by change key, so disjoint repairs from both sides survive
  and shared repairs count once.
- **Deviation finding tags built from linter-rename arrows crashed the
  finding gate.** A replacement mapping such as `exhaustruct →
  exhaustruct_v5` was used verbatim as a finding tag; the `>` violates the
  finding spec's lowercase-hyphenated tag convention, failing consumers with
  `[corruption:finding.build]`. Tags are now sanitized to the convention.

### Dependencies

- `linter-autoconfigure-sdk` v0.4.1 → v0.6.0 (determinism analyzer + vettool
  cmd; v0.5.0's bootstrap provider lifecycle rides along unused-by-CLI).

## [0.10.0] - 2026-09-23

### Changed

- `pkg/diff.ChangeType` is now an alias of the shared SDK's diff `Kind`
  (linter-autoconfigure-sdk v0.4.1): one change-kind vocabulary across both
  auto-configurers. The underlying values are the lowercase strings
  `added`/`removed`/`modified`; the old int enum's `ADDED`-style `String()`
  had no production consumers. Enable/disable list comparison runs through
  the SDK's deterministic set comparator; user-visible `Description`,
  `FormatChanges`, and `GetSummary` strings are unchanged.

### Dependencies

- Dropped the local `replace` for `linter-autoconfigure-sdk` (was `v0.2.0` +
  replace) and pinned `v0.4.1`: v0.3.1 carried the `SaveJSON` determinism fix
  (map-bearing configs marshal to stable bytes) and pulled `go-atomic-write`
  v0.6.0 + `go-error-family` v0.10.2; v0.4.1 adds the shared diff engine and
  I/O matrix this release aliases onto. The go directive floor moves
  `1.27` → `1.27.1` (dependency-imposed by the SDK tag).

## [0.8.2] - 2026-09-22

### Changed

- go-finding v1.12.0 → v1.13.0 (workspace-aware module floors, `go 1.27`
  root floor) and toolsdk v1.13.0
- `go` directive normalized from `go 1.27.1` to the minor form `go 1.27`
  (fleet-adopted floor form; see ADR-0001 in go-version-auto-configure)
- `validate --format sarif` health findings are now emitted through
  `linter-autoconfigure-sdk`'s `FindingFromIssue` instead of a hand-rolled
  builder loop (second SDK consumer). Behavior deltas: a health issue without
  a known line now gets a file-level position instead of a fabricated
  `Line: 1`, and an empty suggestion maps to `FixStrategyNone` instead of an
  empty `FixStrategySuggest`. The linter-recommendation findings
  (`missing-linter`, per-linter categories/tags) are intentionally unchanged
  — ConfigIssue does not model that metadata. (Entry stranded in Unreleased
  during the original v0.8.2 cut; recorded 2026-09-23.)
- varnamelen shared `ignore-decls` defaults are now stdlib-only: the
  framework-typed entries (`c *gin.Context`, `*httpx.Context`, `*koanf.Koanf`
  historically) injected dead declarations into projects not using those
  frameworks. Framework-specific decls belong in per-project config. (Entry
  stranded in Unreleased during the original v0.8.2 cut; recorded
  2026-09-23.)

## [0.8.1] - 2026-09-11

Ships the goconst schema-fix delivery vehicle: downstream configs now
self-heal, and "the tool emits valid config" is a verified CI invariant
instead of an assumption.

### Fixed

- `goconst` settings schema bug: `GoconstSettings` emitted `min-length`, which
  golangci-lint <2.13 rejects outright ("configuration contains invalid
  elements"); corrected to `min-len` (valid on 2.10–2.13.x) in
  `pkg/constants/linter_settings.go` and in this repo's own `.golangci.yml`.
- Every config the tool previously broke now self-heals: the new
  key-normalization pass renames keys listed in `KnownBadSettingsKeys`
  (currently `goconst.min-length` → `min-len`) on every configure run — the
  only pass allowed to modify existing user settings, bypassing the
  idempotency guard for the exact mapped bad key only. Verified end-to-end
  with `golangci-lint config verify`.
- CI rehabilitation after the main workflow was found manually disabled since
  2026-07-16: test job now installs golangci-lint v2.13.2 (63 `internal/cli`
  specs failed in CI without the binary while passing locally), lint job
  aligned from v2.12.2 to the devShell's v2.13.2, `workflow_dispatch` trigger
  added, and Markdown Lint went from 122 errors across 21 files to 0 across 51.
- Release pipeline: `docker/setup-buildx-action` + `docker/login-action`
  (GHCR) added before GoReleaser — root-cause fix for "Attestation is not
  supported for the docker driver", which failed the Docker publish step on
  v0.7.0, v0.7.1, and v0.8.0 alike; proof pending this `v*` tag.

### Added

- CI schema-compat gate (`schema-verify` job): a fixture containing EVERY
  injected default (linter + formatter settings, run/issues/exclusion
  normalizations) is regenerated through the tool's own `SaveConfig` path, a
  drift guard fails when the committed fixture is stale, and
  `golangci-lint config verify` fails on any schema-invalid injected key —
  the one gate that would have caught the entire `min-length` incident class.

### Changed

- README: CI / Go 1.26+ / MIT badges added

## [0.8.0] - 2026-09-10

Generated-code exclusion derivation is delegated to the gogenfilter
library: one source of truth, scoped derivation, and an end to the
exclusion-whack-a-mole (`.golangci.yml` exclusion rules growing on every
FixConfig run).

### Changed — Generated-code exclusions (library delegation)

- The scanner in `pkg/gogenfilter` is now a thin delegation to
  `github.com/LarsArtmann/gogenfilter/v3` `ScanProject` (v3.6.0): preset
  tables, oapi/dir heuristics, and directory-walk logic are removed from
  this repo; future library improvements flow through without
  re-implementing them here
- Scoped exclusion derivation (gogenfilter v3.6.0): a directory is
  excluded by an anchored `^dir/` pattern only when EVERY .go file under
  it (recursively) is detected-generated; otherwise each file gets a
  precise `^path$` pattern. Mixed directories no longer receive a dir
  exclusion that silently silences hand-written code
- sqlc output-dir discovery via golangci config was dropped in the
  delegation (narrower and safer: only files detected as generated by
  their content markers are excluded)

### Changed — Behavior

- Files carrying only the generic "Code generated … DO NOT EDIT" marker
  (unknown generator) now receive precise per-file exclusions;
  previously they received none and stayed linted. Accepted as the
  correct reading of the Go generated-code marker convention; consumers
  who want such files linted can remove the exclusion in config
- Preset exclusion patterns are emitted only when they match ALL
  detected files of that generator (no silent no-op patterns)

### Added

- Idempotence regression test: running FixConfig twice on a fixture tree
  adds zero duplicate exclusion rules and leaves the exclusion path set
  byte-identical
- Constants pins: `\.gen\.go$`, `_templ\.go$`, and `vendor/` in the
  default linter/formatter exclusion paths (legacy oapi-codegen layout
  coverage)

### Dependencies

- `github.com/LarsArtmann/gogenfilter/v3` v3.5.0 → v3.6.0

## [0.7.1] - 2026-09-10

### Added

- `mockery` (`mock_*.go`) and `counterfeiter` (`fake_*.go`) generator
  exclusion presets

## [0.7.0] - 2026-09-10

Shipped without a changelog section at tag time (convention gap fixed
as of 0.8.0); entries below describe the 0.7.0 tree.

### Added — Policy enforcement

- `never-enable` sidecar section: durable cross-machine signal to never add a linter to `enable`, checked in recommendation and enforcement paths
- Repair re-adds linters removed from `enable` list (prevents regression loops when the tool's own recommendations are undone)
- Regression loop detection via audit ledger: skips re-adding linters that were auto-enabled then manually removed
- Anti-gaming enforcement skips never-enable linters even when they lack a justification entry

### Added — Config output quality

- YAML indentation preservation: SaveConfig now detects the existing file's indentation width (2 or 4 spaces) and preserves it on re-save, eliminating massive whitespace-only diffs that obscured real config changes
- `--force-settings` flag: overwrites existing linter settings with curated defaults, solving the idempotency trap where stale settings could never be refreshed by re-running the tool
- Default exclusion rule propagation: `updateExclusionRules` now merges linter lists when a rule with the same `Path|Text|Source` key already exists, so existing configs automatically receive newly added default linters without duplicate rules

### Changed — Error classification (erraudit review)

- 15 `fmt.Errorf` calls converted to `errorfamily.Wrap*` constructors across 5 files (`ledger.go`, `policy.go`, `cmd_audit.go`, `cmd_configure_config.go`, `cmd_presets.go`)
- 2 unregistered sentinels wrapped at return sites (`errLedgerPathUnavailable`, `ErrConfigPathEmpty`)
- erraudit findings reduced from 218 to 194 (remaining are intentional `context_loss` noise and idiomatic patterns)

### Fixed

- `shortRunID` panic guard: `parts[2][:4]` crashed on malformed audit entry IDs with fewer than 4 hex characters in the third segment

### Added — Project-specific linter: gohumanize

- `gohumanize` recommended only when the project's `go.mod` imports
  `github.com/dustin/go-humanize` (`ProjectSpecificLinters` gate +
  `Detector.HasGoHumanize()`), mirroring the clickhouselint/arangolint
  pattern; only the bare `linters.enable` entry is added (no
  `linters.settings.custom` block — emitting it without a custom binary built
  via `golangci-lint custom` would break stock golangci-lint)
- gohumanize H004 self-detection suppressed with a documented
  `//nolint:gohumanize` in `scripts/validate_linter_data.go`

### Added — CV-config-learned default settings

- New typed settings structs with curated defaults: `GocognitSettings` (25),
  `GocycloSettings` (20), `NestifSettings` (6), `GoconstSettings`
  (`min-occurrences: 5`, `ignore-tests: true`), `TagalignSettings` (curated
  tag ordering: binding, json, yaml, xml, toml, validate, mapstructure)
- `mnd` defaults: `ignored-files: ["_test\\.go"]`; `ignored-numbers`
  intentionally emptied (magic-number suppression is per-project, not
  universal)
- `wrapcheck` defaults: 16 stdlib ignore-sig regexps (fmt, errors, slices,
  maps, sort, time, os, io, strings, strconv, path, filepath)
- `errcheck` defaults: `check-type-assertions: true`
- `varnamelen` defaults: 18 typed `ignore-decls` (db, tx, w, r, …),
  `max-distance: 15`, `min-name-length: 2`
- `depguard` moved from `DisabledLinters` to `NeverAutoEnableLinters`:
  banned-library governance belongs to library-policy, but manual depguard
  config (architectural layer rules) is respected and never stripped
- Orphaned settings pruning: `pruneUnenabledLinterSettings` removes settings
  blocks for linters neither enabled nor disabled (dead weight under
  `default: none`)
- New config health checks in `pkg/types/validation.go`:
  `checkAbsolutePathExclusions` (Unix + Windows) and
  `checkDuplicateExclusionLinters`

## [0.6.0] - 2026-07-27

A large release covering the friction-reduction Pareto plan and the
subsequent quality-debt cleanup. Grouped by theme.

### Added — Friction reduction (data-driven default tuning)

- `--pragmatic` flag: drops the 4 highest-noise linters (gochecknoglobals, wrapcheck, ireturn, funlen) from the dynamic enable set
- `GosecSettings` typed struct with curated excludes (G304, G115) — reduces gosec false-positive friction while preserving unhandled-error detection (errcheck handles known-benign cases surgically)
- `ErrcheckSettings` typed struct with curated `exclude-functions` (`Close`, `fmt.Fprint*`, Builder writes) — reduces errcheck friction by 20%+
- `WrapcheckSettings` typed struct with a curated `ignore-sigs` list
- Friction-driven defaults: expanded `exhaustruct` exclude list with 14 stdlib structs (net/http.Client/Server/Request/Response/Transport/Cookie, net.TCPAddr/Dialer, slog.HandlerOptions, sync.WaitGroup, bytes.Buffer, time.Ticker/Timer, os/exec.Cmd)
- `house` formatter preset (4 formatters: gci, goimports, gofumpt, golines) — the validated winning stack across 128/160 sibling projects
- `forcetypeassert` added to the default `_test.go` exclusion rules
- `gosec`, `errcheck`, `wrapcheck`, `ireturn`, `recvcheck`, `contextcheck`, `exhaustive` added to default `_test.go` exclusion rules

### Added — Architecture & type safety

- `CommandResult` type: optional structured return for CLI commands carrying a user-facing message and explicit exit code alongside the standard error
- `ConfigLoader` God Object interface decomposed into 6 focused sub-interfaces (ConfigReader, ConfigWriter, ConfigDiscoverer, ConfigValidator, ConfigInspector, ConfigCreator)
- `coreLinters` + `withCore()` pattern eliminating 6× duplication of the core-linter list across detection patterns
- `ValidationError.ToHealthIssue()` conversion bridging the two reporting types
- Settings key validation: soft warnings for unknown linter settings keys at config load time
- `cmd/generate-settings`: generates 88 settings structs from the golangci-lint JSON Schema (codegen infrastructure replacing hand-maintained structs)

### Added — UX & preset ergonomics

- Multi-preset support: repeated `--preset` flags merge linters/formatters with deduplication (`--preset minimal --preset security`)
- `--recommend` flag: analyzes the project and applies multiple recommended presets (implies `--detect`)
- `--detect` mode for the format preset: `--preset format --detect` auto-enables swaggo when Swagger annotations are found
- `--no-color` flag for CI/scripting output (sets `NO_COLOR=1`)
- `--json` output for the `presets` command (structured preset details)

### Added — Error handling

- `HandleError` function at the CLI boundary (replaces raw `slog.Error` calls with classified, user-friendly rendering)
- Domain message templates: 27 Wix-style error messages (What/Why/Fix/WayOut) registered with `errorfamily.New()`

### Added — CI, build & tooling

- All 21 GitHub Actions pinned to immutable commit SHAs across 4 workflow files (supply-chain security)
- `cmd/coverage-check` binary added to Nix `subPackages` and exposed as `nix run .#coverage-check`
- `vendorHash.nix` — dedicated file for Go vendor hash (cleaner diffs on dependency updates)
- CI retry logic for nix build (3 attempts) and resilient magic-nix-cache handling
- Dependabot automation (`.github/dependabot.yml`) for GitHub Actions and Go modules
- `git-cliff` config (`cliff.toml`) for changelog generation from conventional commits
- Coverage-check tool documented in README under "Development Tools"
- `pkg/audit/`, `pkg/policy/`, `pkg/client/`, `pkg/utils/` added to code-organization.md directory tree
- `docs/status/README.md`: consolidating index for historical status reports
- `docs/architecture-understanding/`: dated architecture review documenting package structure, strengths, and concerns

### Added — Tests

- Policy-enforcement tests (`fixer_enforce_test.go`, 14 tests) and audit CLI tests (`cmd_audit_test.go`, ~20 tests) for previously zero-coverage code paths
- Exit-code integration tests for Infrastructure (69) and Corruption (65)
- JSON round-trip tests for all report types (`pkg/types/json_roundtrip_test.go`)
- HTML report golden snapshot test + 8 structural invariant tests
- HTML report CSS regression tests (color golden values + cross-format consistency)
- Coverage-check integration tests for `run()` threshold logic
- Docs-integrity test cross-checking FEATURES.md preset counts against `pkg/constants/presets.go` (fails CI on drift)
- `DefaultExclusionRules` data-integrity tests (valid names, no disabled overlap, no duplicates)

### Changed

- `cmd_configure.go` split from 680 lines into 4 focused files (193/208/182/133 lines)
- `funlen` default thresholds changed from `60/40` to `200/100` (house style — dominant override across 160 sibling projects; diverges from golangci-lint upstream)
- `CoreFormatters` expanded from 3 to 4 formatters (`gci`, `goimports`, `gofumpt`, `golines`) — now matches the `house` preset's validated winning stack
- CI workflow switched from a Go version matrix to `go-version-file: go.mod`; `flake.lock` drift detection added
- README medium linter count corrected from "50+" to "48"; linter-priority tiers corrected (ineffassign/gocyclo/misspell/revive moved to High)
- Stale `//nolint:legacyerrors` directives removed (linter not configured — was producing warnings)
- golangci-lint configuration and linter constants updated
- Nix flake configuration and module dependencies updated

### Fixed

- G104 removed from `GosecSettings.Excludes` defaults — it was too broad, suppressing ALL unhandled-error findings from gosec rather than just the curated Close/Fprint* family that errcheck handles surgically
- `audit` subcommand broken on first run (no ledger exists yet): `os.IsNotExist` does not unwrap `fmt.Errorf %w` chains, so a missing ledger returned an error instead of nil. Changed to `errors.Is(err, os.ErrNotExist)`
- Coverage-check ghost file (`scripts/coverage-check.sh`) deleted — replaced by the Go `cmd/coverage-check`

### Changed — exhaustruct NeverAutoEnable reclassification

- `exhaustruct` (highest-friction linter across 160 sibling projects, 6.5 nolint ratio) moved from auto-enabled (High priority, in the `reference` preset) to a new **`NeverAutoEnableLinters`** tier: it is never recommended or auto-enabled, but it is **never stripped** if a user manually adds it. Safe default settings (14 stdlib struct excludes) and `_test.go` exclusion rules are still injected when it is manually enabled
- New **linter management tiers**: `DisabledLinters` (forcibly disabled), `NeverAutoEnableLinters` (never recommended, respected if manual), and `PragmaticNoiseLinters` (opt-out via `--pragmatic`) — three disjoint maps with data-integrity tests enforcing consistency
- `--pragmatic` now drops 4 linters (was 5): `exhaustruct` graduated from `PragmaticNoiseLinters` to `NeverAutoEnableLinters` (handled unconditionally now, not just with the flag)
- `reference` preset now 61 linters (was 62): `exhaustruct` removed; `exhaustruct` priority downgraded High → Medium
- Sidecar policy enforcer (`isToolLevelDisabled` → `isToolLevelManaged`): now exempts both `DisabledLinters` and `NeverAutoEnableLinters` from re-enable enforcement, so a manually-disabled `exhaustruct` is respected

## [0.5.0] - 2026-07-23

### Added

- `audit` subcommand to query the config-mutation ledger (`--json`, `--since`, `--linter`, `--clear`)
- Audit ledger: append-only JSONL record of every config mutation in the OS cache dir, with 90-day retention purge
- Disable-reason policy enforcement via an opt-in `.golangci-lint-auto-configure.yml` sidecar (anti-gaming: re-enables linters in `linters.disable` that lack a justification entry)
- Detection findings now aligned with the repairer's priority threshold, preventing lower-priority linters from surfacing as critical findings

### Changed

- `depguard` linter disabled repo-wide — superseded by the dedicated `library-policy` tool (AST-based banned-library governance)
- CI workflows hardened: cancel-in-progress, `paths-ignore`, `timeout-minutes`
- Auto-tag workflow gated to version files only (`flake.nix`, `package.nix`)
- Error inspection modernized for the Go json/v2 era (`errors.AsType` generic assertions)
- LF line endings enforced across the repository

### Fixed

- `repair`/`configure` no longer re-enables user-disabled linters — root cause was `updateConfigFromSets` rebuilding `linters.disable` from scratch on every run; orphaned `settings.<linter>` blocks are now pruned too
- Optional boolean report fields (`LinterInfo.Fast`, `LinterInfo.AutoFix`, `FormatterInfo.AutoFix`) omit `false` again under `encoding/json/v2` by using `omitzero` instead of `omitempty`

## [0.4.0] - 2026-07-16

### Fixed

- Formatter and linter detection now gated by redundancy and project context, avoiding spurious auto-detection

### Changed

- Categorizer helper methods extracted for `funlen` compliance

## [0.3.0] - 2026-07-16

A large release consolidating the SUPERB quality sprint, the json/v2 + structured-error migrations, the PascalCase report-types refactor, and the P0–P3 architecture/data-accuracy fixes.

### Added

- `--check` flag for CI integration: exit 0 if config is optimal, exit 1 if changes are needed
- `--diff` flag to preview config changes before applying
- `--quiet` flag for CI output suppression (errors only)
- `--json-errors` flag for structured JSON error output (canonical snake_case schema via `errorfamily.JSON()`)
- `presets` command to list all available presets
- `reference` preset (60+ critical and high priority linters)
- `format` preset (core formatters + essential linters)
- Version-gated deprecation system (`LinterMinVersions`) for linters requiring specific golangci-lint versions
- `output.formats: {}` initialization in default config to prevent nil map issues
- swaggo formatter auto-detection (6 annotation patterns)
- Benchmarking suite for analyzer and fixer performance testing
- `pkg/version` package with `runtime/debug.ReadBuildInfo()` fallback
- Auto-tag workflow for automated releases on merge to master
- Multiple golangci-lint binary detection with version warnings
- Integration tests verifying PascalCase JSON output for `analyze` and `report` commands
- Serialization tests for PascalCase report types and kebab-case config types
- Fuzz tests for config merger (`FuzzMergeConfigInto`, `FuzzMergeIdempotent`) and property tests for Set algebra
- `Config.Clone()` deep-copy method replacing JSON marshal/unmarshal hack
- `configChangeRecorder` closure-based mutation counting for fixer normalization
- Typed linter/formatter settings structs with `SettingsConverter` interface
- Semantic BSD sysexits exit codes via go-error-family (Rejection/Conflict/Corruption/Infrastructure/Transient)
- Sentinel error classification registry (`pkg/errors/classification.go`)
- `DisabledLinters` as `map[LinterName]string` (linter name → disable reason)
- P0–P3 architecture & data-accuracy fixes: added `clickhouselint`, moved `exportloopref` to deprecated, replaced hardcoded version whitelist, typed settings, recorder pattern

### Changed

- **BREAKING:** `analyze --format json` and `report --format json` now emit **PascalCase** JSON keys (e.g. `ConfigPath`, `EnabledLinters`) instead of snake_case/camelCase
- Struct tag case policy enforced by tagliatelle: report types use PascalCase (tag-free), config types use kebab-case (round-trip `.golangci.yml` schema)
- Config types extracted from `pkg/types/types.go` into `pkg/types/config_types.go` for precise tagliatelle enforcement
- **BREAKING:** All `fmt.Errorf` calls migrated to `go-error-family` structured errors (`errorfamily.Wrap*` constructors)
- **BREAKING:** `encoding/json` v1 migrated to `encoding/json/v2` (`GOEXPERIMENT=jsonv2` required); wire-format decoupling structs added to match golangci-lint's JSON output
- `cli.Version` is now self-initializing from `version.Get().Short()` (single source of truth)
- Test runner uses `go run github.com/onsi/ginkgo/v2/ginkgo` to ensure version matches go.mod
- `charmbracelet/fang` migrated from v1 to `charm.land/fang/v2`
- `showDiff` refactored from package-level variable to threaded parameter
- `--json-errors` output switched to `errorfamily.JSON()` canonical snake_case schema

### Fixed

- go-finding panics on `FixStrategyDirect` and invalid tags replaced with proper error returns
- Docker build now injects version ldflags (previously showed `dev`)
- Eliminated Ginkgo CLI/library version mismatch warning
- Eliminated version split brain (3 sources of truth reduced to 1)
- go-finding API compatibility: `Merge` → `Combine`
- Registered 10 previously-unclassified sentinel errors with the error family system
- JSON report file permission hardened from `0o644` (world-readable) to `0o600`
- Cleared all 34 golangci-lint violations

### Removed

- `main.version` global variable (replaced by `pkg/version` package)
- `cli.VersionInfo` global variable (unused)
- `noinlineerr` linter disabled (conflicts with code formatters)
- `justfile` (superseded by the existing `flake.nix`)

## [0.2.0] - 2026-06-03

### Added

- Comprehensive default linter settings injection (depguard, ireturn, gocritic, exhaustruct, revive, varnamelen, gomoddirectives, cyclop)
- Default formatter settings (golines max-len: 120)
- Default exclusion paths for `_templ.go` and `vendor/`
- Default test exclusion rules (6 linters for `_test.go` files)
- gogenfilter/v3 integration for dynamic auto-generated file detection (templ, protobuf, wire, moq, mockgen, stringer, sqlc, oapi-codegen)
- HTML and JSON report generation tests
- `gitleaks` allowlist support
- `FEATURES.md` and `TODO_LIST.md` project tracking
- Pre-commit hook installation command
- Status report documentation system

### Changed

- Error types refactored from type aliases to distinct structs for `errors.As` discrimination
- `updateExclusionRules` simplified from O(n\*m) to O(n+m) using set-based lookup
- Nix flake modernized with fileset-based source filtering
- Dependency management files added for better reproducibility

### Fixed

- exhaustruct, gci, gocritic, and golines lint violations resolved
- Nix build uses shortRev for readable store paths
- All semantic code clones eliminated at threshold 45+

### Removed

- 3 dead backward-compat validation functions from `pkg/types/validation.go`
- Redundant `newFixCounts()` constructor (Go zero-init is sufficient)

## [0.1.0] - 2026-01-01

### Added

- CLI with 7 subcommands: configure, analyze, validate, report, migrate, install-hook, completion
- Linter priority system with 119 linters across 4 tiers (Critical, High, Medium, Optional)
- Project type detection (CLI, Library, Web, API, Monorepo)
- v1 to v2 config migration (merged from golangci-config-migrator)
- HTML/JSON/SARIF report generation
- go-finding integration for unified static analysis model
- Nix flake build system
- BDD test suite with Ginkgo/Gomega
- Pre-commit hook support
- Auto-merge for multiple config files
- Deprecated linter auto-replacement (e.g., `wsl` → `wsl_v5`)
- MIT license
