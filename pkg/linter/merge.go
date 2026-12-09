package linter

import (
	"fmt"
	"maps"
	"sort"
	"strings"

	"github.com/larsartmann/golangci-lint-auto-configure/pkg/types"
)

// ChangeKind is the closed union of config mutations a plan can contain.
type ChangeKind string

const (
	// ChangeAdd introduces a value that was absent.
	ChangeAdd ChangeKind = "add"
	// ChangeUpdate rewrites an existing value.
	ChangeUpdate ChangeKind = "update"
	// ChangeRemove drops a value.
	ChangeRemove ChangeKind = "remove"
)

// Change is one planned config mutation with a stable identity. The Key
// (Path + element) is what makes plans comparable across runs and drivers:
// lint mode reports changes, apply mode applies them, and both speak about
// the SAME objects — detect/repair drift is structurally impossible.
type Change struct {
	// Path is the config location (PathLintersEnable, "run.go",
	// "linters.settings.goconst").
	Path string
	// Element identifies the entry within the path ("goconst" for list
	// membership, "min-len" for settings keys, "" for scalar paths).
	Element string
	// Kind is the mutation kind.
	Kind ChangeKind
	// From is the observed value (nil for adds).
	From any
	// To is the desired value (nil for removes).
	To any
	// Reason explains WHY (rationale from the policy record or rule).
	Reason string
}

// Key returns the stable identity of this change: path + element.
func (c Change) Key() string {
	if c.Element == "" {
		return c.Path
	}

	return c.Path + "." + c.Element
}

// String renders the change for logs and plan output.
func (c Change) String() string {
	switch c.Kind {
	case ChangeAdd:
		return fmt.Sprintf("%s: add %s = %v", c.Key(), c.Path, c.To)
	case ChangeUpdate:
		return fmt.Sprintf("%s: update %s: %v -> %v", c.Key(), c.Path, c.From, c.To)
	case ChangeRemove:
		return fmt.Sprintf("%s: remove from %s (was %v)", c.Key(), c.Path, c.From)
	default:
		return fmt.Sprintf("%s: %s", c.Key(), c.Kind)
	}
}

// ConflictError reports a plan that contains two different outcomes for the
// same stable key — a writer bug, never a user-facing condition.
type ConflictError struct {
	Key    string
	First  Change
	Second Change
}

func (e *ConflictError) Error() string {
	return fmt.Sprintf("plan conflict on %s: %q vs %q", e.Key, e.First.String(), e.Second.String())
}

// ValidatePlan detects conflicts: two changes with the same stable key but
// different kind/outcome. A conflict is a programming error in the strategy
// table, surfaced as a classified rejection.
func ValidatePlan(changes []Change) error {
	seen := make(map[string]Change, len(changes))

	for _, change := range changes {
		previous, exists := seen[change.Key()]
		if !exists {
			seen[change.Key()] = change

			continue
		}

		if previous.Kind != change.Kind || !fmtEqual(previous.To, change.To) {
			return &ConflictError{Key: change.Key(), First: previous, Second: change}
		}
	}

	return nil
}

func fmtEqual(a, b any) bool {
	return fmt.Sprint(a) == fmt.Sprint(b)
}

// MergeStrategy decides who wins on a config path when desired and observed
// disagree. Strategies are DATA (a path-keyed table), not code scattered
// through mutator passes — flipping --force-settings is a table rewrite.
type MergeStrategy string

// Config path keys shared by the strategy table, the planners, the applier,
// and the audit projection. One constant per path the engine touches.
const (
	PathLintersEnable                = "linters.enable"
	PathLintersDisable               = "linters.disable"
	PathLintersSettings              = "linters.settings"
	PathLintersExclusionRules        = "linters.exclusions.rules"
	PathLintersExclusionGenerated    = "linters.exclusions.generated"
	PathFormattersEnable             = "formatters.enable"
	PathFormattersExclusionGenerated = "formatters.exclusions.generated"
	PathRunTimeout                   = "run.timeout"
)

const (
	// StrategyEnsurePresent adds desired entries to a list, keeping every
	// user entry (the enable-list semantics: recommend, never strip).
	StrategyEnsurePresent MergeStrategy = "ensure-present"
	// StrategyUnion merges desired entries into a list/set, deduplicating
	// (exclusion paths: user patterns plus defaults).
	StrategyUnion MergeStrategy = "union"
	// StrategyPreferUser fills only missing values; existing user settings
	// are never overwritten (the default settings semantics, idempotency
	// guard included).
	StrategyPreferUser MergeStrategy = "prefer-user"
	// StrategyPreferDesired overwrites the observed value with the desired
	// one (the --force-settings flip).
	StrategyPreferDesired MergeStrategy = "prefer-desired"
	// StrategyEnsureDefault sets a scalar when absent or zero (issues-exit-code).
	StrategyEnsureDefault MergeStrategy = "ensure-default"
	// StrategyCapGoVersion sets run.go to min(local, binary build Go).
	StrategyCapGoVersion MergeStrategy = "cap-go-version"
	// StrategyReplace removes-and-replaces a list wholesale (disable lists
	// under anti-gaming enforcement).
	StrategyReplace MergeStrategy = "replace"
)

// Plan capacity hints: a full default render plans roughly 60-80 changes on
// an empty config; section-level planners are an order of magnitude smaller.
const (
	typicalPlanSize    = 64
	typicalSectionSize = 8
)

// DefaultMergeStrategies is the path-keyed strategy table for the converge
// engine. One row per config path the engine touches.
//
//nolint:gochecknoglobals // immutable strategy table, read-only after init
var DefaultMergeStrategies = map[string]MergeStrategy{
	PathLintersEnable:                StrategyEnsurePresent,
	PathLintersSettings:              StrategyPreferUser,
	PathFormattersEnable:             StrategyEnsurePresent,
	"formatters.settings":            StrategyPreferUser,
	"linters.exclusions.paths":       StrategyUnion,
	"formatters.exclusions.paths":    StrategyUnion,
	PathLintersExclusionRules:        StrategyUnion,
	"run.go":                         StrategyCapGoVersion,
	PathRunTimeout:                   StrategyEnsureDefault,
	"run.allow-parallel-runners":     StrategyEnsureDefault,
	"run.allow-serial-runners":       StrategyEnsureDefault,
	"run.issues-exit-code":           StrategyEnsureDefault,
	"run.build-tags":                 StrategyUnion,
	"issues.max-issues-per-linter":   StrategyPreferDesired,
	"issues.max-same-issues":         StrategyPreferDesired,
	PathLintersExclusionGenerated:    StrategyEnsureDefault,
	PathFormattersExclusionGenerated: StrategyEnsureDefault,
}

// MergeOptions carries the user-intent flips for one convergence run.
type MergeOptions struct {
	// ForceSettings flips every settings path from PreferUser to
	// PreferDesired (the --force-settings escape hatch).
	ForceSettings bool
	// Pragmatic is absorbed by the renderer; kept here for plan symmetry.
	Pragmatic bool
}

// StrategiesFor returns the effective strategy table for the options:
// ForceSettings rewrites the settings rows to PreferDesired. This is the
// WHOLE implementation of --force-settings — a table flip, not a flag
// threaded through twelve mutators.
func StrategiesFor(options MergeOptions) map[string]MergeStrategy {
	strategies := make(map[string]MergeStrategy, len(DefaultMergeStrategies))
	maps.Copy(strategies, DefaultMergeStrategies)

	if options.ForceSettings {
		strategies[PathLintersSettings] = StrategyPreferDesired
		strategies["formatters.settings"] = StrategyPreferDesired
	}

	return strategies
}

// PlanDesired computes the changes that move observed toward desired. Pure:
// no mutation of either input, deterministic order (paths sorted, then keys).
func PlanDesired(observed *types.Config, desired DesiredConfig, strategies map[string]MergeStrategy) []Change {
	changes := make([]Change, 0, typicalPlanSize)

	changes = append(changes, planEnableList(observed, desired)...)
	changes = append(changes, planFormatters(observed, desired)...)
	changes = append(changes, planSettings(observed, desired, strategies)...)
	changes = append(changes, planExclusions(observed, desired, strategies)...)
	changes = append(changes, planRun(observed, desired, strategies)...)
	changes = append(changes, planIssues(observed, desired)...)

	sortChanges(changes)

	return changes
}

// planPathOrder is the canonical section order of a plan (stable across
// runs; generation order within a section is preserved — element order
// inside a section is part of the byte contract, e.g. default exclusion
// rules). The rank map is derived so the order reads as data, not as magic
// indexes.
//
//nolint:gochecknoglobals // derived once at init, read-only afterwards
var planPathRank = buildPlanPathRank()

func buildPlanPathRank() map[string]int {
	order := []string{
		PathLintersEnable,
		PathLintersDisable,
		PathLintersSettings,
		PathLintersExclusionGenerated,
		"linters.exclusions.paths",
		PathLintersExclusionRules,
		PathFormattersEnable,
		"formatters.settings",
		PathFormattersExclusionGenerated,
		"formatters.exclusions.paths",
		"run.go",
		PathRunTimeout,
		"run.allow-parallel-runners",
		"run.allow-serial-runners",
		"run.issues-exit-code",
		"run.build-tags",
		"issues.max-issues-per-linter",
		"issues.max-same-issues",
	}

	rank := make(map[string]int, len(order))
	for index, path := range order {
		rank[path] = index
	}

	return rank
}

func sortChanges(changes []Change) {
	sort.SliceStable(changes, func(i, j int) bool {
		return planPathRank[changes[i].Path] < planPathRank[changes[j].Path]
	})
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for key := range m {
		keys = append(keys, key)
	}

	sort.Strings(keys)

	return keys
}

var _ = strings.TrimSpace
