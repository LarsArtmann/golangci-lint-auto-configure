package linter

import (
	"fmt"
	"time"

	"github.com/larsartmann/golangci-lint-auto-configure/pkg/constants"
	"github.com/larsartmann/golangci-lint-auto-configure/pkg/types"
)

// NormalizeConfigShape repairs the structural facts golangci-lint refuses to
// load: a missing/wrong config version, an invalid run timeout, and the
// removed typecheck meta-linter, plus the tool-disabled linter moves. Pure.
func NormalizeConfigShape(observed *types.Config) (*types.Config, []Change) {
	normalized := observed.Clone()

	changes := repairConfigScalars(normalized)
	changes = append(changes, removeTypecheckEntries(normalized)...)

	// Tool-level disabled linters (funcorder, noinlineerr): forcibly moved to
	// the disable list and removed from enable on every run.
	changes = append(changes, moveToolDisabledLinters(normalized)...)

	if len(changes) == 0 {
		return observed, nil
	}

	return normalized, changes
}

// needsDurationFix checks if the timeout value needs to be fixed.
// Returns true and a reason if fixing is needed, false otherwise.
func needsDurationFix(timeout string) (bool, string) {
	if timeout == "" {
		return true, "run.timeout is empty"
	}

	_, err := time.ParseDuration(timeout)
	if err != nil {
		return true, fmt.Sprintf("run.timeout %q is invalid", timeout)
	}

	return false, ""
}

// repairConfigScalars fixes the scalar fields golangci-lint refuses to load:
// a missing/wrong config version and an invalid run timeout.
func repairConfigScalars(normalized *types.Config) []Change {
	var changes []Change

	if normalized.Version != "2" {
		changes = append(changes, Change{
			Path: "version", Kind: ChangeUpdate,
			From: normalized.Version, To: "2",
			Reason: "golangci-lint v2 config schema",
		})

		normalized.Version = "2"
	}

	if durationInvalid, durationReason := needsDurationFix(
		normalized.Run.Timeout,
	); durationInvalid &&
		normalized.Run.Timeout != "" {
		changes = append(changes, Change{
			Path: PathRunTimeout, Kind: ChangeUpdate,
			From:   normalized.Run.Timeout,
			To:     constants.DefaultTimeout,
			Reason: durationReason,
		})

		normalized.Run.Timeout = constants.DefaultTimeout
	}

	return changes
}

// removeTypecheckEntries strips the removed typecheck meta-linter from both
// membership lists (govet covers it).
func removeTypecheckEntries(normalized *types.Config) []Change {
	var changes []Change

	for _, list := range []struct {
		path  string
		field *[]types.LinterName
	}{
		{PathLintersEnable, &normalized.Linters.Enable},
		{PathLintersDisable, &normalized.Linters.Disable},
	} {
		if containsLinterName(toStrings(*list.field), "typecheck") {
			*list.field = removeName(*list.field, "typecheck")

			changes = append(changes, Change{
				Path: list.path, Element: "typecheck", Kind: ChangeRemove,
				From:   "typecheck",
				Reason: "typecheck is a removed meta-linter (govet covers it)",
			})
		}
	}

	return changes
}

// moveToolDisabledLinters relocates every tool-level disabled linter from
// the enable list to the disable list (a tool-level decision, not user
// choice), in place.
func moveToolDisabledLinters(normalized *types.Config) []Change {
	var changes []Change

	for _, name := range constants.LintersInTier(types.TierDisabled) {
		if !containsLinterName(toStrings(normalized.Linters.Enable), string(name)) {
			continue
		}

		changes = append(changes, moveToolDisabledLinter(normalized, name)...)
	}

	return changes
}

// moveToolDisabledLinter relocates one tool-level disabled linter: out of
// the enable list, into the disable list (idempotent).
func moveToolDisabledLinter(normalized *types.Config, name types.LinterName) []Change {
	normalized.Linters.Enable = removeName(normalized.Linters.Enable, name)

	reason := "tool-level disabled"
	if record, known := constants.PolicyRecord(name); known && record.Tier.Rationale != "" {
		reason = record.Tier.Rationale
	}

	changes := []Change{
		{
			Path: PathLintersEnable, Element: string(name), Kind: ChangeRemove,
			From: string(name), Reason: reason,
		},
		{
			Path: PathLintersDisable, Element: string(name), Kind: ChangeAdd,
			To: string(name), Reason: reason,
		},
	}

	if !containsLinterName(toStrings(normalized.Linters.Disable), string(name)) {
		normalized.Linters.Disable = append(normalized.Linters.Disable, name)
	}

	return changes
}
