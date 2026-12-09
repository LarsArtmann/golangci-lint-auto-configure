# encoding/json/v2 Migration

The codebase uses `encoding/json/v2` + `encoding/json/jsontext` (experimental stdlib in Go 1.26, **graduated to non-experimental in Go 1.27**). This document covers the behavioral changes, the historical `GOEXPERIMENT=jsonv2` requirement, and the wire-format decoupling pattern.

## GOEXPERIMENT=jsonv2

`encoding/json/v2` was behind the `GOEXPERIMENT=jsonv2` experiment flag in Go 1.26. Without it, any import of `encoding/json/v2` or `encoding/json/jsontext` failed at compile time:

```text
build constraints exclude all Go files in encoding/json/v2
```

**Go 1.27 status:** json/v2 ships enabled by default; the flag is accepted but inert. The repo requires Go 1.27 (go.mod directive), so builds work with or without `GOEXPERIMENT=jsonv2`. The env settings below are retained for belt-and-braces consistency across the flake and CI.

### Where it's configured

| Location                       | How                                                                         |
| ------------------------------ | --------------------------------------------------------------------------- |
| **flake.nix** package build    | `env.GOEXPERIMENT = "jsonv2"`                                               |
| **flake.nix** devShell         | `env.GOEXPERIMENT = "jsonv2"`                                               |
| **flake.nix** CI shell         | `GOEXPERIMENT = "jsonv2"`                                                   |
| **GitHub Actions ci.yml**      | `env: GOEXPERIMENT: jsonv2` on `test-and-build`, `lint`, `govulncheck` jobs |
| **GitHub Actions release.yml** | `env: GOEXPERIMENT: jsonv2` on `release` job                                |

When running `go` commands directly outside `nix develop`, export it manually:

```bash
export GOEXPERIMENT=jsonv2
```

## Behavioral Changes from v1 → v2

### Case-sensitive field matching

json/v1 matched struct fields **case-insensitively** by default. json/v2 is **case-sensitive** — if a JSON key is `"name"` but the struct field is `Name` with no tag, json/v2 will NOT match it.

**Impact:** All JSON tags must exactly match the wire format. This is why we added wire-format decoupling structs (see below).

### nil slices marshal as `[]`, not `null`

```go
// v1: []byte(nil) → null
// v2: []byte(nil) → []
```

json/v2 marshals nil slices as `[]` instead of `null`. This is generally safer for JSON API consumers, but is a behavioral change to be aware of.

### `omitempty` no longer omits `false` bools or `0` numbers

This is the **most common source of json/v2 test failures.** json/v1 treated `false` (bool) and `0` (number) as "empty" for `omitempty`. json/v2 does NOT — under v2, `omitempty` only omits: nil pointers/interfaces, and empty slices/maps/arrays/strings.

To omit a zero-valued bool or number under json/v2, use `omitzero` instead:

```go
// skip-validate: illustrative template snippet, not a compilable unit
// v1: false was omitted (worked)
Fast bool `json:",omitempty"`

// v2: false is NOT omitted by omitempty — use omitzero to restore v1 behavior
Fast bool `json:",omitzero"`
```

`omitzero` omits any field equal to its Go type's zero value (`false`, `0`, `""`, nil, empty slices). Report-type bool fields in `pkg/types/types.go` (`LinterInfo.Fast`, `LinterInfo.AutoFix`, `FormatterInfo.AutoFix`) and wire-format structs in `pkg/linter/analyzer.go` use `omitzero` for this reason. Config YAML types (`config_types.go`, `migration/config_types.go`) are unaffected — they use `go.yaml.in/yaml/v3`, where `omitempty` still omits false bools.

### `[]byte` marshals as base64

json/v2 marshals `[]byte` as base64-encoded strings (same as v1, but v2 does NOT allow `null` for `[]byte` fields during unmarshal).

### Marshal/Unmarshal API changes

json/v2's `Marshal` and `Unmarshal` accept functional options instead of separate function variants:

```go
// v1
data, _ := json.MarshalIndent(v, "", "  ")

// v2
data, _ := json.Marshal(v, jsontext.WithIndentPrefix(""), jsontext.WithIndent("  "))
```

### No `json.Encoder` / `json.Decoder`

json/v2 uses `jsontext.Encoder` / `jsontext.Decoder` for streaming. The old `json.NewEncoder(w)` pattern becomes `jsontext.NewEncoder(w)`.

### time.Time formatting

json/v2 uses RFC 3339 with nanosecond precision by default (same as v1), but the internal representation changed. No action needed unless you rely on exact byte output.

## Wire-Format Decoupling Pattern

### The Problem

golangci-lint's JSON output uses a mix of casing conventions:

| JSON key                               | Type                                  | Source struct                               |
| -------------------------------------- | ------------------------------------- | ------------------------------------------- |
| `"Enabled"`, `"Disabled"`              | Capitalized wrapper keys              | `lintersHelp` (pkg/commands/linters.go)     |
| `"name"`, `"description"`, `"autoFix"` | lowercase field keys                  | `linterHelp` (pkg/commands/help_linters.go) |
| `"version"`, `"goVersion"`             | lowercase field keys                  | `BuildInfo` (pkg/commands/version.go)       |
| `"Issues"`, `"FromLinter"`             | Capitalized (Go field names, no tags) | `JSONResult`, `result.Issue`                |

json/v2 is case-sensitive. Our Report types (`LinterInfo`, `FormatterInfo` in `pkg/types/types.go`) are **tag-free** — they use Go field names (PascalCase) for JSON output, enforced by `json_tags_test.go`.

We cannot add lowercase tags to Report types without breaking the PascalCase policy. And we cannot parse golangci-lint's lowercase wire format without matching tags.

### The Solution

Dedicated wire-format structs in `pkg/linter/analyzer.go` that exactly match golangci-lint's output, with conversion methods to Report types:

```go
// Wire format — matches golangci-lint output exactly
type golangciLinterEntry struct {
    Name        string   `json:"name"`
    Description string   `json:"description"`
    Fast        bool     `json:"fast"`
    AutoFix     bool     `json:"autoFix"`
    Deprecated  bool     `json:"deprecated"`
    Since       string   `json:"since"`
    OriginalURL string   `json:"originalURL"`
}

// Converts wire format → Report type (tag-free PascalCase)
func (e golangciLinterEntry) toLinterInfo() types.LinterInfo { ... }
```

The flow: parse JSON into wire-format structs → convert to Report types → use throughout the application.

### Where this pattern is used

| File                            | Wire structs                                      | Converts to                               |
| ------------------------------- | ------------------------------------------------- | ----------------------------------------- |
| `pkg/linter/analyzer.go`        | `golangciLinterEntry`, `golangciFormatterEntry`   | `types.LinterInfo`, `types.FormatterInfo` |
| `pkg/config/loader.go`          | `LinterList` (with `"Enabled"`/`"Disabled"` tags) | internal processing                       |
| `pkg/finding/golangci_lint.go`  | `GolangciLintIssue` (Go field names as JSON keys) | `finding.Finding`                         |
| `pkg/linter/version_checker.go` | `golangciLintVersion` (lowercase tags)            | version comparison                        |

### External format types and tagliatelle

External format types (`LinterList`, `golangciLintOutput`, `golangciLintVersion`, `GolangciLintIssue`) are **excluded from tagliatelle** in `.golangci.yml` because their tags must match external JSON shapes, not the project's PascalCase/kebab-case policy.
