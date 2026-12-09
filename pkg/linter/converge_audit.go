package linter

import "strings"

// AuditActionsFor converts a convergence result into audit ledger actions.
// Audit = diff, always truthful: every mutation lands as the Change it is,
// and the suppressed re-enables (never-enable blocks) land as the events
// they are.
func AuditActionsFor(result *ConvergeResult) []auditAction {
	actions := make(
		[]auditAction, 0,
		len(result.NormalizerChanges)+len(result.Plan)+len(result.Suppressed),
	)

	for _, change := range result.NormalizerChanges {
		actions = append(actions, auditActionFromChange(change))
	}

	for _, change := range result.Plan {
		actions = append(actions, auditActionFromChange(change))
	}

	for _, name := range result.Suppressed {
		actions = append(actions, auditAction{
			Linter: string(name),
			Action: suppressedReEnableAction,
			Reason: suppressedReEnableReason,
		})
	}

	for _, name := range result.CycleSuppressed {
		actions = append(actions, auditAction{
			Linter: string(name),
			Action: suppressedReEnableAction,
			Reason: cycleSuppressedReason,
		})
	}

	return actions
}

// auditAction is the ledger-shaped projection of one change.
type auditAction struct {
	Linter string
	Action string
	Reason string
}

// Audit action vocabulary shared by the mapping table and the special
// cases.
const (
	actionUpdated               = "updated"
	actionAddedToEnable         = "added-to-enable"
	actionReEnabled             = "re-enabled"
	actionRetractedTech         = "retracted-project-specific"
	actionExclusionRenamed      = "exclusion-linter-renamed"
	actionExclusionRemoved      = "exclusion-linter-removed"
	actionExclusionRuleMerged   = "exclusion-rule-merged"
	suppressedReEnableAction    = "suppressed-re-enable"
	suppressedReEnableReason    = "never-enable sidecar entry blocks enforcement re-enable"
	cycleSuppressedReason       = "ledger cycle detection: previously auto-enabled and removed; never-enable sidecar recommended"
	unjustifiedDisableReasonPfx = "unjustified"
)

// auditActionMap keys "path|kind" to the ledger action. Rows outside the
// table fall through to the exclusion-aware fallback and then "updated".
//
//nolint:gochecknoglobals // immutable audit vocabulary table
var auditActionMap = map[string]string{
	PathLintersEnable + "|" + string(ChangeAdd):            actionAddedToEnable,
	PathLintersEnable + "|" + string(ChangeRemove):         "removed-from-enable",
	PathLintersDisable + "|" + string(ChangeAdd):           "moved-to-disable",
	PathLintersDisable + "|" + string(ChangeRemove):        "removed-from-disable",
	PathFormattersEnable + "|" + string(ChangeAdd):         "formatter-added-to-enable",
	PathFormattersEnable + "|" + string(ChangeRemove):      "formatter-removed-from-enable",
	PathLintersSettings + "|" + string(ChangeRemove):       "pruned-settings",
	PathLintersExclusionRules + "|" + string(ChangeRemove): actionExclusionRemoved,
}

// auditActionFromChange maps one planned change to its audit vocabulary.
// Exclusion-rule updates resolve by element shape ("pred->succ" is a
// rename, a RuleKey is a merge), and the anti-gaming overlay's adds are
// re-enables, not recommendations (the reason prefix tells them apart).
func auditActionFromChange(change Change) auditAction {
	action := auditActionMap[change.Path+"|"+string(change.Kind)]
	linter := change.Element
	reason := change.Reason

	if action == "" {
		action, linter = auditExclusionUpdateAction(change)
	}

	if action == actionAddedToEnable && strings.HasPrefix(change.Reason, unjustifiedDisableReasonPfx) {
		action = actionReEnabled
	}

	if action == "removed-from-enable" && strings.HasPrefix(change.Reason, retractedTechReasonPfx) {
		action = actionRetractedTech
	}

	if action == actionExclusionRuleMerged {
		reason = exclusionMergeReason(change)
	}

	return auditAction{Linter: linter, Action: action, Reason: reason}
}

// auditExclusionUpdateAction maps exclusion-rule ChangeUpdates: a rename
// names the predecessor in the ledger, a merge names the RuleKey.
func auditExclusionUpdateAction(change Change) (string, string) {
	if change.Path != PathLintersExclusionRules || change.Kind != ChangeUpdate {
		return actionUpdated, change.Element
	}

	if from, _, isRename := strings.Cut(change.Element, "->"); isRename {
		return actionExclusionRenamed, from
	}

	return actionExclusionRuleMerged, change.Element
}

// exclusionMergeReason names the linters the rule merge actually added, so
// the ledger answers "what did the tool union into my rule?".
func exclusionMergeReason(change Change) string {
	reason := change.Reason

	from, fromOK := change.From.([]string)
	union, unionOK := change.To.([]string)

	if !fromOK || !unionOK {
		return reason
	}

	existing := make(map[string]bool, len(from))
	for _, entry := range from {
		existing[entry] = true
	}

	var added []string

	for _, entry := range union {
		if !existing[entry] {
			added = append(added, entry)
		}
	}

	if len(added) == 0 {
		return reason
	}

	return reason + " (added: " + strings.Join(added, ", ") + ")"
}
