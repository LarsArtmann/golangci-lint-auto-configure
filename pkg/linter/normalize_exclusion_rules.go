package linter

import (
	"github.com/larsartmann/golangci-lint-auto-configure/pkg/constants"
	"github.com/larsartmann/golangci-lint-auto-configure/pkg/types"
)

// RenameDeprecatedInExclusionRules rewrites EVERY deprecated linter name in
// exclusion rules (not only enabled ones): names whose supersession chain
// reaches a successor available on the installed tool are renamed to the
// terminal successor (a successor already listed dedupes the predecessor
// entry away), and names without a reachable successor are dropped — the
// entry would reference a linter the binary cannot name. Rules whose
// linter list the sweep emptied are dropped entirely: golangci-lint
// rejects single-criterion rules at load ("at least 2 of text, source,
// path, linters" — upstream `excludeRuleMinConditionsCount = 2`, enforced
// since at least v1.38.0/2021 and in every v2 release), so a survived
// path-only rule would break the config the very next lint run. Pure.
func RenameDeprecatedInExclusionRules(
	observed *types.Config,
	tool types.GolangciVersion,
) (*types.Config, []Change) {
	normalized := observed.Clone()

	var changes []Change

	rules := normalized.Linters.Exclusions.Rules
	kept := make([]types.ExclusionRuleConfig, 0, len(rules))

	for _, rule := range rules {
		swept, ruleChanged, ruleChanges := sweepExclusionRuleLinters(rule, tool)
		changes = append(changes, ruleChanges...)

		if keptRule, survives := keepSweptRule(rule, swept, ruleChanged); survives {
			kept = append(kept, keptRule)
		}
	}

	if len(changes) == 0 {
		return observed, nil
	}

	normalized.Linters.Exclusions.Rules = kept

	return normalized, changes
}

// keepSweptRule decides a swept rule's fate: untouched rules pass through,
// rules emptied by the sweep are dropped entirely — a rule referencing no
// linter suppresses nothing, and golangci-lint v2's schema validation
// rejects single-criterion rules at load, so keeping the shell would break
// the config instead of just doing nothing.
func keepSweptRule(
	rule types.ExclusionRuleConfig,
	swept []string,
	ruleChanged bool,
) (types.ExclusionRuleConfig, bool) {
	if !ruleChanged {
		return rule, true
	}

	if len(swept) == 0 {
		return rule, false
	}

	rule.Linters = swept

	return rule, true
}

// sweepExclusionRuleLinters rewrites one rule's linter list: deprecated names
// with a successor become that successor (deduped against what the rule
// already lists), names without one vanish. The returned list is the swept
// linters; ruleChanged reports whether any deprecated name was touched.
func sweepExclusionRuleLinters(rule types.ExclusionRuleConfig, tool types.GolangciVersion) ([]string, bool, []Change) {
	kept := make([]string, 0, len(rule.Linters))
	seen := make(map[string]bool, len(rule.Linters))

	var changes []Change

	changed := false

	for _, entry := range rule.Linters {
		record, known := constants.PolicyRecord(types.LinterName(entry))
		if !known || record.SupersessionReason == "" {
			kept = keepSweptEntry(entry, kept, seen)

			continue
		}

		changed = true

		var swept Change

		kept, swept = sweepDeprecatedEntry(entry, record, tool, kept, seen)
		changes = append(changes, swept)
	}

	return kept, changed, changes
}

// sweepDeprecatedEntry resolves one supersession-record entry inside a rule:
// renamed to the terminal successor when the chain is usable on the installed
// tool, dropped when it is not.
func sweepDeprecatedEntry(
	entry string,
	record types.LinterPolicy,
	tool types.GolangciVersion,
	kept []string,
	seen map[string]bool,
) ([]string, Change) {
	terminal, swappable := resolveSupersessionChain(record, tool, nil)
	if !swappable {
		return kept, sweptDropChange(entry, record)
	}

	return sweepRename(entry, terminal.Name, record.SupersessionReason, kept, seen)
}

// keepSweptEntry keeps a non-deprecated entry, deduped against what the
// rule already lists.
func keepSweptEntry(entry string, kept []string, seen map[string]bool) []string {
	if !seen[entry] {
		seen[entry] = true
		kept = append(kept, entry)
	}

	return kept
}

// sweptDropChange plans the removal of a deprecated name without a
// successor from one rule's linter list.
func sweptDropChange(entry string, record types.LinterPolicy) Change {
	return Change{
		Path: PathLintersExclusionRules, Element: entry, Kind: ChangeRemove,
		From:   entry,
		Reason: record.SupersessionReason,
	}
}

// sweepRename plans one rename to the successor, deduped against what the
// rule already lists, and returns the extended kept list.
func sweepRename(
	entry string,
	successor types.LinterName,
	reason string,
	kept []string,
	seen map[string]bool,
) ([]string, Change) {
	name := string(successor)

	if !seen[name] {
		seen[name] = true
		kept = append(kept, name)
	}

	return kept, Change{
		Path:    PathLintersExclusionRules,
		Element: entry + "->" + name,
		Kind:    ChangeUpdate,
		Reason:  reason,
	}
}
