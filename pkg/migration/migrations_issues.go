// Copyright (c) 2026 golangci-lint-auto-configure
// SPDX-License-Identifier: Apache-2.0

package migration

// migrateIssuesProperties migrates all issues properties.
func (m *Migrator) migrateIssuesProperties(config *Config, wasV1 bool) int {
	fixes := 0

	if m.migrateIssuesExcludeRules(config) {
		fixes += m.logFixApplied("Migrated 'issues.exclude-rules' to 'linters.exclusions.rules'")
	}

	if m.migrateIssuesExclude(config) {
		fixes += m.logFixApplied("Migrated 'issues.exclude' to 'linters.exclusions.rules'")
	}

	if m.migrateIssuesExcludeDirs(config) {
		fixes += m.logFixApplied("Migrated 'issues.exclude-dirs' to exclusions.paths")
	}

	if m.migrateIssuesExcludeFiles(config) {
		fixes += m.logFixApplied("Migrated 'issues.exclude-files' to exclusions.paths")
	}

	if m.migrateIssuesExcludeUseDefault(config, wasV1) {
		fixes += m.logFixApplied("Migrated 'issues.exclude-use-default' to 'linters.exclusions.presets'")
	}

	if m.migrateIssuesExcludeDirUseDefault(config, wasV1) {
		fixes += m.logFixApplied("Migrated 'issues.exclude-dir-use-default' to exclusions.paths (default directories)")
	}

	flagFixes := m.migrateIssuesFlags(config)
	fixes += flagFixes

	return fixes
}

// migrateIssuesExcludeRules migrates issues.exclude-rules to linters.exclusions.rules.
//
//nolint:exhaustruct // Only partial fields needed for migration
func (m *Migrator) migrateIssuesExcludeRules(config *Config) bool {
	if len(config.ExcludeRules) == 0 {
		return false
	}

	if m.dryRun {
		return true
	}

	for _, rule := range config.ExcludeRules {
		config.Linters.Exclusions.Rules = append(config.Linters.Exclusions.Rules, ExclusionRule(rule))
	}

	config.ExcludeRules = nil

	return true
}

// migrateIssuesExcludeDirs migrates issues.exclude-dirs to exclusions.paths.
func (m *Migrator) migrateIssuesExcludeDirs(config *Config) bool {
	if len(config.ExcludeDirs) == 0 {
		return false
	}

	if m.dryRun {
		return true
	}

	appendUnique(&config.Linters.Exclusions.Paths, config.ExcludeDirs)
	appendUnique(&config.Formatters.Exclusions.Paths, config.ExcludeDirs)
	config.ExcludeDirs = nil

	return true
}

// migrateIssuesExcludeFiles migrates issues.exclude-files to exclusions.paths.
func (m *Migrator) migrateIssuesExcludeFiles(config *Config) bool {
	if len(config.ExcludeFiles) == 0 {
		return false
	}

	if m.dryRun {
		return true
	}

	appendUnique(&config.Linters.Exclusions.Paths, config.ExcludeFiles)
	appendUnique(&config.Formatters.Exclusions.Paths, config.ExcludeFiles)
	config.ExcludeFiles = nil

	return true
}

// appendUnique appends items to target, skipping entries already present.
func appendUnique(target *[]string, items []string) {
	seen := make(map[string]bool, len(*target)+len(items))
	for _, existing := range *target {
		seen[existing] = true
	}

	for _, item := range items {
		if seen[item] {
			continue
		}

		seen[item] = true
		*target = append(*target, item)
	}
}

// excludeRulePathAllGo is the path criterion the migration guide prescribes
// for exclusion rules converted from the plain 'issues.exclude' list.
const excludeRulePathAllGo = `(.+)\.go$`

// migrateIssuesExclude migrates the plain 'issues.exclude' regex list to
// 'linters.exclusions.rules' entries (path-anchored, per the upstream migration
// guide), folding v1's case-insensitive default into a (?i) prefix.
func (m *Migrator) migrateIssuesExclude(config *Config) bool {
	if len(config.Exclude) == 0 && config.ExcludeCaseSensitive == TriStateUnspecified {
		return false
	}

	if m.dryRun {
		return true
	}

	caseInsensitive := config.ExcludeCaseSensitive != TriStateEnabled

	config.Linters.Exclusions.Rules = appendExcludeRules(
		config.Linters.Exclusions.Rules, config.Exclude, caseInsensitive,
	)

	config.Exclude = nil
	config.ExcludeCaseSensitive = TriStateUnspecified

	return true
}

// appendExcludeRules converts the plain v1 'issues.exclude' regex list into
// path-anchored exclusion rules, skipping rules that already exist.
func appendExcludeRules(rules []ExclusionRule, patterns []string, caseInsensitive bool) []ExclusionRule {
	seen := make(map[string]bool, len(rules))

	for _, rule := range rules {
		seen[rule.Path+"\x00"+rule.Text] = true
	}

	for _, pattern := range patterns {
		text := pattern
		if caseInsensitive {
			text = "(?i)" + pattern
		}

		key := excludeRulePathAllGo + "\x00" + text
		if seen[key] {
			continue
		}

		seen[key] = true

		rules = append(rules, ExclusionRule{Path: excludeRulePathAllGo, Text: text})
	}

	return rules
}

// migrateIssuesExcludeUseDefault migrates 'issues.exclude-use-default' to the
// four v2 exclusion presets that supersede the v1 default exclusions. An
// explicit v1 `false` opted out of the defaults, so it converts to no presets.
// A v1 config without the key had the defaults active (v1 default true), so
// genuine v1 configs get the presets even when the key is absent.
func (m *Migrator) migrateIssuesExcludeUseDefault(config *Config, wasV1 bool) bool {
	if config.ExcludeUseDefault == TriStateUnspecified && !wasV1 {
		return false
	}

	defaultsActive := wasV1 && config.ExcludeUseDefault != TriStateDisabled
	if defaultsActive && !m.dryRun {
		mergeDefaultExclusionPresets(&config.Linters.Exclusions.Presets)
	}

	if m.dryRun {
		return true
	}

	config.ExcludeUseDefault = TriStateUnspecified

	return true
}

// migrateIssuesExcludeDirUseDefault migrates 'issues.exclude-dir-use-default'
// to the default directory exclusions the guide prescribes. Explicit v1
// `false` opted out; genuine v1 configs without the key had the defaults
// active, mirroring migrateIssuesExcludeUseDefault.
func (m *Migrator) migrateIssuesExcludeDirUseDefault(config *Config, wasV1 bool) bool {
	if config.ExcludeDirUseDefault == TriStateUnspecified && !wasV1 {
		return false
	}

	defaultsActive := wasV1 && config.ExcludeDirUseDefault != TriStateDisabled
	if defaultsActive && !m.dryRun {
		mergeDefaultExcludeDirs(config)
	}

	if m.dryRun {
		return true
	}

	config.ExcludeDirUseDefault = TriStateUnspecified

	return true
}

// migrateRunSkipDirsUseDefault migrates 'run.skip-dirs-use-default' (deprecated
// in v1.57.0 in favor of exclude-dir-use-default, itself removed in v2) to the
// same default directory exclusions.
func (m *Migrator) migrateRunSkipDirsUseDefault(config *Config, wasV1 bool) bool {
	if config.Run.SkipDirsUseDefault == TriStateUnspecified && !wasV1 {
		return false
	}

	defaultsActive := wasV1 && config.Run.SkipDirsUseDefault != TriStateDisabled
	if defaultsActive && !m.dryRun {
		mergeDefaultExcludeDirs(config)
	}

	if m.dryRun {
		return true
	}

	config.Run.SkipDirsUseDefault = TriStateUnspecified

	return true
}

// mergeDefaultExclusionPresets unions the four v2 exclusion presets (the v1
// default exclusions) into the existing preset list without duplicates.
func mergeDefaultExclusionPresets(presets *[]string) {
	defaults := []string{"comments", "common-false-positives", "legacy", "std-error-handling"}

	existing := make(map[string]bool, len(*presets)+len(defaults))
	for _, preset := range *presets {
		existing[preset] = true
	}

	for _, preset := range defaults {
		if existing[preset] {
			continue
		}

		existing[preset] = true
		*presets = append(*presets, preset)
	}
}

// mergeDefaultExcludeDirs unions the default directory exclusions prescribed by
// the migration guide into both linter and formatter exclusion paths.
func mergeDefaultExcludeDirs(config *Config) {
	defaults := []string{"third_party$", "builtin$", "examples$"}
	appendUnique(&config.Linters.Exclusions.Paths, defaults)
	appendUnique(&config.Formatters.Exclusions.Paths, defaults)
}

// migrateIssuesFlags migrates deprecated boolean flags.
func (m *Migrator) migrateIssuesFlags(config *Config) int {
	if m.dryRun {
		return m.countIssuesFlags(config)
	}

	fixes := m.clearIssuesFlags(config)

	return fixes
}

func (m *Migrator) countIssuesFlags(config *Config) int {
	if config.ExcludeRulesUseDefault != TriStateUnspecified {
		return 1
	}

	return 0
}

func (m *Migrator) clearIssuesFlags(config *Config) int {
	if config.ExcludeRulesUseDefault != TriStateUnspecified {
		config.ExcludeRulesUseDefault = TriStateUnspecified

		return 1
	}

	return 0
}
