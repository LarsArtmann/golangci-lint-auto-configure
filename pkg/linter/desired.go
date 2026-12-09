package linter

import (
	"github.com/larsartmann/golangci-lint-auto-configure/pkg/constants"
	"github.com/larsartmann/golangci-lint-auto-configure/pkg/types"
)

// DesiredConfig is the desired state the policy table renders for one
// environment: the complete linter/formatter sets, their settings, and the
// structural defaults. Pure data — rendering is deterministic and contains no
// I/O, so the same (policy, env) pair always renders identically.
type DesiredConfig struct {
	// EnableLinters is the desired linters.enable set (sorted).
	EnableLinters []types.LinterName
	// EnableFormatters is the desired formatters.enable set (canonical order).
	EnableFormatters []types.FormatterName
	// LinterSettings maps each desired linter to its valid settings blocks.
	LinterSettings map[types.LinterName][]types.VersionedSettings
	// FormatterSettings maps each desired formatter to its settings blocks.
	FormatterSettings map[types.FormatterName][]types.VersionedSettings
	// LinterExclusionPaths are the static default exclusion paths.
	LinterExclusionPaths []string
	// FormatterExclusionPaths are the static formatter exclusion paths.
	FormatterExclusionPaths []string
	// GeneratedExclusionPaths are the env-detected generated-file patterns.
	GeneratedExclusionPaths []string
	// ExclusionRules are the default test-file exclusion rules.
	ExclusionRules []types.ExclusionRuleConfig
	// RunDefaults are the run-section defaults the tool enforces.
	RunDefaults RunDefaults
	// IssuesDefaults are the issues-section defaults.
	IssuesDefaults IssuesDefaults
	// Unsupported lists recommendable linters the detected binary cannot
	// name (plugin linters absent from stock builds). They are deliberately
	// NOT rendered — an enable entry the binary rejects makes the whole
	// config unloadable — and surfaced so the caller can report the gap.
	// Empty when the binary could not be probed (fail open).
	Unsupported []types.LinterName
	// CycleSuppressed lists otherwise-recommendable linters the renderer
	// declined because the audit ledger shows the tool auto-enabled them
	// before and the user has since removed them: re-adding would recreate
	// the observed remove/re-add loop. Surfaced so the fixer can offer the
	// durable never-enable sidecar entry.
	CycleSuppressed []types.LinterName
}

// RunDefaults mirrors the run-section values the tool injects.
type RunDefaults struct {
	Timeout             string
	Go                  string // major.minor, "" when the local Go is unknown
	BuildTags           []string
	AllowParallelRunner bool
	AllowSerialRunner   bool
	IssuesExitCode      int
}

// IssuesDefaults mirrors the issues-section values the tool injects.
type IssuesDefaults struct {
	MaxIssuesPerLinter int
	MaxSameIssues      int
}

// Desired renders the desired configuration for the environment. This is the
// pure heart of the reconciler: policy (the table) + environment (facts) in,
// desired state out. No I/O, no mutation of package data, fully deterministic.
func Desired(env Env, options ...DesiredOption) DesiredConfig {
	request := newDesiredRequest(env)

	for _, apply := range options {
		apply(&request)
	}

	enabled, unsupported, cycleSuppressed := renderEnableSet(request)
	formatters := renderFormatterSet(request)
	enabled = dropSuperseded(enabled, formatters)

	return DesiredConfig{
		EnableLinters:           enabled,
		Unsupported:             unsupported,
		CycleSuppressed:         cycleSuppressed,
		EnableFormatters:        formatters,
		LinterSettings:          renderLinterSettings(request),
		FormatterSettings:       renderFormatterSettings(request),
		LinterExclusionPaths:    append([]string{}, constants.DefaultLinterExclusionPaths...),
		FormatterExclusionPaths: append([]string{}, constants.DefaultFormatterExclusionPaths...),
		GeneratedExclusionPaths: append([]string{}, env.Generated...),
		ExclusionRules:          append([]types.ExclusionRuleConfig{}, constants.DefaultExclusionRules...),
		RunDefaults:             renderRunDefaults(env, request),
		IssuesDefaults: IssuesDefaults{
			MaxIssuesPerLinter: constants.DefaultMaxIssuesPerLinter,
			MaxSameIssues:      constants.DefaultMaxSameIssues,
		},
	}
}

func newDesiredRequest(env Env) desiredRequest {
	return desiredRequest{
		pragmatic:         false,
		minPriority:       types.LinterPriorityOptional,
		tool:              env.Tool,
		localGo:           env.LocalGo,
		projectGo:         env.ProjectGo,
		envTech:           env.UsesTech,
		analyzerEnabled:   env.AnalyzerEnabled,
		binaryKnown:       env.BinaryKnown,
		cycleSuppressed:   nil,
		neverEnable:       nil,
		userEnabled:       map[types.LinterName]bool{},
		userDisabled:      map[types.LinterName]bool{},
		enabledFormatters: []types.FormatterName{},
	}
}

// DerivedMinToolVersion returns the oldest golangci-lint version that can
// LOAD a config rendered with these settings: the maximum Since over every
// rendered VersionedSettings block. Zero means "no constraint" (no rendered
// block carries a version floor).
func (d DesiredConfig) DerivedMinToolVersion() types.GolangciVersion {
	var minimum types.GolangciVersion

	for _, blocks := range d.LinterSettings {
		for _, block := range blocks {
			if block.Since.IsZero() {
				continue
			}

			if minimum.IsZero() || block.Since.Compare(minimum) > 0 {
				minimum = block.Since
			}
		}
	}

	return minimum
}
