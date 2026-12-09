package linter

import (
	"github.com/larsartmann/golangci-lint-auto-configure/pkg/constants"
	"github.com/larsartmann/golangci-lint-auto-configure/pkg/types"
)

func planEnableList(observed *types.Config, desired DesiredConfig) []Change {
	existing := types.NewSet(observed.Linters.Enable...)

	var changes []Change

	for _, name := range desired.EnableLinters {
		if existing.Contains(name) {
			continue
		}

		record, known := constants.PolicyRecord(name)

		reason := "recommended"
		if known && record.Rationale != "" {
			reason = record.Rationale
		}

		changes = append(changes, Change{
			Path: PathLintersEnable, Element: string(name),
			Kind: ChangeAdd, To: string(name), Reason: reason,
		})
	}

	return changes
}

func planFormatters(observed *types.Config, desired DesiredConfig) []Change {
	existing := types.NewSet(observed.Formatters.Enable...)

	var changes []Change

	for _, name := range desired.EnableFormatters {
		if existing.Contains(name) {
			continue
		}

		reason := "core formatter"
		if record, known := constants.FormatterPolicyRecord(name); known && record.Rationale != "" {
			reason = record.Rationale
		}

		changes = append(changes, Change{
			Path: PathFormattersEnable, Element: string(name),
			Kind: ChangeAdd, To: string(name), Reason: reason,
		})
	}

	return changes
}

func planRun(observed *types.Config, desired DesiredConfig, strategies map[string]MergeStrategy) []Change {
	changes := make([]Change, 0, typicalSectionSize)

	if strategies["run.go"] == StrategyCapGoVersion {
		if change, changed := capRunGo(observed.Run.Go, desired.RunDefaults.Go); changed {
			changes = append(changes, change)
		}
	}

	if observed.Run.Timeout == "" || observed.Run.Timeout == "0s" {
		changes = append(changes, Change{
			Path: PathRunTimeout, Kind: ChangeAdd,
			To: desired.RunDefaults.Timeout, Reason: "default timeout",
		})
	}

	changes = append(changes, planRunnerFlags(observed)...)

	if observed.Run.IssuesExitCode == 0 && desired.RunDefaults.IssuesExitCode != 0 {
		changes = append(changes, Change{
			Path: "run.issues-exit-code", Kind: ChangeAdd,
			To: desired.RunDefaults.IssuesExitCode, Reason: "lint failures must break CI",
		})
	}

	tagChanges := planPathList("run.build-tags", observed.Run.BuildTags, desired.RunDefaults.BuildTags, strategies)
	changes = append(changes, tagChanges...)

	return changes
}

func planRunnerFlags(observed *types.Config) []Change {
	var changes []Change

	if !observed.Run.AllowParallelRunners {
		changes = append(changes, Change{
			Path: "run.allow-parallel-runners", Kind: ChangeUpdate,
			From: false, To: true, Reason: "parallel runners",
		})
	}

	if !observed.Run.AllowSerialRunners {
		changes = append(changes, Change{
			Path: "run.allow-serial-runners", Kind: ChangeUpdate,
			From: false, To: true, Reason: "serial runners",
		})
	}

	return changes
}

func capRunGo(observed, desired string) (Change, bool) {
	if desired == "" || observed == desired {
		return Change{}, false
	}

	reason := "track local Go (capped at binary build Go)"

	if observed != "" {
		if observedParsed, observedErr := types.ParseGoVersion(observed); observedErr == nil {
			if desiredParsed, desiredErr := types.ParseGoVersion(
				desired,
			); desiredErr == nil &&
				observedParsed.Compare(desiredParsed) == 0 {
				reason = "normalize to major.minor"
			}
		}
	}

	return Change{
		Path: "run.go", Kind: ChangeUpdate,
		From: observed, To: desired, Reason: reason,
	}, true
}

// planIssues converges the issue caps onto the desired values (0 =
// unlimited: reported issues are never capped) and makes the converged zeros
// explicit, because an absent key would let golangci-lint fall back to its
// own truncating defaults (50 per linter, 3 per text). The caps are policy,
// not preference: existing values are converged, and only an explicit zero
// in the source file counts as already converged.
func planIssues(observed *types.Config, desired DesiredConfig) []Change {
	changes := planIssueCap(
		&observed.Issues, "max-issues-per-linter",
		observed.Issues.MaxIssuesPerLinter, desired.IssuesDefaults.MaxIssuesPerLinter,
	)
	changes = append(changes, planIssueCap(
		&observed.Issues, "max-same-issues",
		observed.Issues.MaxSameIssues, desired.IssuesDefaults.MaxSameIssues,
	)...)

	return append(changes, planGeneratedDefaults(observed)...)
}

// planIssueCap plans one issue cap. A non-desired value is updated; a desired
// value whose key is provably absent from the source file is added so the
// zero is written explicitly. Presence-unknown sources (non-YAML formats,
// constructed configs) treat the desired value as converged: re-adding a key
// that cannot be proven absent would break idempotence for them.
func planIssueCap(issues *types.IssuesConfig, key string, observedValue, desiredValue int) []Change {
	path := "issues." + key

	if observedValue != desiredValue {
		return []Change{{
			Path: path, Kind: ChangeUpdate,
			From: observedValue, To: desiredValue, Reason: "never cap reported issues (0 = unlimited)",
		}}
	}

	present, known := issues.CarriesIssuesKey(key)
	if !known || present {
		return nil
	}

	return []Change{
		{
			Path:   path,
			Kind:   ChangeAdd,
			To:     desiredValue,
			Reason: "make the unlimited cap explicit (an absent key falls back to golangci-lint's own caps)",
		},
	}
}

func planGeneratedDefaults(observed *types.Config) []Change {
	var changes []Change

	if observed.Linters.Exclusions.Generated == "" {
		changes = append(changes, Change{
			Path: PathLintersExclusionGenerated, Kind: ChangeAdd,
			To: "lax", Reason: "generated-file exclusions",
		})
	}

	if observed.Formatters.Exclusions.Generated == "" {
		changes = append(changes, Change{
			Path: PathFormattersExclusionGenerated, Kind: ChangeAdd,
			To: "lax", Reason: "generated-file exclusions",
		})
	}

	return changes
}
