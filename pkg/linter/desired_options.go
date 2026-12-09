package linter

import "github.com/larsartmann/golangci-lint-auto-configure/pkg/types"

// DesiredOption customizes the render. Options are the renderer's only
// inputs beyond (policy, env) — they carry user intent (pragmatic opt-out,
// priority threshold), never environment facts.
type DesiredOption func(*desiredRequest)

type desiredRequest struct {
	pragmatic         bool
	minPriority       types.LinterPriority
	tool              types.GolangciVersion
	localGo           types.GoVersion
	projectGo         types.GoVersion
	envTech           func(string) bool
	analyzerEnabled   map[types.LinterName]bool
	binaryKnown       map[types.LinterName]bool
	userEnabled       map[types.LinterName]bool
	userDisabled      map[types.LinterName]bool
	cycleSuppressed   map[types.LinterName]bool
	neverEnable       func(types.LinterName) bool
	enabledFormatters []types.FormatterName
}

// WithUserEnabled seeds the observed config's own enable list (the
// never-auto-enable tier renders settings only for manually enabled
// linters).
func WithUserEnabled(names []types.LinterName) DesiredOption {
	return func(r *desiredRequest) {
		r.userEnabled = make(map[types.LinterName]bool, len(names))
		for _, name := range names {
			r.userEnabled[name] = true
		}
	}
}

// WithUserDisabled seeds the observed config's disable list MINUS its enable
// list (a linter present in both is an enable-wins conflict resolved by the
// plan, not a user disable). The renderer never recommends a linter the user
// explicitly disabled.
func WithUserDisabled(names []types.LinterName) DesiredOption {
	return func(r *desiredRequest) {
		r.userDisabled = make(map[types.LinterName]bool, len(names))
		for _, name := range names {
			r.userDisabled[name] = true
		}
	}
}

// WithCycleSuppressed seeds the audit ledger's previously-auto-enabled set
// (linters the TOOL once added and the user has since removed). The renderer
// declines to recommend them again — re-adding would recreate the exact
// remove/re-add loop the ledger observed — and reports each decline so the
// fixer can offer the durable never-enable sidecar entry. A user's manual
// re-enable wins over the suppression.
func WithCycleSuppressed(names []types.LinterName) DesiredOption {
	return func(r *desiredRequest) {
		r.cycleSuppressed = make(map[types.LinterName]bool, len(names))
		for _, name := range names {
			r.cycleSuppressed[name] = true
		}
	}
}

// WithPragmatic drops the pragmatic-noise tier from the enable set.
func WithPragmatic(pragmatic bool) DesiredOption {
	return func(r *desiredRequest) { r.pragmatic = pragmatic }
}

// WithNeverEnable seeds the sidecar's never-enable predicate, the strongest
// protection signal. Beyond blocking every recommendation, it silences the
// unsupported-recommendation advisory: a repo that declared a linter
// off-limits should not hear about it on every configure run.
func WithNeverEnable(neverEnable func(types.LinterName) bool) DesiredOption {
	return func(r *desiredRequest) { r.neverEnable = neverEnable }
}

// WithMinPriority only recommends linters at or above the given priority
// (the configure command's priority threshold).
func WithMinPriority(priority types.LinterPriority) DesiredOption {
	return func(r *desiredRequest) { r.minPriority = priority }
}

// WithEnvTool pins the tool version for validity gating (defaults to env.Tool).
func WithEnvTool(tool types.GolangciVersion) DesiredOption {
	return func(r *desiredRequest) { r.tool = tool }
}

// WithLocalGo pins the local Go version for run.go rendering.
func WithLocalGo(version types.GoVersion) DesiredOption {
	return func(r *desiredRequest) { r.localGo = version }
}
