package linter

import (
	"context"
	"encoding/json/v2"

	apperrors "github.com/larsartmann/golangci-lint-auto-configure/pkg/errors"
	"github.com/larsartmann/golangci-lint-auto-configure/pkg/types"
	"golang.org/x/sync/errgroup"
)

// golangciLinterEntry matches the JSON wire format of golangci-lint's linterHelp struct.
// golangci-lint uses lowercase JSON keys for linter fields but capitalized keys for the
// Enabled/Disabled wrapper. This is decoupled from types.LinterInfo (a Report type with
// PascalCase json) to avoid conflicting tag requirements.
type golangciLinterEntry struct {
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Groups      []string `json:"groups,omitempty"`
	Fast        bool     `json:"fast,omitzero"`
	AutoFix     bool     `json:"autoFix,omitzero"`
	Deprecated  bool     `json:"deprecated"`
	Since       string   `json:"since"`
	OriginalURL string   `json:"originalURL"`
}

func (e golangciLinterEntry) toLinterInfo() types.LinterInfo {
	return types.LinterInfo{
		Name:        types.LinterName(e.Name),
		Description: e.Description,
		Groups:      e.Groups,
		Fast:        e.Fast,
		AutoFix:     e.AutoFix,
		Deprecated:  e.Deprecated,
		Since:       e.Since,
		OriginalURL: e.OriginalURL,
	}
}

type golangciLintOutput struct {
	Enabled  []golangciLinterEntry `json:"Enabled"`
	Disabled []golangciLinterEntry `json:"Disabled"`
}

// golangciFormatterEntry matches the JSON wire format of golangci-lint's formatterHelp struct.
type golangciFormatterEntry struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	AutoFix     bool   `json:"autoFix,omitzero"`
}

func (e golangciFormatterEntry) toFormatterInfo() types.FormatterInfo {
	return types.FormatterInfo{
		Name:        types.FormatterName(e.Name),
		Description: e.Description,
		AutoFix:     e.AutoFix,
	}
}

// golangciLintFormattersOutput represents JSON output from golangci-lint formatters command.
type golangciLintFormattersOutput struct {
	Enabled  []golangciFormatterEntry `json:"Enabled"`
	Disabled []golangciFormatterEntry `json:"Disabled"`
}

// parseConfigOutputs runs linter and formatter parsing in parallel using errgroup.
func (a *Analyzer) parseConfigOutputs(
	ctx context.Context,
	configPath string,
) (*golangciLintOutput, *golangciLintFormattersOutput, error) {
	errGroup, ctx := errgroup.WithContext(ctx)

	var (
		linterOutput *golangciLintOutput
		linterErr    error
	)

	errGroup.Go(func() error {
		linterOutput, linterErr = a.parseLintersOutput(ctx, configPath)

		return linterErr
	})

	var formatterOutput *golangciLintFormattersOutput

	errGroup.Go(func() error {
		formatterOutput = a.parseFormattersOutput(ctx, configPath)

		return nil
	})

	if err := errGroup.Wait(); err != nil {
		return nil, nil, err
	}

	return linterOutput, formatterOutput, nil
}

func convertLinters(entries []golangciLinterEntry) []types.LinterInfo {
	result := make([]types.LinterInfo, 0, len(entries))
	for _, e := range entries {
		result = append(result, e.toLinterInfo())
	}

	return result
}

func convertFormatters(entries []golangciFormatterEntry) []types.FormatterInfo {
	result := make([]types.FormatterInfo, 0, len(entries))
	for _, e := range entries {
		result = append(result, e.toFormatterInfo())
	}

	return result
}

func (a *Analyzer) parseLintersOutput(ctx context.Context, configPath string) (*golangciLintOutput, error) {
	lintOutput, err := a.runLintersCommand(ctx, configPath)
	if err != nil {
		return nil, apperrors.NewAnalysisError("failed to run golangci-lint linters", "", err)
	}

	var output golangciLintOutput

	if err := json.Unmarshal(lintOutput, &output); err != nil {
		return nil, apperrors.NewAnalysisError("failed to parse golangci-lint linters JSON output", "", err)
	}

	return &output, nil
}

func (a *Analyzer) parseFormattersOutput(ctx context.Context, configPath string) *golangciLintFormattersOutput {
	formatOutput, err := a.runFormattersCommand(ctx, configPath)
	if err != nil {
		a.logger.Debugf("Formatters analysis skipped: %v", err)

		formatOutput = []byte(`{"Enabled": [], "Disabled": []}`)
	}

	var output golangciLintFormattersOutput

	if err := json.Unmarshal(formatOutput, &output); err != nil {
		a.logger.Debugf("Failed to parse formatters JSON, skipping: %v", err)

		output = golangciLintFormattersOutput{
			Enabled:  []golangciFormatterEntry{},
			Disabled: []golangciFormatterEntry{},
		}
	}

	return &output
}
