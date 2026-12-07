// Copyright (c) 2026 golangci-lint-auto-configure
// SPDX-License-Identifier: Apache-2.0

package migration

// dropNullGosecExcludes removes a gosec.excludes key that only carries null.
func dropNullGosecExcludes(settings map[string]any) int {
	gosec, ok := settings["gosec"].(map[string]any)
	if !ok {
		return 0
	}

	if excludes, exists := gosec["excludes"]; exists && excludes == nil {
		delete(gosec, "excludes")

		return 1
	}

	return 0
}

// migrateForbidigoPatternKey renames the forbidigo.forbid item key p to
// pattern, the v2 name for the same matcher field.
func migrateForbidigoPatternKey(settings map[string]any) int {
	fixes := 0

	forbidigo, ok := settings["forbidigo"].(map[string]any)
	if !ok {
		return 0
	}

	forbid, ok := forbidigo["forbid"].([]any)
	if !ok {
		return 0
	}

	for i, item := range forbid {
		if itemMap, ok := item.(map[string]any); ok {
			if p, exists := itemMap["p"]; exists {
				itemMap["pattern"] = p
				delete(itemMap, "p")

				fixes++
			}
		}

		forbid[i] = item
	}

	return fixes
}

// migrateModernizeDisableValues maps v1 modernize.disable enum values onto
// their v2 spellings, passing unknown values through untouched.
func migrateModernizeDisableValues(settings map[string]any, rules *MigrationRules) int {
	modernize, ok := settings["modernize"].(map[string]any)
	if !ok {
		return 0
	}

	disable, ok := modernize["disable"].([]any)
	if !ok {
		return 0
	}

	mapped, changed := mapModernizeDisableValues(disable, rules)
	if changed > 0 {
		modernize["disable"] = mapped
	}

	return changed
}

// mapModernizeDisableValues rewrites one disable list, reporting the mapped
// list and how many enum values changed; non-string entries drop out, exactly
// as the v1→v2 carry always behaved.
func mapModernizeDisableValues(disable []any, rules *MigrationRules) ([]any, int) {
	mapped := make([]any, 0, len(disable))

	changed := 0

	for _, item := range disable {
		if str, isString := item.(string); isString {
			value, exists := rules.MapModernizeDisable(str)
			if !exists {
				value = str
			} else if value != str {
				changed++
			}

			mapped = append(mapped, value)
		}
	}

	return mapped, changed
}

// migrateSloglintKeyNamingCase maps the v1 sloglint.key-naming-case enum
