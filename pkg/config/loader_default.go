package config

import (
	"context"
	"encoding/json/v2"
	"os/exec"
	"strings"
	"time"

	errorfamily "github.com/larsartmann/go-error-family"
	"github.com/larsartmann/golangci-lint-auto-configure/pkg/constants"
	apperrors "github.com/larsartmann/golangci-lint-auto-configure/pkg/errors"
	"github.com/larsartmann/golangci-lint-auto-configure/pkg/types"
)

// LinterList represents the JSON output from golangci-lint linters command.
type LinterList struct {
	Enabled []struct {
		Name string `json:"name"`
	} `json:"Enabled"`
	Disabled []struct {
		Name string `json:"name"`
	} `json:"Disabled"`
}

// getAllLinterNames fetches all available linter names from golangci-lint.
func (l *Loader) getAllLinterNames(ctx context.Context) ([]types.LinterName, error) {
	ctx, cancel := context.WithTimeout(ctx, LintersTimeout)
	defer cancel() //art-dupl:accept standard context cleanup idiom

	//nolint:gosec // binary name is a constant, not user input
	cmd := exec.CommandContext(ctx, constants.GolangciLintBinaryName, "linters", "--json")

	output, err := cmd.CombinedOutput()
	if err != nil {
		return nil, apperrors.WrapClassified(err, "config.linters_run",
			"failed to run golangci-lint linters")
	}

	var linterList LinterList
	if err := json.Unmarshal(output, &linterList); err != nil {
		return nil, errorfamily.WrapCorruptionf(err, "config.linters_parse",
			"failed to parse golangci-lint linters output (output=%s)", output)
	}

	// Extract all enabled linter names
	var linterNames []types.LinterName
	for _, linter := range linterList.Enabled {
		linterNames = append(linterNames, types.LinterName(linter.Name))
	}

	return linterNames, nil
}

// GetLocalGoVersion returns the locally installed Go version.
// Returns an empty string if the version cannot be determined.
func GetLocalGoVersion(ctx context.Context) string {
	ctx, cancel := context.WithTimeout(ctx, GoVersionTimeout)
	defer cancel()

	output, err := exec.CommandContext(ctx, "go", "version").Output()
	if err != nil {
		return ""
	}

	// Parse output like: go version go1.26.1 darwin/arm64
	parts := strings.FieldsSeq(string(output))
	for part := range parts {
		if strings.HasPrefix(part, "go") && len(part) > 2 {
			// Extract version without "go" prefix: go1.26.1 -> 1.26.1
			return strings.TrimPrefix(part, "go")
		}
	}

	return ""
}

// GoVersionTimeout is the timeout for getting the local Go version.
const GoVersionTimeout = 5 * time.Second

// LintersTimeout is the timeout for fetching available linter names from golangci-lint.
const LintersTimeout = 30 * time.Second

// CreateDefaultConfig creates a default golangci-lint configuration with ALL linters enabled.
// The config includes production-ready defaults: exclusion paths, exclusion rules for test files,
// and the standard issues configuration.
func (l *Loader) CreateDefaultConfig(ctx context.Context) *types.Config {
	allLinters := l.fetchLintersWithFallback(ctx)
	goVersion := l.detectGoVersion(ctx)

	return newDefaultConfig(allLinters, goVersion)
}

func newDefaultConfig(allLinters []types.LinterName, goVersion string) *types.Config {
	return &types.Config{
		Version: types.ConfigVersionV2,
		Run: types.RunConfig{
			Timeout:        "5m",
			Go:             goVersion,
			IssuesExitCode: 1,
			Tests:          true,
		},
		Output: types.OutputConfig{
			Formats: map[string]any{},
		},
		Linters: types.LintersConfig{
			Enable: allLinters,
			Exclusions: types.LintersExclusionsConfig{
				Generated: "lax",
				Rules:     defaultExclusionRules(),
				Paths:     defaultExclusionPaths(),
			},
		},
		Formatters: types.FormattersConfig{
			Exclusions: types.FormattersExclusionsConfig{
				Generated: "lax",
				Paths:     defaultFormatterExclusionPaths(),
			},
		},
		Issues: types.IssuesConfig{
			MaxIssuesPerLinter: constants.DefaultMaxIssuesPerLinter,
			MaxSameIssues:      constants.DefaultMaxSameIssues,
		},
	}
}

func (l *Loader) fetchLintersWithFallback(ctx context.Context) []types.LinterName {
	allLinters, err := l.getAllLinterNames(ctx)
	if err != nil {
		l.logger.Warnf("Failed to fetch all linters, using critical set: %v", err)

		return []types.LinterName{
			"gosec",
			"errcheck",
			"staticcheck",
			"govet",
			"ineffassign",
		}
	}

	l.logger.Infof("Enabled %d linters in default configuration", len(allLinters))

	return allLinters
}

func (l *Loader) detectGoVersion(ctx context.Context) string {
	rawVersion := GetLocalGoVersion(ctx)
	if rawVersion == "" {
		return ""
	}

	// Default configs pin major.minor only: patch releases do not change
	// language semantics, and a patch-pinned run.go would report a change on
	// every toolchain patch bump. Unparsable versions (devel toolchains) are
	// dropped so golangci-lint falls back to the go.mod / binary version
	// instead of receiving a garbage value.
	goVersion, parseErr := types.ParseGoVersion(rawVersion)
	if parseErr != nil {
		l.logger.Warnf("Local Go version %q is not parsable; omitting run.go from the default config", rawVersion)

		return ""
	}

	l.logger.Infof("Detected local Go version: %s", goVersion.String())

	return goVersion.String()
}

func defaultExclusionPaths() []string {
	paths := make([]string, 0, len(constants.DefaultLinterExclusionPaths))

	paths = append(paths, constants.DefaultLinterExclusionPaths...)

	return paths
}

func defaultFormatterExclusionPaths() []string {
	paths := make([]string, 0, len(constants.DefaultFormatterExclusionPaths))

	paths = append(paths, constants.DefaultFormatterExclusionPaths...)

	return paths
}

func defaultExclusionRules() []types.ExclusionRuleConfig {
	rules := make([]types.ExclusionRuleConfig, 0, len(constants.DefaultExclusionRules))

	rules = append(rules, constants.DefaultExclusionRules...)

	return rules
}
