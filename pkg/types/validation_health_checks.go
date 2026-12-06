package types

import (
	"fmt"
	"strings"
)

func (h *ConfigHealth) addIssue(severity HealthSeverity, rule, message, field, suggestion string) {
	h.Issues = append(h.Issues, HealthIssue{
		Severity:   severity,
		Rule:       rule,
		Message:    message,
		Field:      field,
		Suggestion: suggestion,
	})
}

func (h *ConfigHealth) checkDuplicateLinters(cfg *Config) {
	seen := make(map[LinterName]int)
	for _, name := range cfg.Linters.Enable {
		seen[name]++
	}

	for name, count := range seen {
		if count > 1 {
			h.addIssue(
				HealthSeverityCritical,
				RuleDuplicateLinter,
				fmt.Sprintf("Linter %q appears %d times in linters.enable", name, count),
				"linters.enable",
				fmt.Sprintf("Remove duplicate entries of %q from the enable list", name),
			)
		}
	}

	seenDisable := make(map[LinterName]int)
	for _, name := range cfg.Linters.Disable {
		seenDisable[name]++
	}

	for name, count := range seenDisable {
		if count > 1 {
			h.addIssue(
				HealthSeverityWarning,
				RuleDuplicateLinter,
				fmt.Sprintf("Linter %q appears %d times in linters.disable", name, count),
				"linters.disable",
				fmt.Sprintf("Remove duplicate entries of %q from the disable list", name),
			)
		}
	}
}

func (h *ConfigHealth) checkEnableDisableOverlap(cfg *Config) {
	enabledSet := NewSet(cfg.Linters.Enable...)

	for _, name := range cfg.Linters.Disable {
		if enabledSet.Contains(name) {
			h.addIssue(
				HealthSeverityWarning,
				RuleEnableDisableOverlap,
				fmt.Sprintf("Linter %q is in both enable and disable lists", name),
				"linters",
				fmt.Sprintf("Remove %q from one of the lists; prefer using linters.default + enable only", name),
			)
		}
	}
}

func (h *ConfigHealth) checkMissingCriticalLinters(cfg *Config, criticalLinters []LinterName) {
	enabledSet := NewSet(cfg.Linters.Enable...)
	disabledSet := NewSet(cfg.Linters.Disable...)

	for _, name := range criticalLinters {
		if !enabledSet.Contains(name) && !disabledSet.Contains(name) {
			h.addIssue(
				HealthSeverityWarning,
				RuleMissingCriticalLinter,
				fmt.Sprintf("Critical linter %q is not configured (neither enabled nor disabled)", name),
				"linters.enable",
				fmt.Sprintf("Add %q to linters.enable for correctness checking", name),
			)
		}
	}
}

func (h *ConfigHealth) checkV1SyntaxMixing(cfg *Config) {
	if cfg.Version == "2" && len(cfg.LintersSettingsV1) > 0 {
		h.addIssue(
			HealthSeverityWarning,
			RuleV1SyntaxInV2,
			"Config declares version 2 but uses top-level linters-settings (v1 syntax)",
			"linters-settings",
			"Move settings into linters.settings block and remove top-level linters-settings",
		)
	}
}

func (h *ConfigHealth) checkAbsolutePathExclusions(cfg *Config) {
	for _, path := range cfg.Linters.Exclusions.Paths {
		if isAbsolutePath(path) {
			h.addIssue(
				HealthSeverityWarning,
				RuleAbsolutePathExclusion,
				fmt.Sprintf("Absolute path %q in linters.exclusions.paths is non-portable across machines", path),
				"linters.exclusions.paths",
				"Use a relative path or glob pattern instead",
			)
		}
	}

	for _, path := range cfg.Formatters.Exclusions.Paths {
		if isAbsolutePath(path) {
			h.addIssue(
				HealthSeverityWarning,
				RuleAbsolutePathExclusion,
				fmt.Sprintf("Absolute path %q in formatters.exclusions.paths is non-portable across machines", path),
				"formatters.exclusions.paths",
				"Use a relative path or glob pattern instead",
			)
		}
	}
}

func isAbsolutePath(path string) bool {
	return strings.HasPrefix(path, "/") || (len(path) >= 3 && path[1] == ':' && (path[2] == '/' || path[2] == '\\'))
}

func (h *ConfigHealth) checkDuplicateExclusionLinters(cfg *Config) {
	for _, rule := range cfg.Linters.Exclusions.Rules {
		seen := make(map[string]int, len(rule.Linters))
		for _, l := range rule.Linters {
			seen[l]++
		}

		for linter, count := range seen {
			if count > 1 {
				h.addIssue(
					HealthSeverityWarning,
					RuleDuplicateExclusionLinter,
					fmt.Sprintf("Linter %q appears %d times in an exclusion rule (path: %q)", linter, count, rule.Path),
					"linters.exclusions.rules",
					fmt.Sprintf("Remove duplicate entries of %q from the exclusion rule", linter),
				)
			}
		}
	}
}
