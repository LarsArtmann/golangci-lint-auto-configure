package linter

import (
	"slices"
	"sort"

	"github.com/larsartmann/golangci-lint-auto-configure/pkg/constants"
	"github.com/larsartmann/golangci-lint-auto-configure/pkg/types"
)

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
