package linter

import "github.com/larsartmann/golangci-lint-auto-configure/pkg/types"

// renderDesired renders the desired configuration with the run's user-intent
// options and the working config's enable/disable state.
func renderDesired(
	env Env,
	options ConvergeOptions,
	working *types.Config,
	userDisabled []types.LinterName,
) DesiredConfig {
	return Desired(env,
		WithPragmatic(options.Pragmatic),
		WithMinPriority(options.Priority),
		WithUserEnabled(working.Linters.Enable),
		WithUserDisabled(userDisabled),
		WithCycleSuppressed(options.CycleSuppressed),
		WithNeverEnable(options.NeverEnable),
	)
}

// closingPlans appends the two enable-set-dependent plans. The final enable
// set decides both: overlay adds count as enabled (they ARE the enforcement
// result). The effective-default guard keeps settings alive for linters the
// binary runs implicitly (linters.default: standard, the v2 default).
func closingPlans(
	working *types.Config,
	desired DesiredConfig,
	overlayChanges []Change,
	env Env,
) []Change {
	finalEnable := finalEnableSet(working, desired, overlayChanges)

	changes := planEnableDisableConflicts(working, finalEnable, overlayChanges)
	changes = append(changes, planOrphanSettings(working, finalEnable, env)...)

	return changes
}

// finalEnableSet unions the observed enable list, the rendered enable set,
// and the overlay's enable adds.
func finalEnableSet(
	working *types.Config,
	desired DesiredConfig,
	overlayChanges []Change,
) types.Set[types.LinterName] {
	finalEnable := types.NewSet(working.Linters.Enable...)

	for _, name := range desired.EnableLinters {
		finalEnable.Add(name)
	}

	for _, change := range overlayChanges {
		if change.Path == PathLintersEnable && change.Kind == ChangeAdd {
			finalEnable.Add(types.LinterName(change.Element))
		}
	}

	return finalEnable
}

// disableMinusEnable returns the config's disable list minus its enable
// list: a linter in both is a conflict the plan resolves (enable wins), not
// a user disable.
func disableMinusEnable(cfg *types.Config) []types.LinterName {
	enabled := types.NewSet(cfg.Linters.Enable...)

	var disabled []types.LinterName

	for _, name := range cfg.Linters.Disable {
		if !enabled.Contains(name) {
			disabled = append(disabled, name)
		}
	}

	return disabled
}

// planEnableDisableConflicts removes every disable entry whose linter ends
// up enabled: a linter cannot be both enabled and disabled, and the legacy
// engine resolved the contradiction in favor of enable.
func planEnableDisableConflicts(
	observed *types.Config,
	finalEnable types.Set[types.LinterName],
	overlayChanges []Change,
) []Change {
	alreadyRemoved := make(map[types.LinterName]bool, len(overlayChanges))

	for _, change := range overlayChanges {
		if change.Path == PathLintersDisable && change.Kind == ChangeRemove {
			alreadyRemoved[types.LinterName(change.Element)] = true
		}
	}

	var changes []Change

	for _, name := range observed.Linters.Disable {
		if alreadyRemoved[name] || !finalEnable.Contains(name) {
			continue
		}

		changes = append(changes, Change{
			Path: PathLintersDisable, Element: string(name), Kind: ChangeRemove,
			From:   string(name),
			Reason: "linter is enabled; a linter cannot be both enabled and disabled",
		})
	}

	return changes
}

// planOrphanSettings removes settings blocks for linters outside the final
// enable set, with one liveness guard: a linter the binary runs by default
// (linters.default: standard or absent — the v2 default) is live WITHOUT an
// enable entry, so its settings survive unless it is also disabled. Under
// linters.default: none the analyzer reports no implicit set and the prune
// behaves exactly as before. A nil AnalyzerEnabled (no binary, failed probe)
// gates nothing open, preserving the legacy behavior there too.
func planOrphanSettings(
	observed *types.Config,
	finalEnable types.Set[types.LinterName],
	env Env,
) []Change {
	if len(observed.Linters.Settings) == 0 {
		return nil
	}

	disabled := types.NewSet(observed.Linters.Disable...)

	var changes []Change

	for _, name := range sortedSettingNames(observed.Linters.Settings) {
		linter := types.LinterName(name)
		if finalEnable.Contains(linter) {
			continue
		}

		if env.AnalyzerEnabled[linter] && !disabled.Contains(linter) {
			continue
		}

		changes = append(changes, Change{
			Path: PathLintersSettings, Element: name, Kind: ChangeRemove,
			Reason: "orphaned settings (linter not in the enable set)",
		})
	}

	return changes
}
