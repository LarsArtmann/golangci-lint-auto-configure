package finding

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"testing"

	finding "github.com/larsartmann/go-finding"
	"github.com/larsartmann/golangci-lint-auto-configure/pkg/constants"
	"github.com/larsartmann/golangci-lint-auto-configure/pkg/types"
)

func TestAnalysisToReport(t *testing.T) {
	analysis := &types.ConfigAnalysis{
		ConfigPath: ".golangci.yml",
		LinterRecommendations: []types.LinterRecommendation{
			{Name: "gosec", Priority: types.LinterPriorityCritical, Reason: "Security"},
		},
		FormatterRecommendations: []types.FormatterRecommendation{
			{Name: "gofumpt", Priority: types.FormatterPriorityHigh, Reason: "Formatting"},
		},
		DeprecatedLinters: []types.LinterInfo{
			{Name: "wsl", Description: "Deprecated"},
		},
	}

	report, err := AnalysisToReport(analysis, "v0.5.0")
	if err != nil {
		t.Fatalf("AnalysisToReport failed: %v", err)
	}

	if report.Tool.Name != constants.ToolName {
		t.Errorf("expected tool name %s, got %s", constants.ToolName, report.Tool.Name)
	}

	if report.Tool.Version != "v0.5.0" {
		t.Errorf("expected version v0.5.0, got %s", report.Tool.Version)
	}

	if len(report.FindingsSnapshot()) != 3 {
		t.Fatalf("expected 3 findings, got %d", len(report.FindingsSnapshot()))
	}

	assertReportSummaryTotal(t, report, 3)

	if report.Summary.BySeverity[finding.SeverityCritical] != 1 {
		t.Errorf("expected 1 critical in summary, got %d", report.Summary.BySeverity[finding.SeverityCritical])
	}

	if report.Summary.ByCategory[finding.CategorySecurity] != 1 {
		t.Errorf("expected 1 security in summary, got %d", report.Summary.ByCategory[finding.CategorySecurity])
	}
}

func TestAnalysisToSARIF(t *testing.T) {
	analysis := &types.ConfigAnalysis{
		ConfigPath: ".golangci.yml",
		LinterRecommendations: []types.LinterRecommendation{
			{Name: "gosec", Priority: types.LinterPriorityCritical, Reason: "Security"},
			{Name: "funlen", Priority: types.LinterPriorityHigh, Reason: "Long functions"},
		},
	}

	sarifJSON, err := AnalysisToSARIF(analysis, "v0.5.0")
	if err != nil {
		t.Fatalf("AnalysisToSARIF failed: %v", err)
	}

	var sarif map[string]jsontext.Value

	err = json.Unmarshal(sarifJSON, &sarif)
	if err != nil {
		t.Fatalf("SARIF is not valid JSON: %v", err)
	}

	if _, ok := sarif["version"]; !ok {
		t.Error("SARIF missing 'version' field")
	}

	if _, ok := sarif["$schema"]; !ok {
		t.Error("SARIF missing '$schema' field")
	}

	if _, ok := sarif["runs"]; !ok {
		t.Error("SARIF missing 'runs' field")
	}
}

func TestAnalysisToReportEmpty(t *testing.T) {
	analysis := &types.ConfigAnalysis{
		ConfigPath: ".golangci.yml",
	}

	report, err := AnalysisToReport(analysis, "dev")
	if err != nil {
		t.Fatalf("AnalysisToReport failed: %v", err)
	}

	assertReportSummaryTotal(t, report, 0)

	if len(report.FindingsSnapshot()) != 0 {
		t.Errorf("expected 0 findings, got %d", len(report.FindingsSnapshot()))
	}
}

func assertReportSummaryTotal(t *testing.T, report *finding.Report, expected int) {
	t.Helper()

	if report.Summary.Total != expected {
		t.Errorf("expected summary total %d, got %d", expected, report.Summary.Total)
	}
}
