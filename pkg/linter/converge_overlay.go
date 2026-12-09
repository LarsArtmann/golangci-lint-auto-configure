package linter

import "github.com/larsartmann/golangci-lint-auto-configure/pkg/types"

// sidecarOverlay is the declared-divergence layer: the sidecar policy's
// never-enable set and the anti-gaming disable enforcement, expressed as
// filters on the plan instead of hidden checks inside mutators.
type sidecarOverlay struct {
	neverEnable   func(types.LinterName) bool
	unjustified   map[types.LinterName]bool
	hasSidecarDoc bool
}

// planDisableOverlay converts the sidecar's anti-gaming enforcement into
// changes: every unjustified disable is removed from the disable list and
// re-enabled UNLESS the binary already enables it by default (writing a
// default-enabled linter would churn every config). The never-enable section
// blocks the re-enable outright and reports the linter as suppressed (an
// audit-only event, mirroring the legacy enforcement ledger entry). Without
// a sidecar, disables are respected.
func planDisableOverlay(
	observed *types.Config,
	overlay *sidecarOverlay,
	env Env,
) ([]Change, []types.LinterName) {
	if overlay == nil || !overlay.hasSidecarDoc || len(observed.Linters.Disable) == 0 {
		return nil, nil
	}

	var changes []Change

	var suppressed []types.LinterName

	for _, name := range observed.Linters.Disable {
		if !overlay.unjustified[name] {
			continue
		}

		if overlay.neverEnable != nil && overlay.neverEnable(name) {
			suppressed = append(suppressed, name)

			continue
		}

		changes = append(changes, overlayReEnableChanges(name, env)...)
	}

	return changes, suppressed
}

// overlayReEnableChanges plans one unjustified disable's undo: the enable
// add (skipped when the binary already enables the linter by default) plus
// the disable removal.
func overlayReEnableChanges(name types.LinterName, env Env) []Change {
	var changes []Change

	if !env.AnalyzerEnabled[name] {
		changes = append(changes, Change{
			Path: PathLintersEnable, Element: string(name), Kind: ChangeAdd,
			To:     string(name),
			Reason: "unjustified disable (no entry in sidecar)",
		})
	}

	changes = append(changes, Change{
		Path: PathLintersDisable, Element: string(name), Kind: ChangeRemove,
		From: string(name), Reason: "unjustified disable re-enabled",
	})

	return changes
}
