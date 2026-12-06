package config

import (
	"bytes"
	"encoding/json/v2"
	"maps"

	"charm.land/log/v2"
	errorfamily "github.com/larsartmann/go-error-family"
	"github.com/larsartmann/golangci-lint-auto-configure/pkg/types"
	"github.com/pelletier/go-toml/v2"
	"go.yaml.in/yaml/v3"
)

// unmarshalConfig unmarshals data into a types.Config based on the format.
func unmarshalConfig(data []byte, format ConfigFormat, config *types.Config) error {
	switch format {
	case ConfigFormatTOML:
		return toml.Unmarshal(data, config)
	case ConfigFormatJSON:
		return json.Unmarshal(data, config)
	case ConfigFormatYAML:
		decoder := yaml.NewDecoder(bytes.NewReader(data))
		decoder.KnownFields(false)

		return decoder.Decode(config)
	default:
		return errorfamily.WrapRejectionf(errUnsupportedConfigFormat, "config.unsupported_format",
			"format %s", format)
	}
}

func migrateLintersSettingsV1(config *types.Config, logger *log.Logger) {
	if len(config.LintersSettingsV1) == 0 {
		return
	}

	logger.Warnf("Migrating top-level linters-settings (v1) to linters.settings (v2)")

	types.InitLintersSettings(&config.Linters)

	maps.Copy(config.Linters.Settings, config.LintersSettingsV1)
	config.LintersSettingsV1 = nil
}

// yamlIssuesKeys decodes just enough of a YAML config to report which keys
// its issues section carried. The result is always non-nil (an empty map
// means the section or its keys are absent); callers feed it to
// IssuesConfig.SetSourceIssuesKeys so the converge plan can tell an explicit
// zero from an absent key.
func yamlIssuesKeys(data []byte) map[string]bool {
	keys := map[string]bool{}

	var probe struct {
		Issues map[string]any `yaml:"issues"`
	}

	if err := yaml.Unmarshal(data, &probe); err != nil {
		return keys
	}

	for key := range probe.Issues {
		keys[key] = true
	}

	return keys
}

// tomlIssuesKeys is the TOML twin of yamlIssuesKeys.
func tomlIssuesKeys(data []byte) map[string]bool {
	keys := map[string]bool{}

	var probe struct {
		Issues map[string]any `toml:"issues"`
	}

	if err := toml.Unmarshal(data, &probe); err != nil {
		return keys
	}

	for key := range probe.Issues {
		keys[key] = true
	}

	return keys
}
