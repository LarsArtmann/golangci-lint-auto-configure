package config

import (
	"bytes"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"strings"

	errorfamily "github.com/larsartmann/go-error-family"
	apperrors "github.com/larsartmann/golangci-lint-auto-configure/pkg/errors"
	"github.com/larsartmann/golangci-lint-auto-configure/pkg/types"
	"github.com/pelletier/go-toml/v2"
	"go.yaml.in/yaml/v3"
)

// marshalConfig marshals a types.Config to bytes based on the format.
// For YAML, the indent parameter controls the number of spaces per level.
func marshalConfig(config *types.Config, format ConfigFormat, indent int) ([]byte, error) {
	switch format {
	case ConfigFormatTOML:
		return toml.Marshal(config)
	case ConfigFormatJSON:
		return json.Marshal(config, jsontext.WithIndentPrefix(""), jsontext.WithIndent("  "), json.Deterministic(true))
	case ConfigFormatYAML, "":
		return marshalYAML(config, indent)
	}

	return nil, errorfamily.WrapRejectionf(errUnsupportedConfigFormat, "config.unsupported_format",
		"format %s", format)
}

// marshalYAML encodes a config using a yaml.Encoder with the given indent.
func marshalYAML(config *types.Config, indent int) ([]byte, error) {
	var buf bytes.Buffer

	encoder := yaml.NewEncoder(&buf)
	encoder.SetIndent(indent)

	if err := encoder.Encode(config); err != nil {
		return nil, err
	}

	if err := encoder.Close(); err != nil {
		return nil, err
	}

	return buf.Bytes(), nil
}

// detectYAMLIndent scans YAML data for the indentation width of the first
// indented line. Returns defaultYAMLIndent when no indented line is found,
// when indentation uses tabs (invalid YAML), or when the width exceeds
// maxValidYAMLIndent.
func detectYAMLIndent(data []byte) int {
	for line := range strings.SplitSeq(string(data), "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") || trimmed == "---" {
			continue
		}

		// Tab indentation is invalid YAML; skip these lines.
		if strings.HasPrefix(line, "\t") {
			continue
		}

		spaces := len(line) - len(strings.TrimLeft(line, " "))
		if spaces >= 1 && spaces <= maxValidYAMLIndent {
			return spaces
		}
	}

	return defaultYAMLIndent
}

// SaveConfig saves a golangci-lint configuration to the given path.
func (l *Loader) SaveConfig(config *types.Config, path string) error {
	format := detectFormat(path)

	indent := defaultYAMLIndent

	if format == ConfigFormatYAML || format == "" {
		if existing, err := l.fs.ReadFile(path); err == nil {
			indent = detectYAMLIndent(existing)
		}
	}

	data, err := marshalConfig(config, format, indent)
	if err != nil {
		return l.saveError("marshal config", path, err)
	}

	if err := l.fs.WriteFile(path, data, defaultFilePermissions); err != nil {
		return l.saveError("write config file", path, err)
	}

	l.logger.Infof("Saved config to %s (format: %s)", path, format)

	return nil
}

// saveError creates a config error for save operations.
func (l *Loader) saveError(operation, path string, err error) error {
	return apperrors.NewConfigError("failed to "+operation, path, err)
}
