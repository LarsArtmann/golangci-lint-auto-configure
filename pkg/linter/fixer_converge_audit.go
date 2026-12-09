package linter

import (
	"github.com/larsartmann/golangci-lint-auto-configure/pkg/audit"
	"github.com/larsartmann/golangci-lint-auto-configure/pkg/types"
)

// sidecarOverlay projects the loaded policy into the plan-level overlay: the
// never-enable set and the unjustified-disable map (every disable entry that
// lacks a sidecar justification when a sidecar is present).
func (f *Fixer) sidecarOverlay(cfg *types.Config) *sidecarOverlay {
	if f.pol == nil {
		return nil
	}

	overlay := &sidecarOverlay{
		neverEnable:   f.pol.IsNeverEnable,
		unjustified:   map[types.LinterName]bool{},
		hasSidecarDoc: true,
	}

	for _, name := range f.configLoader.GetLintersDisabled(cfg) {
		if !f.pol.IsJustified(name) {
			overlay.unjustified[name] = true
		}
	}

	return overlay
}

// logMergedExclusionRules surfaces the exclusion-rule unions at info level
// when --show-merged-rules is set. The audit ledger records the merges
// regardless of this flag.
func (f *Fixer) logMergedExclusionRules(result *ConvergeResult) {
	if !f.showMergedRules {
		return
	}

	for _, change := range result.Plan {
		if change.Path != PathLintersExclusionRules || change.Kind != ChangeUpdate {
			continue
		}

		from, fromOK := change.From.([]string)
		if !fromOK {
			continue
		}

		to, toOK := change.To.([]string)
		if !toOK {
			continue
		}

		added := addedStrings(from, to)
		if len(added) == 0 {
			continue
		}

		f.logger.Infof("\U0001f500 merged default exclusion rule %s: added linters %v", change.Element, added)
	}
}

// addedStrings returns the entries of after that are not in before, preserving order.
func addedStrings(before, after []string) []string {
	set := make(map[string]bool, len(before))
	for _, entry := range before {
		set[entry] = true
	}

	added := make([]string, 0, len(after))

	for _, entry := range after {
		if !set[entry] {
			added = append(added, entry)
		}
	}

	return added
}

// recordConvergeAudit emits one audit entry per applied change. Audit = diff.
func (f *Fixer) recordConvergeAudit(result *ConvergeResult) {
	for _, action := range AuditActionsFor(result) {
		f.ledger.Record(ledgerActionFor(action.Action), action.Linter, action.Reason)
	}
}

// ledgerActionMap maps the engine's audit-action vocabulary onto the
// ledger's Action union. Unknown actions fall back to "updated".
//
//nolint:gochecknoglobals // immutable vocabulary table
var ledgerActionMap = map[string]audit.Action{
	"added-to-enable":               audit.ActionAddedToEnable,
	"formatter-added-to-enable":     audit.ActionFormatterAddedToEnable,
	"formatter-removed-from-enable": audit.ActionFormatterRemovedFromEnable,
	"removed-from-enable":           audit.ActionRemovedFromEnable,
	"retracted-project-specific":    audit.ActionRetractedProjectSpecific,
	"moved-to-disable":              audit.ActionMovedToDisable,
	"removed-from-disable":          audit.ActionRemovedFromDisable,
	"pruned-settings":               audit.ActionPrunedSettings,
	"re-enabled":                    audit.ActionReEnabled,
	"suppressed-re-enable":          audit.ActionSuppressedReEnable,
	"exclusion-linter-renamed":      audit.ActionExclusionLinterRenamed,
	"exclusion-linter-removed":      audit.ActionExclusionLinterRemoved,
	"exclusion-rule-merged":         audit.ActionExclusionRuleMerged,
}

func ledgerActionFor(action string) audit.Action {
	if mapped, known := ledgerActionMap[action]; known {
		return mapped
	}

	return audit.Action("updated")
}
