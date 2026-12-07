package finding

import (
	"testing"

	finding "github.com/larsartmann/go-finding"
	"github.com/larsartmann/golangci-lint-auto-configure/pkg/types"
)

func assertEqualSeverity(t *testing.T, name string, input any, got, expected finding.Severity) {
	t.Helper()

	if got != expected {
		t.Errorf("%s(%v) = %v, want %v", name, input, got, expected)
	}
}

func TestPriorityToSeverity(t *testing.T) {
	tests := []struct {
		input    types.LinterPriority
		expected finding.Severity
	}{
		{types.LinterPriorityCritical, finding.SeverityCritical},
		{types.LinterPriorityHigh, finding.SeverityError},
		{types.LinterPriorityMedium, finding.SeverityWarning},
		{types.LinterPriorityOptional, finding.SeverityInfo},
		{types.LinterPriority(99), finding.SeverityInfo},
	}
	for _, tt := range tests {
		t.Run(tt.input.String(), func(t *testing.T) {
			got := PriorityToSeverity(tt.input)
			assertEqualSeverity(t, "PriorityToSeverity", tt.input, got, tt.expected)
		})
	}
}

func TestFormatterPriorityToSeverity(t *testing.T) {
	tests := []struct {
		input    types.FormatterPriority
		expected finding.Severity
	}{
		{types.FormatterPriorityHigh, finding.SeverityError},
		{types.FormatterPriorityMedium, finding.SeverityWarning},
		{types.FormatterPriorityLow, finding.SeverityInfo},
		{types.FormatterPriority(99), finding.SeverityInfo},
	}
	for _, tt := range tests {
		t.Run(tt.input.String(), func(t *testing.T) {
			got := FormatterPriorityToSeverity(tt.input)
			assertEqualSeverity(t, "FormatterPriorityToSeverity", tt.input, got, tt.expected)
		})
	}
}

func TestLinterCategory(t *testing.T) {
	tests := []struct {
		name     types.LinterName
		expected finding.Category
	}{
		{"gosec", finding.CategorySecurity},
		{"govet", finding.CategoryCorrectness},
		{"errcheck", finding.CategoryCorrectness},
		{"prealloc", finding.CategoryPerformance},
		{"gocyclo", finding.CategoryComplexity},
		{"dupl", finding.CategoryDuplication},
		{"wrapcheck", finding.CategoryErrorHandling},
		{"misspell", finding.CategoryStyle},
		{"paralleltest", finding.CategoryTesting},
		{"exhaustive", finding.CategoryTypeSafety},
		{"sloglint", finding.CategoryStructure},
		{"unknown-linter", finding.CategoryConfiguration},
	}
	for _, tt := range tests {
		t.Run(string(tt.name), func(t *testing.T) {
			got := LinterNameToCategory(tt.name)
			if got != tt.expected {
				t.Errorf("LinterNameToCategory(%s) = %v, want %v", tt.name, got, tt.expected)
			}
		})
	}
}
