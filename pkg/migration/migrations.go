// Copyright (c) 2026 golangci-lint-auto-configure
// SPDX-License-Identifier: Apache-2.0

package migration

import (
	"maps"
	"strings"

	"github.com/larsartmann/golangci-lint-auto-configure/pkg/constants"
	"github.com/larsartmann/golangci-lint-auto-configure/pkg/types"
)

// migrateLintersSettings migrates linters-settings to linters.settings.
func (m *Migrator) migrateLintersSettings(config *Config) bool {
	if len(config.LintersSettingsV1) == 0 {
		return false
	}

	if m.dryRun {
		return true
	}

	initSettings(&config.Linters.Settings)

	maps.Copy(config.Linters.Settings, config.LintersSettingsV1)
	config.LintersSettingsV1 = nil

	return true
}

func initSettings(settings *map[string]any) {
	if *settings == nil {
		*settings = make(map[string]any)
	}
}

// migrateFormatters migrates formatters from linters.enable to formatters.enable.
func (m *Migrator) migrateFormatters(config *Config) bool {
	formattersToEnable, remainingLinters := m.partitionFormatters(config.Linters.Enable)
	if len(formattersToEnable) == 0 {
		return false
	}

	if m.dryRun {
		return true
	}

	config.Linters.Enable = remainingLinters
	config.Formatters.Enable = append(config.Formatters.Enable, formattersToEnable...)

	return true
}

func (m *Migrator) partitionFormatters(enabled []string) ([]string, []string) {
	formatterNames := types.NewSet("gofmt", "goimports", "gofumpt")

	var formatters, linters []string

	for _, name := range enabled {
		if formatterNames.Contains(name) {
			formatters = append(formatters, name)
		} else {
			linters = append(linters, name)
		}
	}

	return formatters, linters
}

// migrateFormatterSettingsFromLinters moves formatter settings from linters.settings to formatters.settings.
func migrateFormatterSettingsFromLinters(config *Config) int {
	formatterSettingNames := []string{"gofmt", "goimports", "gofumpt", "gci"}
	fixes := 0

	initSettings(&config.Formatters.Settings)

	for _, name := range formatterSettingNames {
		if settings, exists := config.Linters.Settings[name]; exists {
			config.Formatters.Settings[name] = settings
			delete(config.Linters.Settings, name)

			fixes++
		}
	}

	return fixes
}

// migrateOutputProperties migrates deprecated output.* properties.
func (m *Migrator) migrateOutputProperties(config *Config) int {
	if m.dryRun {
		return m.countOutputProperties(config)
	}

	return m.clearOutputProperties(config)
}

func (m *Migrator) countOutputProperties(config *Config) int {
	count := 0
	if config.Output.PrintIssuedLines {
		count++
	}

	if config.Output.PrintLinterName {
		count++
	}

	if config.Output.SortResults {
		count++
	}

	if config.Output.Format != "" {
		count++
	}

	return count
}

func (m *Migrator) clearOutputProperties(config *Config) int {
	fixes := 0

	if config.Output.PrintIssuedLines {
		config.Output.PrintIssuedLines = false
		fixes++
	}

	if config.Output.PrintLinterName {
		config.Output.PrintLinterName = false
		fixes++
	}

	if config.Output.SortResults {
		config.Output.SortResults = false
		fixes++
	}

	if config.Output.Format != "" {
		mergeOutputFormatBlocks(&config.Output)
		config.Output.Format = ""
		fixes++
	}

	return fixes
}

// mergeOutputFormatBlocks folds the parsed v1 output.format blocks into
// output.formats without overwriting existing entries.
func mergeOutputFormatBlocks(out *Output) {
	blocks := outputFormatBlocks(out.Format)
	if len(blocks) == 0 {
		return
	}

	if out.Formats == nil {
		out.Formats = make(map[string]map[string]any, len(blocks))
	}

	for name, block := range blocks {
		if _, exists := out.Formats[name]; !exists {
			out.Formats[name] = block
		}
	}
}

// outputFormatPathKey is the v2 formats-block key naming the output target.
const outputFormatPathKey = "path"

// outputFormatBlocks parses a v1 'output.format' value (comma-separated
// format[:path] tokens) into v2 'output.formats' blocks per the migration
// guide. Unknown v2-dropped formats (e.g. github-actions) are skipped.
func outputFormatBlocks(format string) map[string]map[string]any {
	blocks := make(map[string]map[string]any)

	for token := range strings.SplitSeq(format, ",") {
		if name, block, ok := outputFormatBlock(token); ok {
			blocks[name] = block
		}
	}

	if len(blocks) == 0 {
		return nil
	}

	return blocks
}

// outputFormatBlock converts one v1 output.format token (format[:path]) into
// its v2 formats block; v2-dropped formats report ok=false and vanish.
func outputFormatBlock(token string) (string, map[string]any, bool) {
	token = strings.TrimSpace(token)
	if token == "" {
		return "", nil, false
	}

	name, path, _ := strings.Cut(token, ":")
	if path == "" {
		path = "stdout"
	}

	switch name {
	case "colored-line-number":
		return "text", map[string]any{outputFormatPathKey: path, "colors": true}, true
	case "line-number":
		return "text", map[string]any{outputFormatPathKey: path}, true
	case "colored-tab":
		return "tab", map[string]any{outputFormatPathKey: path, "colors": true}, true
	case "tab":
		return "tab", map[string]any{outputFormatPathKey: path}, true
	case "junit-xml-extended":
		return "junit-xml", map[string]any{outputFormatPathKey: path, "extended": true}, true
	case "html", "checkstyle", "code-climate", "junit-xml", "json", "teamcity", "sarif":
		return name, map[string]any{outputFormatPathKey: path}, true
	}

	return "", nil, false
}

// migrateVersion ensures the config has a valid v2 version string.
func migrateVersion(version *string, rules *MigrationRules) bool {
	v := *version

	if rules.IsValidVersion(v) {
		return false
	}

	if v == "" {
		*version = "2"

		return true
	}

	versionNum := v
	if len(v) > 1 && v[0] == 'v' {
		versionNum = v[1:]
	}

	if len(versionNum) > 0 && versionNum[0] == '1' {
		if len(versionNum) == 1 || versionNum[1] == '.' {
			*version = "2"

			return true
		}
	}

	*version = "2"

	return true
}

// migrateRunSettings ensures run.timeout has a valid value.
func migrateRunSettings(run *Run) bool {
	if run.Timeout == "" {
		run.Timeout = constants.DefaultTimeout

		return true
	}

	return false
}
