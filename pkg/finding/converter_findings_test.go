package finding

import (
	"errors"
	"testing"

	finding "github.com/larsartmann/go-finding"
	"github.com/larsartmann/golangci-lint-auto-configure/pkg/constants"
	"github.com/larsartmann/golangci-lint-auto-configure/pkg/types"
)

func assertPositionLine(t *testing.T, findings []finding.Finding, idx, expectedLine int, msg string) {
	t.Helper()

	if findings[idx].Position.Line != expectedLine {
		t.Errorf(msg, expectedLine, findings[idx].Position.Line)
	}
}

func TestRecommendationsToFindings(t *testing.T) {
	recommendations := []types.LinterRecommendation{
		{Name: "gosec", Priority: types.LinterPriorityCritical, Reason: "Security scanner"},
		{Name: "funlen", Priority: types.LinterPriorityHigh, Reason: "Long function detector"},
		{Name: "gci", Priority: types.LinterPriorityMedium, Reason: "Import organizer"},
	}

	findings, err := RecommendationsToFindings(recommendations, ".golangci.yml")
	if err != nil {
		t.Fatalf("RecommendationsToFindings failed: %v", err)
	}

	if len(findings) != 3 {
		t.Fatalf("expected 3 findings, got %d", len(findings))
	}

	assertFinding(
		t,
		findings[0],
		RuleIDMissingLinter,
		"gosec",
		finding.SeverityCritical,
		finding.CategorySecurity,
	)
	assertFinding(
		t,
		findings[1],
		RuleIDMissingLinter,
		"funlen",
		finding.SeverityError,
		finding.CategoryComplexity,
	)
	assertFinding(
		t,
		findings[2],
		RuleIDMissingLinter,
		"gci",
		finding.SeverityWarning,
		finding.CategoryStyle,
	)

	for _, f := range findings {
		if f.Position.File != ".golangci.yml" {
			t.Errorf("expected position file .golangci.yml, got %s", f.Position.File)
		}

		if f.Suggestion == "" {
			t.Errorf("expected non-empty suggestion for %v", f.Tags)
		}
	}
}

func TestRecommendationsToFindingsEmpty(t *testing.T) {
	findings, err := RecommendationsToFindings(nil, ".golangci.yml")
	if err != nil {
		t.Fatalf("RecommendationsToFindings failed: %v", err)
	}

	if len(findings) != 0 {
		t.Errorf("expected 0 findings for nil input, got %d", len(findings))
	}
}

func TestFormatterRecommendationsToFindings(t *testing.T) {
	recommendations := []types.FormatterRecommendation{
		{Name: "gofumpt", Priority: types.FormatterPriorityHigh, Reason: "Stricter formatting"},
		{Name: "golines", Priority: types.FormatterPriorityHigh, Reason: "Long line fixer"},
	}

	findings, err := FormatterRecommendationsToFindings(recommendations, ".golangci.yml")
	if err != nil {
		t.Fatalf("FormatterRecommendationsToFindings failed: %v", err)
	}

	if len(findings) != 2 {
		t.Fatalf("expected 2 findings, got %d", len(findings))
	}

	for _, f := range findings {
		assertFinding(
			t,
			f,
			RuleIDMissingFormatter,
			"",
			finding.SeverityError,
			finding.CategoryStyle,
		)
	}

	if len(findings[0].Tags) == 0 || string(findings[0].Tags[0]) != "gofumpt" {
		t.Errorf("expected tag gofumpt, got %v", findings[0].Tags)
	}
}

func TestDeprecatedLintersToFindings(t *testing.T) {
	linters := []types.LinterInfo{
		{Name: "wsl", Description: "Deprecated whitespace linter"},
		{Name: "deadcode", Description: "Removed linter"},
	}

	findings, err := DeprecatedLintersToFindings(linters, ".golangci.yml")
	if err != nil {
		t.Fatalf("DeprecatedLintersToFindings failed: %v", err)
	}

	if len(findings) != 2 {
		t.Fatalf("expected 2 findings, got %d", len(findings))
	}

	assertFinding(
		t,
		findings[0],
		RuleIDDeprecatedLinter,
		"wsl",
		finding.SeverityWarning,
		finding.CategoryMigration,
	)

	if findings[0].Suggestion == "" {
		t.Error("expected non-empty suggestion for deprecated linter")
	}

	if findings[1].Suggestion == "" {
		t.Error("expected non-empty suggestion for removed linter")
	}
}

func TestValidationErrorsToFindings(t *testing.T) {
	errors := []types.ValidationError{
		{Field: "run.timeout", Message: "timeout is required", Line: 5},
		{Field: "version", Message: "must be 2"},
	}

	findings, err := ValidationErrorsToFindings(errors, ".golangci.yml")
	if err != nil {
		t.Fatalf("ValidationErrorsToFindings failed: %v", err)
	}

	if len(findings) != 2 {
		t.Fatalf("expected 2 findings, got %d", len(findings))
	}

	assertFinding(
		t,
		findings[0],
		RuleIDValidationError,
		"run-timeout",
		finding.SeverityError,
		finding.CategoryConfiguration,
	)

	assertPositionLine(t, findings, 0, 5, "expected line %d, got %d")

	assertPositionLine(t, findings, 1, 1, "expected line %d for no-line error (defaults to 1), got %d")
}

func TestErrorsToFindings(t *testing.T) {
	errors := []error{
		errors.New("file not found"),
		errors.New("permission denied"),
	}

	results, err := ErrorsToFindings(errors, "config.yml")
	if err != nil {
		t.Fatalf("ErrorsToFindings failed: %v", err)
	}

	if len(results) != 2 {
		t.Fatalf("expected 2 findings, got %d", len(results))
	}

	for idx, found := range results {
		if found.Rule != RuleIDGenericError {
			t.Errorf("findings[%d]: expected rule %s, got %s", idx, RuleIDGenericError, found.Rule)
		}

		if found.Severity != finding.SeverityError {
			t.Errorf("findings[%d]: expected error severity, got %v", idx, found.Severity)
		}

		if found.Category != finding.CategoryConfiguration {
			t.Errorf("findings[%d]: expected configuration category, got %v", idx, found.Category)
		}

		if found.Position.File != "config.yml" {
			t.Errorf("findings[%d]: expected file config.yml, got %s", idx, found.Position.File)
		}

		if found.Message == "" {
			t.Errorf("findings[%d]: expected non-empty message", idx)
		}
	}
}

func TestErrorsToFindingsEmpty(t *testing.T) {
	findings, err := ErrorsToFindings(nil, "config.yml")
	if err != nil {
		t.Fatalf("ErrorsToFindings failed: %v", err)
	}

	if len(findings) != 0 {
		t.Errorf("expected 0 findings for nil input, got %d", len(findings))
	}
}

func assertFinding(
	t *testing.T,
	f finding.Finding,
	expectedRule string,
	expectedTag string,
	expectedSeverity finding.Severity,
	expectedCategory finding.Category,
) {
	t.Helper()

	if f.Rule != finding.RuleName(expectedRule) {
		t.Errorf("expected rule %q, got %q", expectedRule, f.Rule)
	}

	if expectedTag != "" {
		found := false

		for _, tag := range f.Tags {
			if string(tag) == expectedTag {
				found = true

				break
			}
		}

		if !found {
			t.Errorf("expected tag %q in %v", expectedTag, f.Tags)
		}
	}

	if f.Severity != expectedSeverity {
		t.Errorf("expected severity %v, got %v", expectedSeverity, f.Severity)
	}

	if f.Category != expectedCategory {
		t.Errorf("expected category %v, got %v", expectedCategory, f.Category)
	}

	if f.ToolName != constants.ToolName {
		t.Errorf("expected tool name %q, got %q", constants.ToolName, f.ToolName)
	}

	if f.Message == "" {
		t.Error("expected non-empty message")
	}

	if f.ID == "" {
		t.Error("expected non-empty ID")
	}
}
