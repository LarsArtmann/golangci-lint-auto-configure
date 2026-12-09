package linter

import (
	"github.com/larsartmann/golangci-lint-auto-configure/pkg/constants"
	"github.com/larsartmann/golangci-lint-auto-configure/pkg/types"
)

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
