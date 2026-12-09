package linter

import (
	"context"
	"strconv"

	"github.com/larsartmann/golangci-lint-auto-configure/pkg/types"
)

// ConvergeOptions carries the user intent for one convergence run.
type ConvergeOptions struct {
	Priority      types.LinterPriority
	DryRun        bool
	ForceSettings bool
	Pragmatic     bool
	// CycleSuppressed seeds the audit ledger's previously-auto-enabled set
	// (linters the tool added before and the user removed). The renderer
	// declines to re-recommend them and reports each decline.
	CycleSuppressed []types.LinterName
	// NeverEnable is the sidecar's never-enable predicate. It blocks every
	// recommendation and silences the unsupported-recommendation advisory,
	// so a repo that declared a linter off-limits hears nothing about it.
	NeverEnable func(types.LinterName) bool
}

// ConvergeResult reports what one convergence run decided.
type ConvergeResult struct {
	// Env is the collected environment (echoed for reports).
	Env Env
	// Plan is the full ordered change set (empty when converged).
	Plan []Change
	// NormalizerChanges are repairs applied before planning (bad keys,
	// deprecation replacement).
	NormalizerChanges []Change
	// Suppressed lists linters the anti-gaming overlay would have
	// re-enabled but the sidecar's never-enable section protected. They are
	// audit-only events: no config change accompanies them.
	Suppressed []types.LinterName
	// CycleSuppressed lists linters the renderer declined to recommend
	// because the audit ledger shows the tool auto-enabled them before and
	// the user has since removed them (regression-loop detection). Audit-only;
	// the fixer offers the durable never-enable sidecar entry for each.
	CycleSuppressed []types.LinterName
	// Unsupported lists recommendable linters the detected binary cannot
	// name (plugin linters). Nothing was written for them; the fixer logs a
	// warning. No finding: it has no repair and would repeat every scan.
	Unsupported []types.LinterName
	// Merged is the converged configuration (nil for dry runs).
	Merged *types.Config
	// Converged reports whether the observed config already matched.
	Converged bool
}

// NormalizeConfig runs every pre-analysis normalizer: config-shape repairs
// (version, duration, typecheck, tool-disabled moves), bad settings keys,
// deprecation replacement (version-gated, never-enable aware), unknown-linter
// removal (capability-gated), stale tech-gated retraction, and exclusion rule
// renames. Pure: clone in, changes out. The result must be PERSISTED before
// golangci-lint can list linters for it.
func NormalizeConfig(
	observed *types.Config,
	tool types.GolangciVersion,
	neverEnable func(types.LinterName) bool,
	binaryKnown map[types.LinterName]bool,
	tech map[string]bool,
) (*types.Config, []Change) {
	working, changes := NormalizeConfigShape(observed)

	working, badKeyChanges := NormalizeBadSettingsKeys(working)
	changes = append(changes, badKeyChanges...)

	working, replacementChanges := ReplaceDeprecatedLinters(working, tool, neverEnable)
	changes = append(changes, replacementChanges...)

	working, unknownChanges := RemoveUnknownLinters(working, binaryKnown)
	changes = append(changes, unknownChanges...)

	working, retractedChanges := RemoveStaleTechGatedLinters(working, tech)
	changes = append(changes, retractedChanges...)

	working, ruleRenameChanges := RenameDeprecatedInExclusionRules(working, tool)
	changes = append(changes, ruleRenameChanges...)

	if len(changes) == 0 {
		return observed, nil
	}

	return working, changes
}

// Converge computes the desired state for env, plans the move from observed,
// and returns the merged config. Pure with respect to disk: nothing here
// reads or writes files — the fixer owns I/O and audit emission. env must
// already carry the analyzer's enabled-linter set for the (normalized)
// config on disk.
func Converge(
	ctx context.Context,
	observed *types.Config,
	env Env,
	sidecar *sidecarOverlay,
	options ConvergeOptions,
) (*ConvergeResult, error) {
	var neverEnable func(types.LinterName) bool
	if sidecar != nil {
		neverEnable = sidecar.neverEnable
	}

	working, normalizerChanges := convergeNormalizers(observed, env, neverEnable)

	// The disable list minus the enable list is user intent; the renderer
	// must not recommend those linters back (enable/disable conflicts are
	// resolved by the plan instead).
	userDisabled := disableMinusEnable(working)

	working, redundancyChanges := removeConvergeRedundancies(working, env, options, userDisabled)
	normalizerChanges = append(normalizerChanges, redundancyChanges...)

	return convergePlanAndAssemble(working, env, sidecar, options, userDisabled, normalizerChanges)
}

// convergePlanAndAssemble runs the plan against the normalized working config
// and assembles the convergence result from it.
func convergePlanAndAssemble(
	working *types.Config,
	env Env,
	sidecar *sidecarOverlay,
	options ConvergeOptions,
	userDisabled []types.LinterName,
	normalizerChanges []Change,
) (*ConvergeResult, error) {
	plan, suppressed, cycleSuppressed, unsupported, planErr := planConvergence(
		working,
		env,
		sidecar,
		options,
		userDisabled,
	)
	if planErr != nil {
		return nil, planErr
	}

	return newConvergeResult(
		env,
		working,
		plan,
		normalizerChanges,
		suppressed,
		cycleSuppressed,
		unsupported,
		options,
	), nil
}

// newConvergeResult assembles the run outcome; the merged config is
// materialized only for real (non-dry-run) runs.
func newConvergeResult(
	env Env,
	working *types.Config,
	plan []Change,
	normalizerChanges []Change,
	suppressed []types.LinterName,
	cycleSuppressed []types.LinterName,
	unsupported []types.LinterName,
	options ConvergeOptions,
) *ConvergeResult {
	var merged *types.Config
	if !options.DryRun {
		merged = ApplyPlan(working, plan)
	}

	return &ConvergeResult{
		Env:               env,
		Plan:              plan,
		NormalizerChanges: normalizerChanges,
		Suppressed:        suppressed,
		CycleSuppressed:   cycleSuppressed,
		Unsupported:       unsupported,
		Merged:            merged,
		Converged:         len(plan) == 0 && len(normalizerChanges) == 0,
	}
}

// convergeNormalizers runs the pre-render normalizer chain: bad settings
// keys, deprecation replacement (version-gated, never-enable aware),
// unknown-linter removal (capability-gated), and exclusion rule renames. The
// config-shape repairs live in NormalizeConfig, which the fixer runs in its
// persistence phase.
func convergeNormalizers(
	observed *types.Config,
	env Env,
	neverEnable func(types.LinterName) bool,
) (*types.Config, []Change) {
	working, changes := NormalizeBadSettingsKeys(observed)

	working, replacementChanges := ReplaceDeprecatedLinters(working, env.Tool, neverEnable)
	changes = append(changes, replacementChanges...)

	working, unknownChanges := RemoveUnknownLinters(working, env.BinaryKnown)
	changes = append(changes, unknownChanges...)

	working, renameChanges := RenameDeprecatedInExclusionRules(working, env.Tool)

	return working, append(changes, renameChanges...)
}

// removeConvergeRedundancies drops linters and formatters superseded by the
// desired formatter stack (lll with golines, gofmt with gofumpt). It runs
// just before rendering: redundancy removal needs the desired formatters,
// which need the normalized world.
func removeConvergeRedundancies(
	working *types.Config,
	env Env,
	options ConvergeOptions,
	userDisabled []types.LinterName,
) (*types.Config, []Change) {
	preDesired := renderDesired(env, options, working, userDisabled)

	return RemoveRedundancies(working, preDesired.EnableFormatters)
}

// planConvergence renders the desired state, plans the move, and appends the
// closing overlays: anti-gaming enforcement, enable/disable conflict
// resolution, and orphaned-settings pruning. The returned plan is validated.
func planConvergence(
	working *types.Config,
	env Env,
	sidecar *sidecarOverlay,
	options ConvergeOptions,
	userDisabled []types.LinterName,
) ([]Change, []types.LinterName, []types.LinterName, []types.LinterName, error) {
	desired := renderDesired(env, options, working, userDisabled)

	strategies := StrategiesFor(MergeOptions{
		ForceSettings: options.ForceSettings,
		Pragmatic:     options.Pragmatic,
	})

	plan := PlanDesired(working, desired, strategies)

	overlayChanges, suppressed := planDisableOverlay(working, sidecar, env)
	plan = append(plan, overlayChanges...)
	plan = append(plan, closingPlans(working, desired, overlayChanges, env)...)

	sortChanges(plan)

	if err := ValidatePlan(plan); err != nil {
		return nil, nil, nil, nil, err
	}

	return plan, suppressed, desired.CycleSuppressed, desired.Unsupported, nil
}

// Report renders a human-readable plan summary.
func (r *ConvergeResult) Report() string {
	total := len(r.NormalizerChanges) + len(r.Plan)

	if total == 0 {
		return "config already converged"
	}

	return "would apply " + strconv.Itoa(total) + " changes (" + strconv.Itoa(len(r.Plan)) + " planned, " +
		strconv.Itoa(len(r.NormalizerChanges)) + " normalized)"
}
