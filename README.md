# golangci-lint-auto-configure

**Automatically configure, optimize, and maintain golangci-lint configurations for Go projects with smart linter recommendations, deprecation handling, and auto-fixing.**

[![CI](https://github.com/LarsArtmann/golangci-lint-auto-configure/actions/workflows/ci.yml/badge.svg)](https://github.com/LarsArtmann/golangci-lint-auto-configure/actions/workflows/ci.yml)
[![Go Version](https://img.shields.io/badge/Go-1.27+-00ADD8?logo=go)](https://go.dev/)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

## Purpose

This tool automatically configures golangci-lint for Go projects by:

- **Analyzing** existing golangci-lint configurations
- **Detecting** missing linters with smart categorization
- **Recommending** optimal linter settings based on project type
- **Auto-fixing** configuration issues
- **Automatically replacing deprecated linters** with their recommended successors
- **Generating** configuration templates

## Installation

### Quick Start with Nix (Recommended)

1. [Install Nix](https://nixos.org/download.html)
2. Enable Flakes: `mkdir -p ~/.config/nix && echo 'experimental-features = nix-command flakes' >> ~/.config/nix/nix.conf`
3. Clone this repo
4. Run `nix develop` — you're ready to go

All tools (Go 1.27, ginkgo, golangci-lint, templ) are provided automatically. No SSH keys needed — all flake inputs are fetched over https.

```bash
nix build                            # Build the CLI binary
./result/bin/golangci-lint-auto-configure --version
nix run . -- analyze                 # Run directly

# Zero-clone: run straight from GitHub
nix run github:LarsArtmann/golangci-lint-auto-configure -- analyze
```

### Install without Nix

```bash
# Install the latest version (Go 1.27+ required; encoding/json/v2 is
# non-experimental there, so no GOEXPERIMENT is needed)
go install github.com/larsartmann/golangci-lint-auto-configure/cmd/golangci-lint-auto-configure@latest

# Or build from source
git clone https://github.com/larsartmann/golangci-lint-auto-configure
cd golangci-lint-auto-configure
go build -o /usr/local/bin/golangci-lint-auto-configure ./cmd/golangci-lint-auto-configure
```

### Container Image

Every release publishes a multi-arch (amd64 + arm64) image to GHCR:

```bash
docker pull ghcr.io/larsartmann/golangci-lint-auto-configure:v0.11.0
```

### Verifying Release Artifacts

All release artifacts are signed with [cosign](https://github.com/sigstore/cosign) keyless signing (Sigstore, identity = this repo's `release.yml` workflow). SBOMs (CycloneDX) are published per archive as `*.sbom.json`.

To verify a downloaded artifact:

```bash
gh release download v0.11.0 -p "checksums.txt*" -p "*Linux_x86_64.tar.gz*" --dir /tmp/verify
cd /tmp/verify

# 1. Checksums
sha256sum --ignore-missing -c checksums.txt

# 2. Keyless signature (no keys to configure; verifies the GitHub Actions identity)
cosign verify-blob \
  --signature checksums.txt.sig \
  --certificate checksums.txt.pem \
  --certificate-identity-regexp "https://github.com/LarsArtmann/golangci-lint-auto-configure/[.]github/workflows/release[.]yml@refs/tags/v.*" \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com \
  checksums.txt
# → Verified OK
```

## Requirements

### With Nix (Recommended)

- **Nix** with Flakes enabled — all other tools are provided automatically

### Without Nix

- **Go**: 1.27+
- **golangci-lint**: v2.12.0+ minimum (v2.16.0+ recommended; tool refuses configs it cannot keep loadable)
- **Git**: Must run inside a git repository (for version control)
- **ginkgo**: For running tests (`go install github.com/onsi/ginkgo/v2/ginkgo@latest`)
- **templ**: For report template generation (`go install github.com/a-h/templ/cmd/templ@latest`)

### Go Version Handling (`run.go`)

golangci-lint **refuses to load** any config whose `run.go` targets a Go
version newer than the one the golangci-lint binary was built with
(`the Go language version used to build golangci-lint is lower than the
targeted Go version`). This tool keeps `run.go` loadable in all three
directions:

1. **Patch-free form.** `run.go` is always written as major.minor (`1.27`,
   never `1.27.1`) — patch releases do not change language semantics, and
   patch-pinning caused a config rewrite on every toolchain bump.
2. **Capped at the binary's build Go.** If your local Go is newer than the
   one golangci-lint was built with, `run.go` is capped at the binary's
   version with a warning recommending a golangci-lint upgrade.
3. **Rescue of already-broken configs.** If the config already contains an
   unloadable `run.go` (newer than the binary), `configure` repairs it
   _before_ analysis — otherwise golangci-lint would refuse the config and
   no other fix could run. The repair is recorded in the audit ledger as
   `rescued-run-go`. Read-only modes (`--check`, `--dry-run`) never touch
   the file; they fail with a classified, actionable error instead:

```console
$ golangci-lint-auto-configure configure --check
❌ golangci-lint refuses to load the config: the targeted Go version (run.go or the go.mod directive) is newer than the binary.
   → Run 'golangci-lint-auto-configure configure --config <config-path>' to auto-repair an overspecified run.go (audited as rescued-run-go), or upgrade golangci-lint to a build made with the newer Go (v2.13.2+ is built with Go 1.27). A too-new go.mod can only be fixed by upgrading golangci-lint.
```

Every command that hits this classified error (analyze, report, validate) renders
the same repair affordance. `analyze --verbose` also prints a Go-versions doctor
line (`local goX` vs the golangci-lint build Go) so the mismatch is visible
before it becomes a load failure.

When the project's `go.mod` `go` directive is newer than the golangci-lint
build Go, every mode warns that packages may not analyze — the directive is
never rewritten; the fix is upgrading golangci-lint.

The minimum supported golangci-lint (v2.12.0) is coupled to the oldest
settings key the tool injects (`goconst.ignore-tests`, added in v2.12.0);
older binaries get a clear refusal instead of a config they cannot load.
CI verifies this contract across five pinned golangci-lint versions via the
e2e pin matrix (`scripts/e2e-pin-matrix.sh`).

## Usage

### Analyze Your Configuration

See what linters you're missing:

```bash
# Analyze current directory
golangci-lint-auto-configure analyze

# Analyze specific config
golangci-lint-auto-configure analyze --config .golangci.yml

# Verbose output with debug logs
golangci-lint-auto-configure analyze --verbose
```

**Output Example:**

```text
INFO Analyzing configuration: .golangci.yml

━━ golangci-lint Configuration ━━

  Config: .golangci.yml

✓ All recommended linters are already enabled
━━ Summary ━━

  Critical:        CRITICAL  0
  High Priority:   HIGH      0
  Medium Priority: MEDIUM    0
  Optional:        OPTIONAL  0
  Enabled:         ✓ 109
  Disabled:        ✗ 5
```

When issues are found, the summary shows disabled linters grouped by priority with explanations.
(Actual output includes color coding via lipgloss.)

### SARIF Output (GitHub Code Scanning)

Generate [SARIF](https://sarifweb.azurewebsites.net/) output for GitHub Code Scanning, Azure DevOps, or any SARIF-compatible tool:

```bash
# Analyze and output SARIF
golangci-lint-auto-configure analyze --format sarif

# Generate SARIF report file
golangci-lint-auto-configure report --format sarif --output results.sarif

# Validate and output SARIF
golangci-lint-auto-configure validate --format sarif

# Unified finding JSON (go-finding format)
golangci-lint-auto-configure analyze --format finding
```

**GitHub Actions integration:**

```yaml
- name: Run analysis
  run: golangci-lint-auto-configure analyze --format sarif > results.sarif

- name: Upload to GitHub Code Scanning
  uses: github/codeql-action/upload-sarif@v3
  with:
    sarif_file: results.sarif
```

### Auto-Configure Your Project

Automatically enable recommended linters:

```bash
# Dry-run to see what would change
golangci-lint-auto-configure configure --dry-run

# Apply changes
golangci-lint-auto-configure configure

# Configure with specific priority level
golangci-lint-auto-configure configure --priority critical   # Security only
golangci-lint-auto-configure configure --priority high       # Recommended (default)
golangci-lint-auto-configure configure --priority medium     # Include style linters
golangci-lint-auto-configure configure --priority optional   # All linters

# Use a preset linter set
golangci-lint-auto-configure configure --preset minimal      # Essential only
golangci-lint-auto-configure configure --preset standard     # Balanced (default behavior)
golangci-lint-auto-configure configure --preset strict       # Maximum coverage
golangci-lint-auto-configure configure --preset reference    # All critical + high linters
golangci-lint-auto-configure configure --preset format       # Core formatters + essential linters

# Auto-detect project type and apply appropriate preset
golangci-lint-auto-configure configure --detect

# CI check mode — exit 1 if changes needed, 0 if optimal
golangci-lint-auto-configure configure --check

# Preview config changes as a diff before applying
golangci-lint-auto-configure configure --diff

# Combine flags
golangci-lint-auto-configure configure --check --diff        # CI diff preview
golangci-lint-auto-configure configure --dry-run --diff      # Preview without saving

# Overwrite stale linter/formatter settings with curated defaults
golangci-lint-auto-configure configure --force-settings
```

> **Note:** When combining `--check` with `--diff`, the tool temporarily applies changes to compute the diff, then restores the original config before exiting. The file on disk is never modified.

**Automatic Deprecation Handling:**
The tool automatically detects and replaces deprecated linters with their recommended successors:

- `wsl` → `wsl_v5` (original wsl is deprecated since golangci-lint v2.2.0)
- `gomodguard` → `gomodguard_v2` (requires golangci-lint v2.12.0+)
- `exhaustruct` → `exhaustruct_v5` (requires golangci-lint v2.13.0+)

**Safety Features:**

- **Git-based version control** - Requires running in a git repository
- Git provides full history and rollback capabilities
- Idempotent - safe to run multiple times

### Audit Trail

Every config change is recorded in an append-only audit ledger at
`~/.cache/golangci-lint-auto-configure/audit.jsonl` (outside the git tree,
tamper-resistant across branch switches). Review what automated runs changed:

```bash
# Show recent config changes in a table
golangci-lint-auto-configure audit

# Filter by linter or time
golangci-lint-auto-configure audit --linter mnd --since 7d

# JSON output for scripts
golangci-lint-auto-configure audit --json

# Clear the ledger
golangci-lint-auto-configure audit --clear
```

Entries older than 90 days are automatically purged. Disable the ledger with
`--no-audit` or `GOLANGCI_LINT_AUTO_CONFIGURE_NO_AUDIT=1`.

### Disable-Reason Enforcement (Anti-Gaming)

> **Note:** This feature has **0 adoption** across 160 audited sibling projects and is
> no longer actively promoted. It remains fully functional (backward compatible).
> For friction reduction, the preferred mechanism is `--pragmatic` (drops the 4
> highest-noise linters from the enable set). See `ROADMAP.md` for details.

To prevent AI agents from silently disabling linters to claim "0 findings,"
create a `.golangci-lint-auto-configure.yml` sidecar file next to your
`.golangci.yml`. When this file exists, the tool enforces that every linter in
`linters.disable` has a justification entry — unjustified disables are
re-enabled automatically.

```yaml
# .golangci-lint-auto-configure.yml
disabled:
  mnd:
    reason: "false-positives in file permissions like 0o644 and display widths"
    category: false-positives
  varnamelen:
    reason: "idiomatic short names like tc, r, wg, mu are standard Go"
    category: convention
```

Categories: `false-positives`, `superseded`, `convention`, `performance`, `other`.

Without a sidecar file, all disables are respected (backward compatible). Commit
the sidecar to git so the team shares a baseline — agents must add entries to
justify new disables, which is visible in code review.

#### Prevent Re-Adding Removed Linters (`never-enable`)

In golangci-lint v2, removing a linter from `linters.enable` is the documented
way to disable it. The `configure` command may re-add linters it recommends,
creating a regression loop (remove -> tool re-adds -> remove again). The
`never-enable` section in the sidecar is the durable, cross-machine signal that
a linter must never be added to `enable`:

```yaml
# .golangci-lint-auto-configure.yml
never-enable:
  godoclint:
    reason: "incompatible with templ components"
    category: convention
  ireturn:
    reason: "interface returns are idiomatic in this codebase"
    category: convention
```

Linters in `never-enable` are skipped during both recommendation (never added to
`enable`) and anti-gaming enforcement (never force-re-enabled even when
unjustified in `disabled`). This takes priority over all other mechanisms.

The tool also detects regression loops **automatically** via the audit ledger:
if a linter was auto-enabled in a past run and then removed, it is skipped on
the next run (with a warning) and the tool prints a ready-to-paste
`never-enable` entry for the sidecar — nothing is written automatically, so
the CLI stays scriptable. The `never-enable` section makes the suppression
permanent and works across machines and CI (the audit ledger is local and
purged after 90 days). A manual re-enable in `.golangci.yml` always wins over
the automatic suppression.

### Validate Configuration

Check if your config is valid:

```bash
golangci-lint-auto-configure validate --config .golangci.yml
```

### Generate Reports

Create JSON reports for CI/CD:

```bash
golangci-lint-auto-configure report --output analysis.json --format json
```

## Example Workflows

### New Project Setup

```bash
# 1. Analyze what's missing
golangci-lint-auto-configure analyze

# 2. Apply recommendations
golangci-lint-auto-configure configure --priority high

# 3. Verify with golangci-lint
golangci-lint run ./...
```

### Using Example Configurations

```bash
# Copy an example config
cp examples/web-project.golangci.yml .golangci.yml

# Customize if needed
vim .golangci.yml

# Run the tool to optimize
golangci-lint-auto-configure configure --dry-run
golangci-lint-auto-configure configure
```

### CI/CD Integration

```yaml
# .github/workflows/lint.yml
name: Lint

on: [push, pull_request]

jobs:
  lint:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-go@v5
        with:
          go-version-file: go.mod
      - name: Install golangci-lint-auto-configure
        run: go install github.com/larsartmann/golangci-lint-auto-configure/cmd/golangci-lint-auto-configure@latest
      - name: Check config is optimal
        run: golangci-lint-auto-configure configure --check
      - name: Run linters
        run: golangci-lint run ./...
```

## Exit Codes

The CLI uses BSD `sysexits.h` exit codes for CI/CD integration, powered by [go-error-family](https://github.com/larsartmann/go-error-family).

| Code | Constant         | Meaning        | When                                                                          |
| ---- | ---------------- | -------------- | ----------------------------------------------------------------------------- |
| 0    | `EX_OK`          | Success        | Command completed successfully                                                |
| 1    | —                | User error     | Bad input, missing config, invalid version, `--check` detected needed changes |
| 65   | `EX_DATAERR`     | Corruption     | Unparseable golangci-lint output (broken installation)                        |
| 69   | `EX_UNAVAILABLE` | Infrastructure | golangci-lint binary not found in PATH                                        |
| 75   | `EX_TEMPFAIL`    | Transient      | Temporary failure (retry in CI)                                               |

CI pipelines can branch on these codes:

```bash
golangci-lint-auto-configure configure --check
exit_code=$?
case $exit_code in
  0)  echo "Config is optimal" ;;
  1)  echo "Changes needed or user error" ;;
  65) echo "Corrupted golangci-lint installation" ;;
  69) echo "golangci-lint not installed" ;;
  75) echo "Transient failure, retry" ;;
esac
```

## Optional Telemetry

Tracing is **off by default** — a normal run makes zero network calls. Enable it explicitly when you want to observe runs in an OpenTelemetry backend:

```bash
# One-off run with tracing
golangci-lint-auto-configure configure --otel

# Or via environment (e.g. in CI)
export GOLANGCI_LINT_AUTO_CONFIGURE_OTEL=1
export OTEL_EXPORTER_OTLP_ENDPOINT=http://localhost:4318
golangci-lint-auto-configure configure --check
```

- `--otel` or `GOLANGCI_LINT_AUTO_CONFIGURE_OTEL=1` turns on tracing; export uses OTLP over HTTP.
- The endpoint, headers, and timeouts come from the standard `OTEL_EXPORTER_OTLP_*` environment variables, so any OTLP collector works (Jaeger, Grafana Alloy, Honeycomb, ...).
- Each run emits a root span (`cli.<command>`) plus engine spans (`fix-config`, `migrate`) carrying attributes like `config.path`, `dry_run`, `priority`, and `changes.total`; failures are stamped with the error family and code.
- Best-effort by design: an unreachable collector logs a warning and the run continues; the final flush is bounded to 5 seconds so tracing can never hang a CI job.

Embedded as a library? The reusable packages import the OpenTelemetry API only — you get noop tracers unless your host registers a provider, so embedding never leaks traces. For mutation auditing, `pkg/client`'s `Options.Recorder` accepts an audit recorder (`audit.OpenRunLedger` or your own sink).

## Commands

| Command        | Description                                    |
| -------------- | ---------------------------------------------- |
| `configure`    | Auto-configure golangci-lint (default command) |
| `analyze`      | Analyze configuration and show recommendations |
| `validate`     | Validate existing configuration                |
| `report`       | Generate JSON/HTML/SARIF report                |
| `audit`        | Show the audit trail of config changes         |
| `presets`      | List all available configuration presets       |
| `migrate`      | Migrate configuration from v1 to v2 schema     |
| `install-hook` | Install pre-commit hook for git                |
| `completion`   | Generate shell completion script               |

## Flags

| Flag                  | Description                                                                                                                             |
| --------------------- | --------------------------------------------------------------------------------------------------------------------------------------- |
| `-c, --config`        | Path to golangci-lint config file                                                                                                       |
| `-d, --dry-run`       | Show what would be done without making changes                                                                                          |
| `--check`             | CI mode: exit 1 if changes needed, 0 if optimal                                                                                         |
| `--diff`              | Show diff of config changes before applying                                                                                             |
| `--priority`          | Minimum priority level (critical, high, medium, optional)                                                                               |
| `--preset`            | Use a preset (minimal, standard, strict, security, performance, reference, format, house); can be repeated                              |
| `--detect`            | Auto-detect project type and select appropriate preset                                                                                  |
| `-v, --verbose`       | Enable verbose output                                                                                                                   |
| `--format`            | Output format (html, json, sarif, finding)                                                                                              |
| `--output`            | Output path for report file                                                                                                             |
| `--no-auto-merge`     | Disable automatic merging of multiple config files                                                                                      |
| `--no-audit`          | Skip writing to the audit ledger                                                                                                        |
| `--force-settings`    | Overwrite existing linter/formatter settings with curated defaults                                                                      |
| `--show-merged-rules` | Log every default exclusion rule merged into an existing rule (RuleKey + added linters); merges are always recorded in the audit ledger |
| `--pragmatic`         | Drop the 4 highest-noise linters (gochecknoglobals, wrapcheck, ireturn, funlen)                                                         |
| `--recommend`         | Analyze project and recommend multiple presets (implies `--detect`)                                                                     |
| `--quiet`             | Suppress all output except errors (useful for CI)                                                                                       |
| `--json-errors`       | Output errors as JSON to stderr for programmatic consumption                                                                            |
| `--no-color`          | Disable colored output (also honored via NO_COLOR env var)                                                                              |

## Project-Specific Examples

The `examples/` directory contains optimized configurations for different project types:

- **minimal.golangci.yml** - Small projects, fast linting
- **standard.golangci.yml** - Most projects, balanced coverage
- **web-project.golangci.yml** - HTTP servers, REST APIs
- **cli-project.golangci.yml** - Command-line tools
- **library.golangci.yml** - Reusable packages, SDKs

## Linter Priorities

The tool classifies 100+ linters into four priority levels. Below is a curated
highlight of the most important ones. Run `golangci-lint-auto-configure analyze`
to see the full classification for your project.

### Critical (Always Enable)

Security and correctness linters that should never be disabled:

- `gosec` - Security vulnerability scanning
- `errcheck` - Unchecked error detection
- `staticcheck` - Advanced static analysis
- `govet` - Go vet suspicious constructs
- `musttag` - Enforces struct tags for JSON/XML/YAML marshaling
- `noctx` - Detects functions that don't use context
- `sloglint` - Structured logging best practices

<details><summary>All 11 Critical linters</summary>

`loggercheck`, `gosec`, `errcheck`, `staticcheck`, `govet`, `errchkjson`, `musttag`, `sloglint`, `nilerr`, `noctx`, `paralleltest`

</details>

### High Value (Recommended)

Quality and maintainability linters:

- `errorlint` - Error handling patterns
- `exhaustive` - Enum exhaustiveness checks
- `wrapcheck` - Error wrapping validation
- `ineffassign` - Detects unused assignments
- `forcetypeassert` - Detects forced type assertions
- `revive` - Fast, configurable, extensible linter
- `misspell` - Typos detection
- `gocyclo` - Cyclomatic complexity

<details><summary>All 50+ High value linters</summary>

`wrapcheck`, `errorlint`, `prealloc`, `unconvert`, `ineffassign`, `gocyclo`, `funlen`, `cyclop`, `gocognit`, `maintidx`, `exhaustive`, `goconst`, `misspell`, `revive`, `nolintlint`, `forcetypeassert`, `gocritic`, `unused`, `bodyclose`, `contextcheck`, `dupl`, `durationcheck`, `errname`, `gochecknoglobals`, `gochecknoinits`, `gosmopolitan`, `interfacebloat`, `nestif`, `nilnil`, `nakedret`, `predeclared`, `reassign`, `rowserrcheck`, `spancheck`, `sqlclosecheck`, `testifylint`, `thelper`, `unparam`, `wastedassign`, `copyloopvar`, `ginkgolinter`, `gochecksumtype`, `intrange`, `mirror`, `perfsprint`, `protogetter`, `usetesting`, `recvcheck`, `nilnesserr`, `zerologlint`

</details>

### Medium Value (Optional)

Style and consistency linters:

- `varnamelen` - Variable name length rules
- `tagliatelle` - Struct tag style enforcement
- `mnd` - Magic number detector
- `usestdlibvars` - Detects stdlib variable usage
- `nonamedreturns` - Enforces named returns policy

<details><summary>All 51 Medium value linters</summary>

`dupword`, `godot`, `godox`, `goheader`, `varnamelen`, `whitespace`, `wsl_v5`, `grouper`, `dogsled`, `makezero`, `asciicheck`, `bidichk`, `containedctx`, `decorder`, `forbidigo`, `godoclint`, `gomoddirectives`, `gomodguard`, `gomodguard_v2`, `ireturn`, `lll`, `mnd`, `nlreturn`, `nonamedreturns`, `promlinter`, `tagliatelle`, `testpackage`, `tparallel`, `unqueryvet`, `usestdlibvars`, `asasalint`, `canonicalheader`, `err113`, `exptostd`, `fatcontext`, `gocheckcompilerdirectives`, `goprintffuncname`, `iface`, `inamedparam`, `iotamixing`, `modernize`, `nosprintfhostport`, `tagalign`, `testableexamples`, `importas`, `arangolint`, `embeddedstructfieldcheck`, `clickhouselint`, `depguard`, `exhaustruct_v5`, `gohumanize`

</details>

## Exclusion Patterns

golangci-lint v2 uses [RE2 regex](https://github.com/google/re2/wiki/Syntax) for exclusion paths. The tool automatically injects these defaults into your config:

**Linter exclusion paths:**

```yaml
linters:
  exclusions:
    paths:
      - '_templ\.go$' # Templ generated files
      - '\.gen\.go$' # Generic generated files
      - "vendor/" # Vendored dependencies
```

**Formatter exclusion paths:**

```yaml
formatters:
  exclusions:
    paths:
      - '_templ\.go$' # Templ generated files
```

**Common RE2 patterns:**

| Pattern             | Matches                                   |
| ------------------- | ----------------------------------------- |
| `_test\.go`         | All test files                            |
| `_templ\.go$`       | Templ generated files (end of filename)   |
| `\.gen\.go$`        | Generic generated files (end of filename) |
| `\.pb\.go$`         | Protobuf generated files                  |
| `vendor/`           | Vendored dependencies (prefix match)      |
| `^(cmd\|internal)/` | Files in cmd/ or internal/ directories    |
| `.*_string\.go$`    | Stringer generated files                  |

Note: Unlike standard regex, RE2 anchors like `$` are literal — the pattern is matched against the full file path. Unanchored patterns (like `vendor/`) match any path containing that substring.

## Testing

```bash
# Run all tests with race detection (parallel, ~50s)
ginkgo -r -p -race --skip-package=cmd/ ./pkg/... ./internal/... ./cmd/...

# Serial equivalent (~2.5 min)
go test -race ./pkg/... ./internal/...

# Run with verbose output
ginkgo -v ./...

# Generate and view HTML coverage report
go test -coverprofile=coverage.out ./pkg/... ./internal/... && go tool cover -html=coverage.out

# Check test coverage summary
go test -cover ./pkg/... ./internal/...
```

## Development Tools

### Coverage Threshold Gate

The `cmd/coverage-check` binary enforces a minimum test coverage threshold in CI:

```bash
# Fail if total coverage drops below 65%
go run ./cmd/coverage-check -min=65 -profile=coverage.out

# Also available via Nix
nix run .#coverage-check -- -min=65 -profile=coverage.out
```

This replaces the previous bash script with a portable Go program that has
BDD-tested parsing logic.

## CI/CD

The repository runs these GitHub Actions workflows:

| Workflow             | Trigger                | What it gates                                                                                                                                                                                                                                                                                                                 |
| -------------------- | ---------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `ci.yml`             | push/PR (non-markdown) | Nix flake check, govulncheck, **schema-compat gate** (every injected default verified against live golangci-lint), **e2e pin matrix** (v2.10.1/v2.12.0/v2.13.2/v2.14.0/v2.15.0/v2.16.0 — see below), **dogfood gate** (`configure --check` on the repo's own config), golangci-lint, test + build with `-race`, coverage ≥65% |
| `release.yml`        | `v*` tags              | GoReleaser: binaries, archives, deb/rpm/apk, cosign keyless signing, SBOMs, GHCR multi-arch image                                                                                                                                                                                                                             |
| `markdown-lint.yml`  | markdown changes       | markdownlint-cli2 over docs (excludes status reports, archive, CHANGELOG)                                                                                                                                                                                                                                                     |
| `ci-watchdog.yml`    | weekly cron            | Asserts `ci.yml` is active and the last master run is green; opens an issue on drift                                                                                                                                                                                                                                          |
| `backfill-image.yml` | manual dispatch        | Rebuilds + pushes the GHCR image for any already-released tag whose docker stage failed                                                                                                                                                                                                                                       |

**E2E pin matrix.** CI runs `scripts/e2e-pin-matrix.sh` against six pinned
golangci-lint versions (v2.10.1 pre-minimum, v2.12.0 minimum, v2.13.2,
v2.14.0, v2.15.0, v2.16.0). Cells below the supported minimum (v2.12.0) must get
a classified `version.too_old` refusal — never a written config that
golangci-lint cannot load. Cells at or above the minimum prove the full
contract: patch-form `run.go` is normalized and capped at the binary's build
Go version, every injected default passes that pinned binary's
`config verify`, and a second `configure --check` is a no-op. This matrix is
what keeps `MinGolangCILintVersion` honest: it is coupled to the oldest
auto-injected settings key, so a new curated default that needs a newer
golangci-lint must bump the minimum in the same change.

Branch protection: the `master` ruleset blocks history rewrites and deletions; a `v*` tag ruleset makes release tags immutable once pushed.

## Building from Source

```bash
# Clone and build
git clone https://github.com/larsartmann/golangci-lint-auto-configure
cd golangci-lint-auto-configure
go build -o bin/golangci-lint-auto-configure ./cmd/golangci-lint-auto-configure

# Run locally
./bin/golangci-lint-auto-configure --help
```

## Contributing

1. Fork the repository
2. Create a feature branch (`git switch -c feature/amazing-feature`)
3. Make your changes and add tests
4. Ensure all tests pass (`go test -race ./pkg/... ./internal/...`)
5. Run linters (`golangci-lint run --config=.golangci.yml --timeout=5m`)
6. Submit a pull request

## License

MIT License - see LICENSE file for details

## Related Projects

- [golangci-lint](https://github.com/golangci/golangci-lint) - The Go linters aggregator
- [go-finding](https://github.com/LarsArtmann/go-finding) - Unified finding model and SARIF output for static analysis tools
