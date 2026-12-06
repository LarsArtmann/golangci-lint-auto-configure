package types

// HealthSeverity represents the severity of a configuration health issue.
type HealthSeverity int

const (
	HealthSeverityCritical HealthSeverity = iota
	HealthSeverityWarning
	HealthSeverityInfo
)

func (s HealthSeverity) String() string {
	switch s {
	case HealthSeverityCritical:
		return "CRITICAL"
	case HealthSeverityWarning:
		return "WARNING"
	case HealthSeverityInfo:
		return "INFO"
	default:
		return "UNKNOWN"
	}
}

// HealthIssue represents a structural health issue found in a config.
type HealthIssue struct {
	Severity   HealthSeverity
	Rule       string
	Message    string
	Field      string
	Suggestion string `json:",omitempty"`
	Line       int    `json:",omitempty"`
}

// ConfigHealth represents the structural health assessment of a config.
type ConfigHealth struct {
	Issues []HealthIssue
}

// IsHealthy returns true if no critical or warning issues were found.
func (h *ConfigHealth) IsHealthy() bool {
	for _, issue := range h.Issues {
		if issue.Severity <= HealthSeverityWarning {
			return false
		}
	}

	return true
}

// CriticalIssues returns only critical-severity issues.
func (h *ConfigHealth) CriticalIssues() []HealthIssue {
	return filterHealthIssues(h.Issues, HealthSeverityCritical)
}

// WarningIssues returns only warning-severity issues.
func (h *ConfigHealth) WarningIssues() []HealthIssue {
	return filterHealthIssues(h.Issues, HealthSeverityWarning)
}

func filterHealthIssues(issues []HealthIssue, severity HealthSeverity) []HealthIssue {
	var filtered []HealthIssue

	for _, issue := range issues {
		if issue.Severity == severity {
			filtered = append(filtered, issue)
		}
	}

	return filtered
}

// IssuesByRule returns all issues matching the given rule name.
func (h *ConfigHealth) IssuesByRule(rule string) []HealthIssue {
	var filtered []HealthIssue

	for _, issue := range h.Issues {
		if issue.Rule == rule {
			filtered = append(filtered, issue)
		}
	}

	return filtered
}

// HasRule returns true if any issue matches the given rule name.
func (h *ConfigHealth) HasRule(rule string) bool {
	for _, issue := range h.Issues {
		if issue.Rule == rule {
			return true
		}
	}

	return false
}

// CountBySeverity returns the number of issues with the given severity.
func (h *ConfigHealth) CountBySeverity(severity HealthSeverity) int {
	count := 0

	for _, issue := range h.Issues {
		if issue.Severity == severity {
			count++
		}
	}

	return count
}
