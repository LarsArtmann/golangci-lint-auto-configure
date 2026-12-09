package linter

import (
	"github.com/larsartmann/golangci-lint-auto-configure/pkg/constants"
	"github.com/larsartmann/golangci-lint-auto-configure/pkg/types"
)

func planSettings(
	observed *types.Config,
	desired DesiredConfig,
	strategies map[string]MergeStrategy,
) []Change {
	changes := make([]Change, 0, typicalSectionSize)

	changes = append(changes, planSettingsSection(
		PathLintersSettings, observed.Linters.Settings, desiredSettingsToMaps(desired.LinterSettings), strategies,
	)...)
	changes = append(changes, planSettingsSection(
		"formatters.settings",
		observed.Formatters.Settings,
		desiredSettingsToMaps(desired.FormatterSettings),
		strategies,
	)...)

	return changes
}

func desiredSettingsToMaps[T ~string](m map[T][]types.VersionedSettings) map[string]map[string]any {
	out := make(map[string]map[string]any, len(m))
	for name, blocks := range m {
		if len(blocks) == 0 {
			continue
		}

		out[string(name)] = blocks[0].Settings.ToMap()
	}

	return out
}

func planSettingsSection(
	path string,
	observed map[string]any,
	desired map[string]map[string]any,
	strategies map[string]MergeStrategy,
) []Change {
	strategy, ok := strategies[path]
	if !ok {
		strategy = StrategyPreferUser
	}

	changes := make([]Change, 0, len(desired))

	for _, name := range sortedKeys(desired) {
		if change, planned := planSettingsBlock(path, name, observed[name], desired[name], strategy); planned {
			changes = append(changes, change)
		}
	}

	return changes
}

func planSettingsBlock(
	path, name string,
	observedRaw any,
	desiredBlock map[string]any,
	strategy MergeStrategy,
) (Change, bool) {
	if !exists(observedRaw) {
		return missingBlock(path, name, desiredBlock), true
	}

	observedBlock, isMap := types.AsSettingsMap(observedRaw)
	if !isMap || observedBlock.IsEmpty() {
		return Change{
			Path: path, Element: name, Kind: ChangeAdd,
			From: observedRaw, To: desiredBlock, Reason: reasonForStrategy(strategy),
		}, true
	}

	if strategy == StrategyPreferUser {
		return planManagedRefresh(path, name, observedBlock, desiredBlock)
	}

	if strategy == StrategyPreferDesired && !settingsEqual(observedBlock, desiredBlock) {
		return Change{
			Path: path, Element: name, Kind: ChangeUpdate,
			From: observedBlock.Clone(), To: desiredBlock, Reason: "force-settings",
		}, true
	}

	return Change{}, false
}

// planManagedRefresh is the default strategy's one carve-out: a block whose
// canonical hash matches a recorded curated generation is tool-written and
// stale, so it refreshes to the current curated default. Every other
// existing block is user tuning and never moves.
func planManagedRefresh(
	path, name string,
	observedBlock types.SettingsMap,
	desiredBlock map[string]any,
) (Change, bool) {
	if path == PathLintersSettings && constants.IsHistoricalCuratedLinterBlock(name, observedBlock) {
		return Change{
			Path: path, Element: name, Kind: ChangeUpdate,
			From: observedBlock.Clone(), To: desiredBlock,
			Reason: "refreshed-managed-settings",
		}, true
	}

	return Change{}, false // existing non-empty settings are never touched
}

func exists(v any) bool {
	return v != nil
}

func missingBlock(path, name string, desiredBlock map[string]any) Change {
	return Change{
		Path: path, Element: name, Kind: ChangeAdd,
		From: nil, To: desiredBlock, Reason: "safe default settings",
	}
}

func reasonForStrategy(strategy MergeStrategy) string {
	if strategy == StrategyPreferDesired {
		return "force-settings"
	}

	return "safe default settings"
}

func settingsEqual(a types.SettingsMap, b map[string]any) bool {
	return fmtEqual(a.Clone(), b)
}
