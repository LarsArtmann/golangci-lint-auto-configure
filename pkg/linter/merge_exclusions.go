package linter

import "github.com/larsartmann/golangci-lint-auto-configure/pkg/types"

func planExclusions(
	observed *types.Config,
	desired DesiredConfig,
	strategies map[string]MergeStrategy,
) []Change {
	changes := make([]Change, 0, typicalSectionSize)

	changes = append(changes, planPathList(
		"linters.exclusions.paths", observed.Linters.Exclusions.Paths, desired.LinterExclusionPaths, strategies,
	)...)
	changes = append(changes, planPathList(
		"formatters.exclusions.paths",
		observed.Formatters.Exclusions.Paths,
		desired.FormatterExclusionPaths,
		strategies,
	)...)
	changes = append(changes, planPathList(
		"generated.exclusions", observed.Linters.Exclusions.Paths, desired.GeneratedExclusionPaths, strategies,
	)...)
	changes = append(changes, planDefaultExclusionRules(observed, desired)...)

	return changes
}

// planDefaultExclusionRules merges the default test-file exclusion rules into
// the observed config by RuleKey: a matching observed rule absorbs the
// default's linters (union), a non-matching default is appended. This is the
// declarative twin of the legacy exclusion merge (plan T05 / gotcha on
// exclusion-rule dedup).
func planDefaultExclusionRules(observed *types.Config, desired DesiredConfig) []Change {
	changes := make([]Change, 0, len(desired.ExclusionRules))

	// Legacy-exact matching: later rules with the same RuleKey shadow earlier
	// ones (the legacy merge builds a map while iterating forward).
	existingByKey := make(map[string]int, len(observed.Linters.Exclusions.Rules))
	for i := range observed.Linters.Exclusions.Rules {
		existingByKey[observed.Linters.Exclusions.Rules[i].RuleKey()] = i
	}

	for _, defaultRule := range desired.ExclusionRules {
		changes = append(changes, planDefaultExclusionRule(observed, defaultRule, existingByKey)...)
	}

	return changes
}

// planDefaultExclusionRule merges one default rule: appended when no
// observed rule shares its RuleKey, unioned into the shadowing rule
// otherwise.
func planDefaultExclusionRule(
	observed *types.Config,
	defaultRule types.ExclusionRuleConfig,
	existingByKey map[string]int,
) []Change {
	key := defaultRule.RuleKey()

	idx, exists := existingByKey[key]
	if !exists {
		return []Change{{
			Path: PathLintersExclusionRules, Element: key, Kind: ChangeAdd,
			To: cloneRule(defaultRule), Reason: "default exclusion rule",
		}}
	}

	existingLinters := observed.Linters.Exclusions.Rules[idx].Linters

	union, added := unionStrings(existingLinters, defaultRule.Linters)
	if !added {
		return nil
	}

	return []Change{{
		Path: PathLintersExclusionRules, Element: key, Kind: ChangeUpdate,
		From: append([]string{}, existingLinters...), To: union,
		Reason: "default exclusion rule unioned with user rule",
	}}
}

// unionStrings merges two linter lists the way the legacy exclusion merge
// did: dedup(existing) in order, followed by the not-yet-present additions.
// The bool reports whether the union differs from the existing list (either a
// duplicate was removed or an addition was appended) — the caller's signal
// that a change must be planned.
func unionStrings(existing, additions []string) ([]string, bool) {
	set := make(map[string]bool, len(existing)+len(additions))

	union := make([]string, 0, len(existing)+len(additions))

	for _, entry := range existing {
		if !set[entry] {
			set[entry] = true

			union = append(union, entry)
		}
	}

	changed := len(union) != len(existing)

	for _, entry := range additions {
		if !set[entry] {
			set[entry] = true

			union = append(union, entry)

			changed = true
		}
	}

	return union, changed
}

func cloneRule(rule types.ExclusionRuleConfig) types.ExclusionRuleConfig {
	clone := rule
	clone.Linters = append([]string{}, rule.Linters...)

	return clone
}

func planPathList(path string, observed []string, desired []string, strategies map[string]MergeStrategy) []Change {
	if len(desired) == 0 {
		return nil
	}

	if strategies[path] != StrategyUnion && strategies[path] != StrategyEnsurePresent {
		return nil
	}

	existing := types.NewSet(observed...)

	changes := make([]Change, 0, len(desired))

	for _, entry := range desired {
		if existing.Contains(entry) {
			continue
		}

		changes = append(changes, Change{
			Path: path, Element: entry, Kind: ChangeAdd,
			To: entry, Reason: "default exclusion",
		})
	}

	return changes
}
