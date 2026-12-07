package linter

import (
	"slices"

	"github.com/larsartmann/golangci-lint-auto-configure/pkg/constants"
	"github.com/larsartmann/golangci-lint-auto-configure/pkg/types"
)

// ReplaceDeprecatedLinters rewrites enabled deprecated linters to their
// successors (policy-table supersession), migrating settings blocks and
// exclusion-rule memberships. Pure: clone in, changes out. Replacement is
// skipped when the successor is under a never-enable policy.
func ReplaceDeprecatedLinters(
	observed *types.Config,
	tool types.GolangciVersion,
	neverEnable func(types.LinterName) bool,
) (*types.Config, []Change) {
	deprecated := deprecatedIn(observed.Linters.Enable)
	if len(deprecated) == 0 {
		return observed, nil
	}

	normalized := observed.Clone()

	var changes []Change

	for _, name := range deprecated {
		record, known := constants.PolicyRecord(name)
		if !known || record.SupersessionReason == "" {
			continue
		}

		changes = append(changes, replaceDeprecatedLinter(normalized, name, record, tool, neverEnable)...)
	}

	if len(changes) == 0 {
		return observed, nil
	}

	return normalized, changes
}

// resolveSupersessionChain walks a linter's supersession chain to the
// terminal replacement applicable to the installed tool, so a chained
// deprecation (exhaustivestruct -> exhaustruct -> exhaustruct_v5) converges
// in ONE configure run instead of oscillating across two. Every hop is
// gated by its own never-enable policy and SupersessionSince, mirroring
// blockedReplacementSuffix. Returns the terminal record and whether the
// swap may proceed: false when the chain dead-ends — no successor, an
// intermediate that is itself superseded further but blocked, or a
// successor that would itself be swapped away. The caller then drops the
// linter without a replacement, the same outcome a single deprecated
// linter gets on a tool that predates its successor.
func resolveSupersessionChain(
	record types.LinterPolicy,
	tool types.GolangciVersion,
	neverEnable func(types.LinterName) bool,
) (types.LinterPolicy, bool) {
	for record.SupersededBy != "" {
		if suffix := blockedReplacementSuffix(record, tool, neverEnable); suffix != "" {
			return record, false
		}

		next, known := constants.PolicyRecord(record.SupersededBy)
		if !known {
			return record, false
		}

		record = next

		if record.SupersessionReason == "" {
			return record, true
		}
	}

	return record, false
}

// replaceDeprecatedLinter migrates one enabled deprecated linter: dropped
// outright without a (reachable) successor, or swapped (with settings and
// exclusion migrations) to the terminal successor of its supersession
// chain otherwise. Blocked hops (never-enable policy, successor gated on a
// newer tool) drop the linter WITHOUT any replacement.
func replaceDeprecatedLinter(
	normalized *types.Config,
	name types.LinterName,
	record types.LinterPolicy,
	tool types.GolangciVersion,
	neverEnable func(types.LinterName) bool,
) []Change {
	terminal, swappable := resolveSupersessionChain(record, tool, neverEnable)

	removeChange := Change{
		Path: PathLintersEnable, Element: string(name), Kind: ChangeRemove,
		From: string(name), Reason: record.SupersessionReason,
	}

	if !swappable {
		if suffix := blockedReplacementSuffix(terminal, tool, neverEnable); suffix != "" {
			removeChange.Reason += suffix
		}

		normalized.Linters.Enable = removeName(normalized.Linters.Enable, name)

		return []Change{removeChange}
	}

	return swapDeprecatedLinter(normalized, name, terminal, removeChange)
}

// swapDeprecatedLinter rewrites the enable entry to the terminal successor
// and migrates its settings block and exclusion-rule memberships. When
// several deprecated linters share one successor (deadcode, varcheck,
// structcheck all land on unused), the successor is added once and the
// later predecessors are dropped — the change list stays truthful about it.
func swapDeprecatedLinter(
	normalized *types.Config,
	name types.LinterName,
	record types.LinterPolicy,
	removeChange Change,
) []Change {
	successor := record.Name
	successorExisted := slices.Contains(normalized.Linters.Enable, successor)
	normalized.Linters.Enable = replaceNameUnique(normalized.Linters.Enable, name, successor)

	changes := make([]Change, 0, typicalReplacementChanges)
	changes = append(changes, removeChange)

	if !successorExisted {
		changes = append(changes,
			Change{
				Path: PathLintersEnable, Element: string(successor), Kind: ChangeAdd,
				To: string(successor), Reason: removeChange.Reason,
			},
		)
	}

	changes = append(changes, migrateDeprecatedSettings(normalized, name, successor)...)
	changes = append(changes, replaceExclusionLinters(normalized, name, successor)...)

	return changes
}

// blockedReplacementSuffix reports why the deprecated linter must be dropped
// WITHOUT its successor (never-enable policy, or the successor does not
// exist in the installed tool version); empty means the swap may proceed.
func blockedReplacementSuffix(
	record types.LinterPolicy,
	tool types.GolangciVersion,
	neverEnable func(types.LinterName) bool,
) string {
	if neverEnable != nil && neverEnable(record.SupersededBy) {
		return " (replacement under never-enable, NOT added)"
	}

	if !tool.IsZero() && !record.SupersessionSince.IsZero() && !tool.AtLeast(record.SupersessionSince) {
		return " (replacement needs " + record.SupersessionSince.String() + ")"
	}

	return ""
}

func deprecatedIn(enabled []types.LinterName) []types.LinterName {
	var deprecated []types.LinterName

	for _, name := range enabled {
		if record, known := constants.PolicyRecord(name); known && record.SupersessionReason != "" {
			deprecated = append(deprecated, name)
		}
	}

	slices.Sort(deprecated)

	return deprecated
}

// replaceNameUnique rewrites every from entry to to, except when to is
// already listed elsewhere — then from is simply dropped, so shared
// successors (deadcode, varcheck, structcheck all land on unused) can never
// produce duplicate enable entries.
func replaceNameUnique(names []types.LinterName, from, successor types.LinterName) []types.LinterName {
	out := names[:0:0]
	successorListed := slices.Contains(names, successor)

	for _, candidate := range names {
		if candidate == from && successorListed {
			continue
		}

		if candidate == from {
			out = append(out, successor)

			continue
		}

		out = append(out, candidate)
	}

	return out
}

// migrateDeprecatedSettings moves a deprecated linter's settings block to
// its successor and renames KnownBadSettingsKeys entries for the successor.
func migrateDeprecatedSettings(cfg *types.Config, from, successor types.LinterName) []Change {
	raw, exists := cfg.Linters.Settings[string(from)]
	if !exists {
		return nil
	}

	settings, ok := types.AsSettingsMap(raw)
	if !ok || settings.IsEmpty() {
		delete(cfg.Linters.Settings, string(from))

		return []Change{{
			Path: "linters.settings." + string(from), Kind: ChangeRemove,
			Reason: "deprecated linter settings block removed (empty)",
		}}
	}

	delete(cfg.Linters.Settings, string(from))

	if _, hasSuccessor := cfg.Linters.Settings[string(successor)]; !hasSuccessor {
		// Store the RAW map type: SettingsMap is a defined type and would
		// fail every map[string]any assertion downstream.
		cfg.Linters.Settings[string(successor)] = map[string]any(settings.Clone())
	}

	return []Change{{
		Path: PathLintersSettings, Element: string(from) + "->" + string(successor),
		Kind: ChangeUpdate, From: settings.Clone(), To: settings.Clone(),
		Reason: "settings block migrated to successor",
	}}
}

// replaceExclusionLinters rewrites a deprecated linter name inside
// linters.exclusions.rules[].linters; names without a successor are dropped.
func replaceExclusionLinters(cfg *types.Config, from, successor types.LinterName) []Change {
	var changes []Change

	for i := range cfg.Linters.Exclusions.Rules {
		rule := &cfg.Linters.Exclusions.Rules[i]

		if !containsLinterName(rule.Linters, string(from)) {
			continue
		}

		rule.Linters = replaceStringEntry(rule.Linters, string(from), string(successor))

		changes = append(changes, Change{
			Path: PathLintersExclusionRules, Element: string(from) + "->" + string(successor),
			Kind: ChangeUpdate, Reason: "exclusion rule follows the replacement",
		})
	}

	return changes
}

func replaceStringEntry(names []string, from, target string) []string {
	out := names[:0:0]

	for _, name := range names {
		if name == from {
			if target != "" {
				out = append(out, target)
			}

			continue
		}

		out = append(out, name)
	}

	return out
}
