package linter

import (
	"slices"
	"sort"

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

// renderEnableSet computes the desired linters.enable: every recommendable
// record whose validity interval contains the tool version, whose language
// interval contains the project's Go, whose gate passes, and which the tier
// and priority filters admit. Records the detected binary cannot name are
// withheld and reported as unsupported instead of rendered.
func renderEnableSet(request desiredRequest) ([]types.LinterName, []types.LinterName, []types.LinterName) {
	var enabled, unsupported, cycleSuppressed []types.LinterName

	for _, record := range constants.LinterPolicies {
		if !shouldRender(record, request) {
			// A record that passes every other gate but fails the capability
			// probe is a recommendation the caller should hear about.
			if capabilityBlocked(record, request) {
				unsupported = append(unsupported, record.Name)
			}

			continue
		}

		// The ledger observed this linter being auto-enabled and then removed
		// by the user; recommending it again recreates that loop. A manual
		// re-enable (userEnabled) is the user changing their mind and wins.
		if request.cycleSuppressed[record.Name] && !request.userEnabled[record.Name] {
			cycleSuppressed = append(cycleSuppressed, record.Name)

			continue
		}

		enabled = append(enabled, record.Name)
	}

	slices.Sort(enabled)
	slices.Sort(unsupported)
	slices.Sort(cycleSuppressed)

	return enabled, unsupported, cycleSuppressed
}

// dropSuperseded removes linters superseded by a desired formatter (the
// RedundancyRelations table: lll dies with golines, gofmt with gofumpt). The
// desired state must be self-consistent in ONE round: recommending `lll`
// while also recommending `golines` produces a config the very next detect
// reports as stale — a permanent detect/repair convergence loop (2026-10-17
// BuildFlow incident). Cleanup of ALREADY-OBSERVED superseded entries stays
// in RemoveRedundancies; this filters the recommendation itself.
func dropSuperseded(enabled []types.LinterName, formatters []types.FormatterName) []types.LinterName {
	formatterSet := types.NewSet(formatters...)
	filtered := make([]types.LinterName, 0, len(enabled))

	for _, name := range enabled {
		superseded := false

		for _, relation := range constants.RedundanciesFor(name) {
			if formatterSet.Contains(relation.Superseder) {
				superseded = true

				break
			}
		}

		if !superseded {
			filtered = append(filtered, name)
		}
	}

	return filtered
}

// capabilityBlocked reports whether the ONLY thing keeping a record out of
// the render is the capability probe: a binary that cannot name the linter.
// It is shouldRender with the capability gate lifted, so every other
// suppression reason (tier, priority, user intent, never-enable, tech gate,
// version/language interval, retired records) is honoured identically —
// hand-listing them here drifted: removed v1 linters (deadcode, golint,
// gomnd, ...) were reported as "unsupported plugin recommendations" because
// the copy forgot the retirement and interval gates.
func capabilityBlocked(record types.LinterPolicy, request desiredRequest) bool {
	if len(request.binaryKnown) == 0 || request.binaryKnown[record.Name] {
		return false
	}

	// A manual enable of an unknown linter is the heal normalizer's job
	// (removal + audit), not a tool recommendation.
	if request.userEnabled[record.Name] {
		return false
	}

	ungated := request
	ungated.binaryKnown = nil

	return shouldRender(record, ungated)
}

// neverEnabled reports whether the sidecar's never-enable section covers the
// linter. No sidecar means no predicate: nothing is suppressed.
func neverEnabled(request desiredRequest, name types.LinterName) bool {
	return request.neverEnable != nil && request.neverEnable(name)
}

// shouldRender evaluates one record against the user's declared intent and
// the environment. Zero tool version fails validity checks open (an unknown
// tool gates nothing) — the same conservative behavior the categorizer
// applies today.
func shouldRender(record types.LinterPolicy, request desiredRequest) bool {
	return intentAdmits(record, request) &&
		environmentAdmits(record, request) &&
		gateOpens(record.Gate, request)
}

// intentAdmits applies the management tier and the user's declared intent:
// tier, retirement, user disable, sidecar never-enable, priority threshold.
func intentAdmits(record types.LinterPolicy, request desiredRequest) bool {
	if !tierAdmits(record, request) {
		return false
	}

	// A retired record (a linter upstream renamed, deprecated or removed) is
	// never a recommendation: the deprecation sweep rewrites or drops it in
	// the OBSERVED config, so recommending it fights that sweep. It also
	// matters on a fail-open probe (empty binary vocabulary), where the
	// capability gate is lifted and the dead v1 names would otherwise be
	// written into a config golangci-lint refuses to load ("unknown
	// linters").
	if record.Retired() {
		return false
	}

	// A linter the user explicitly disabled is never recommended back — the
	// disable list is user intent, not an omission (legacy user-disable
	// filter; enable/disable conflicts are resolved by the plan instead).
	if request.userDisabled[record.Name] {
		return false
	}

	// The sidecar's never-enable section is the strongest protection signal:
	// the linter is not recommended, not even as a withheld advisory (the
	// ADR-017 contract — the renderer and the enforcement overlay both
	// honour it).
	if neverEnabled(request, record.Name) {
		return false
	}

	return record.Priority <= request.minPriority
}

// environmentAdmits applies the environment facts: what the binary already
// runs, what it can name, and whether the linter exists for this tool/Go
// version.
func environmentAdmits(record types.LinterPolicy, request desiredRequest) bool {
	// Linters the binary already enables are never re-rendered: writing them
	// would churn every config for no behavioral change.
	if request.analyzerEnabled[record.Name] {
		return false
	}

	// The capability gate: a linter the detected binary cannot name would
	// make the whole config unloadable ("unknown linters"), so it is never
	// written. An unprobed binary (empty set) fails open — an unknown binary
	// gates nothing.
	if len(request.binaryKnown) > 0 && !request.binaryKnown[record.Name] {
		return false
	}

	if !record.ValidTool.IsUnbounded() && !record.ValidTool.Contains(request.tool) {
		return false
	}

	// An unknown project Go fails the language gate open: language relevance
	// must not suppress recommendations the tool cannot assess.
	if !record.Lang.IsUnbounded() && !projectGoOf(request).IsZero() && !record.Lang.Contains(projectGoOf(request)) {
		return false
	}

	return true
}

func tierAdmits(record types.LinterPolicy, request desiredRequest) bool {
	switch record.Tier.Kind {
	case types.TierDisabled, types.TierNeverAutoEnable:
		return false
	case types.TierPragmaticNoise:
		return !request.pragmatic
	case types.TierRecommendable:
		return true
	default:
		return false
	}
}

func gateOpens(gate types.Gate, request desiredRequest) bool {
	if gate.Kind != types.GateRequiresTech {
		return true
	}

	return techAvailable(request, gate.Tech)
}

func techAvailable(request desiredRequest, tech string) bool {
	return request.envTech == nil || request.envTech(tech)
}

func projectGoOf(request desiredRequest) types.GoVersion {
	return request.projectGo
}

func renderFormatterSet(request desiredRequest) []types.FormatterName {
	ordered := make([]types.FormatterName, 0, len(constants.FormatterOrder))

	for _, name := range constants.FormatterOrder {
		record, known := constants.FormatterPolicyRecord(name)
		if !known {
			continue
		}

		if !record.Core {
			continue
		}

		if record.Gate.Kind == types.GateRequiresTech && !techAvailable(request, record.Gate.Tech) {
			continue
		}

		ordered = append(ordered, name)
	}

	return ordered
}

// renderLinterSettings collects the version-valid settings blocks of every
// rendered linter. This is the data min-version DERIVES from: the maximum
// Since over rendered blocks is the oldest tool that can load the config.
func renderLinterSettings(request desiredRequest) map[types.LinterName][]types.VersionedSettings {
	settings := make(map[types.LinterName][]types.VersionedSettings)

	for _, record := range constants.LinterPolicies {
		if !settingsApply(record, request) {
			continue
		}

		valid := make([]types.VersionedSettings, 0, len(record.Settings))

		for _, block := range record.Settings {
			if !block.Since.IsZero() && !request.tool.IsZero() && block.Since.Compare(request.tool) > 0 {
				continue
			}

			valid = append(valid, block)
		}

		if len(valid) > 0 {
			settings[record.Name] = valid
		}
	}

	return settings
}

// settingsApply decides whether a record's curated settings render. Settings
// ride with the linters the FIXER manages: the user's own enables and the
// renderer's additions. Linters the binary enables by default (without a
// config entry) keep stock behavior, and never-auto-enable linters receive
// settings only when the USER enabled them manually.
func settingsApply(record types.LinterPolicy, request desiredRequest) bool {
	if len(record.Settings) == 0 {
		return false
	}

	// Settings for a linter the binary cannot name ride along with an
	// unloadable config — gated exactly like the enable entry, including
	// user-enables (after the heal normalizer ran, those are gone anyway).
	if len(request.binaryKnown) > 0 && !request.binaryKnown[record.Name] {
		return false
	}

	switch record.Tier.Kind {
	case types.TierDisabled:
		return false
	case types.TierNeverAutoEnable:
		return request.userEnabled[record.Name]
	case types.TierPragmaticNoise:
		if request.pragmatic && !request.userEnabled[record.Name] {
			return false
		}
	case types.TierRecommendable:
	}

	// Only fixer-managed linters receive settings: user-enables plus the
	// renderer's additions. Binary-default linters keep stock behavior.
	if !request.userEnabled[record.Name] && request.analyzerEnabled[record.Name] {
		return false
	}

	// Settings ride with the fixer-managed set: user enables ALWAYS get
	// their settings (the legacy injection contract — the priority threshold
	// gates recommendations, not injection), and every linter the renderer
	// adds comes pre-filtered through shouldRender.
	return request.userEnabled[record.Name] || shouldRender(record, request)
}

func renderFormatterSettings(request desiredRequest) map[types.FormatterName][]types.VersionedSettings {
	settings := make(map[types.FormatterName][]types.VersionedSettings)

	for _, name := range renderFormatterSet(request) {
		record, known := constants.FormatterPolicyRecord(name)
		if !known || len(record.Settings) == 0 {
			continue
		}

		settings[name] = append([]types.VersionedSettings{}, record.Settings...)
	}

	return settings
}

func renderRunDefaults(env Env, request desiredRequest) RunDefaults {
	defaults := RunDefaults{
		Timeout:             constants.DefaultTimeout,
		Go:                  request.localGo.String(),
		BuildTags:           constants.GoExperimentTagsFor(env.LocalGo.String()),
		AllowParallelRunner: true,
		AllowSerialRunner:   true,
		IssuesExitCode:      1,
	}

	// The run.go cap: a local Go newer than the binary's build Go is capped
	// (golangci-lint refuses newer run.go values outright).
	if !request.localGo.IsZero() && !env.ToolBuildGo.IsZero() && request.localGo.Compare(env.ToolBuildGo) > 0 {
		defaults.Go = env.ToolBuildGo.String()
	}

	sort.Strings(defaults.BuildTags)

	return defaults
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
