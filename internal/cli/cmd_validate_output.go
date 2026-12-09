package cli

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"os"

	"charm.land/log/v2"
	errorfamily "github.com/larsartmann/go-error-family"
	finding "github.com/larsartmann/go-finding"
	"github.com/larsartmann/golangci-lint-auto-configure/pkg/constants"
	apperrors "github.com/larsartmann/golangci-lint-auto-configure/pkg/errors"
	appfinding "github.com/larsartmann/golangci-lint-auto-configure/pkg/finding"
	"github.com/larsartmann/golangci-lint-auto-configure/pkg/types"
	autoconfigure "github.com/larsartmann/linter-autoconfigure-sdk"
)

func logHealthIssues(logger *log.Logger, health *types.ConfigHealth) {
	logger.Warnf("⚠️  Config health check found issues:")

	for _, issue := range health.CriticalIssues() {
		logger.Errorf("  🔴 [%s] %s (%s)", issue.Severity, issue.Message, issue.Rule)
	}

	for _, issue := range health.WarningIssues() {
		logger.Warnf("  🟡 [%s] %s (%s)", issue.Severity, issue.Message, issue.Rule)
	}

	for _, issue := range health.Issues {
		if issue.Severity == types.HealthSeverityInfo {
			logger.Infof("  ℹ️  [%s] %s (%s)", issue.Severity, issue.Message, issue.Rule)
		}
	}

	logger.Warnf("  Suggestions:")

	for _, issue := range health.Issues {
		if issue.Suggestion != "" {
			logger.Warnf("    - %s: %s", issue.Rule, issue.Suggestion)
		}
	}
}

func outputHealthSARIF(health *types.ConfigHealth, configFile string, logger *log.Logger) error {
	report := finding.NewReport(finding.ToolInfo{
		Name:    constants.ToolName,
		Version: Version,
	})

	report.AddFindings(healthIssuesToFindings(health, configFile, logger))
	report.ComputeSummary()

	sarif, err := report.ToSARIF()
	if err != nil {
		return errorfamily.WrapCorruption(err, "validate.sarif_health",
			"failed to generate SARIF")
	}

	var raw jsontext.Value = sarif

	pretty, err := json.Marshal(
		raw,
		jsontext.WithIndentPrefix(""),
		jsontext.WithIndent("  "),
		json.Deterministic(true),
	)
	if err != nil {
		return errorfamily.WrapCorruption(err, "validate.sarif_format_health",
			"failed to format SARIF")
	}

	_, err = os.Stdout.Write(pretty)
	if err != nil {
		return errorfamily.WrapRejection(err, "validate.sarif_write_health",
			"failed to write SARIF output")
	}

	return nil
}

func healthIssuesToFindings(
	health *types.ConfigHealth,
	configFile string,
	logger *log.Logger,
) []finding.Finding {
	result := make([]finding.Finding, 0, len(health.Issues))

	for _, issue := range health.Issues {
		findingObj, err := autoconfigure.FindingFromIssue(
			finding.ToolName(constants.ToolName),
			autoconfigure.ConfigIssue{
				Rule:       finding.RuleName(issue.Rule),
				Message:    issue.Message,
				Severity:   appfinding.SeverityFromHealthSeverity(issue.Severity),
				File:       finding.FilePath(configFile),
				Line:       0,
				Suggestion: issue.Suggestion,
			},
		)
		if err != nil {
			logger.Warnf("⚠️  Failed to build finding for rule %q: %v", issue.Rule, err)

			continue
		}

		result = append(result, findingObj)
	}

	return result
}

func outputValidationSARIF(_ *types.Config, configFile string, errors []error) error {
	report := finding.NewReport(finding.ToolInfo{
		Name:    constants.ToolName,
		Version: Version,
	})

	findings, err := appfinding.ErrorsToFindings(errors, configFile)
	if err != nil {
		return apperrors.WrapClassified(err, "validate.errors_to_findings",
			"failed to convert errors to findings")
	}

	report.AddFindings(findings)
	report.ComputeSummary()

	sarif, sarifErr := report.ToSARIF()
	if sarifErr != nil {
		return errorfamily.WrapCorruptionf(sarifErr, "validate.sarif",
			"failed to generate SARIF")
	}

	var raw jsontext.Value = sarif

	pretty, prettyErr := json.Marshal(
		raw,
		jsontext.WithIndentPrefix(""),
		jsontext.WithIndent("  "),
		json.Deterministic(true),
	)
	if prettyErr != nil {
		return errorfamily.WrapCorruptionf(prettyErr, "validate.sarif_format",
			"failed to format SARIF")
	}

	_, writeErr := os.Stdout.Write(pretty)
	if writeErr != nil {
		return errorfamily.WrapRejectionf(writeErr, "validate.sarif_write",
			"failed to write SARIF output")
	}

	return nil
}
