package linter

import (
	"github.com/larsartmann/golangci-lint-auto-configure/pkg/constants"
	"github.com/larsartmann/golangci-lint-auto-configure/pkg/types"
)

// NormalizeBadSettingsKeys renames schema-invalid settings keys this tool
// once emitted (constants.KnownBadSettingsKeys). Pure: returns a normalized
// CLONE and the changes; the input is never mutated. When both the bad and
// the good key exist, the good key wins and the bad key is dropped.
func NormalizeBadSettingsKeys(observed *types.Config) (*types.Config, []Change) {
	if len(observed.Linters.Settings) == 0 || len(constants.KnownBadSettingsKeys) == 0 {
		return observed, nil
	}

	normalized := observed.Clone()

	var changes []Change

	for _, linterName := range sortedSettingNames(constants.KnownBadSettingsKeys) {
		raw, exists := normalized.Linters.Settings[linterName]
		if !exists {
			continue
		}

		settings, ok := types.AsSettingsMap(raw)
		if !ok {
			continue
		}

		changes = append(changes, renameBadSettingsKeys(settings, linterName)...)
	}

	if len(changes) == 0 {
		return observed, nil
	}

	return normalized, changes
}

// renameBadSettingsKeys rewrites the schema-invalid keys of one linter's
// settings block in place (the good key wins; the bad key is dropped).
func renameBadSettingsKeys(settings types.SettingsMap, linterName string) []Change {
	keyMap := constants.KnownBadSettingsKeys[linterName]

	changes := make([]Change, 0, len(keyMap))

	for _, badKey := range sortedKeys(keyMap) {
		badValue, hasBad := settings[badKey]
		if !hasBad {
			continue
		}

		delete(settings, badKey)
		changes = append(changes, badKeyChange(settings, linterName, badKey, keyMap[badKey], badValue))
	}

	return changes
}

// badKeyChange rewrites one schema-invalid key: renamed to the good key
// when absent, dropped when the good key is already present.
func badKeyChange(
	settings types.SettingsMap,
	linterName, badKey, goodKey string,
	badValue any,
) Change {
	if _, hasGood := settings[goodKey]; hasGood {
		return Change{
			Path: PathLintersSettings + "." + linterName, Element: badKey,
			Kind: ChangeRemove, From: badValue,
			Reason: "schema-invalid key",
		}
	}

	settings[goodKey] = badValue

	return Change{
		Path: PathLintersSettings + "." + linterName, Element: badKey + "->" + goodKey,
		Kind: ChangeUpdate, From: badValue, To: badValue,
		Reason: "schema-invalid key renamed",
	}
}
