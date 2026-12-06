package config

import (
	"bytes"
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"os"
	"path/filepath"
	"strings"

	"charm.land/log/v2"
	atomicwrite "github.com/larsartmann/go-atomic-write"
	errorfamily "github.com/larsartmann/go-error-family"
	"github.com/larsartmann/golangci-lint-auto-configure/pkg/constants"
	apperrors "github.com/larsartmann/golangci-lint-auto-configure/pkg/errors"
	"github.com/larsartmann/golangci-lint-auto-configure/pkg/types"
	"github.com/larsartmann/golangci-lint-auto-configure/pkg/utils"
	"github.com/pelletier/go-toml/v2"
	"go.yaml.in/yaml/v3"
)

// ConfigFormat represents the format of a golangci-lint configuration file.
//
//revive:disable:exported
type ConfigFormat string

//revive:enable:exported

const (
	// ConfigFormatYAML represents YAML configuration format.
	ConfigFormatYAML ConfigFormat = "yaml"
	// ConfigFormatTOML represents TOML configuration format.
	ConfigFormatTOML ConfigFormat = "toml"
	// ConfigFormatJSON represents JSON configuration format.
	ConfigFormatJSON ConfigFormat = "json"

	// Default file permissions for config files (read/write for owner only).
	defaultFilePermissions = 0o600

	// defaultYAMLIndent is the indentation used when no existing file is detected.
	defaultYAMLIndent = 2

	// maxValidYAMLIndent is the upper bound for detected indentation widths.
	// Anything outside [1, maxValidYAMLIndent] falls back to defaultYAMLIndent.
	maxValidYAMLIndent = 8
)

// FS defines the filesystem operations needed by the config package.
type FS interface {
	ReadFile(name string) ([]byte, error)
	WriteFile(name string, data []byte, perm os.FileMode) error
	Stat(name string) (os.FileInfo, error)
	Remove(name string) error
}

type osFS struct{}

func (osFS) ReadFile(name string) ([]byte, error) { return os.ReadFile(name) }
func (osFS) WriteFile(name string, data []byte, perm os.FileMode) error {
	// Atomic (temp + fsync + rename) so a crash mid-write cannot truncate
	// the user's .golangci.yml or its backups; perms preserved per caller.
	return atomicwrite.WriteWithPerm(name, data, perm)
}
func (osFS) Stat(name string) (os.FileInfo, error) { return os.Stat(name) }
func (osFS) Remove(name string) error              { return os.Remove(name) }

// NewOSFS returns the default FS backed by the real os package. Its
// WriteFile is atomic (temp + fsync + rename via go-atomic-write), so
// config and backup writes cannot truncate on a crash mid-write.
func NewOSFS() FS { return osFS{} } //nolint:ireturn // FS is the package's injection seam; callers accept the interface by design

// Loader handles loading golangci-lint configuration files.
type Loader struct {
	logger *log.Logger
	fs     FS
}

// NewLoader creates a new configuration loader.
func NewLoader(logger *log.Logger) *Loader {
	return &Loader{
		logger: logger,
		fs:     osFS{},
	}
}

// NewLoaderWithFS creates a new configuration loader with a custom filesystem.
func NewLoaderWithFS(logger *log.Logger, fs FS) *Loader {
	return &Loader{
		logger: logger,
		fs:     fs,
	}
}

// LoadConfig loads a golangci-lint configuration from the given path.
func (l *Loader) LoadConfig(path string) (*types.Config, error) {
	data, err := l.fs.ReadFile(path)
	if err != nil {
		return nil, apperrors.NewConfigError("failed to read config file", path, err)
	}

	format := detectFormat(path)

	var config types.Config

	if err := unmarshalConfig(data, format, &config); err != nil {
		return nil, apperrors.NewConfigError("failed to parse config file", path, err)
	}

	switch format {
	case ConfigFormatYAML:
		config.Issues.SetSourceIssuesKeys(yamlIssuesKeys(data))
	case ConfigFormatTOML:
		config.Issues.SetSourceIssuesKeys(tomlIssuesKeys(data))
	case ConfigFormatJSON:
		// Presence-unknown on purpose: the JSON tags omit zero values, so a
		// zero the saver just wrote would re-plan as absent forever.
	}

	migrateLintersSettingsV1(&config, l.logger)

	l.logger.Debugf("Loaded config from %s (format: %s)", path, format)

	return &config, nil
}

// detectFormat determines the configuration format from the file extension.
func detectFormat(path string) ConfigFormat {
	ext := strings.ToLower(filepath.Ext(path))

	switch ext {
	case ".toml":
		return ConfigFormatTOML
	case ".json":
		return ConfigFormatJSON
	case ".yml", ".yaml", "":
		return ConfigFormatYAML
	default:
		return ConfigFormatYAML
	}
}

// errUnsupportedConfigFormat is returned for unknown config formats.
var errUnsupportedConfigFormat = errors.New("unsupported config format")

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

// FindConfigFile searches for a golangci-lint config file in the current directory and parent directories.
func (l *Loader) FindConfigFile(startDir string) (string, error) {
	for _, name := range constants.DefaultConfigFileNames {
		path := filepath.Join(startDir, name)
		if _, err := l.fs.Stat(path); err == nil {
			l.logger.Debugf("Found config file: %s", path)

			return path, nil
		}
	}

	return "", apperrors.NewConfigError("no golangci-lint config file found in "+startDir, startDir, nil)
}

// FindAllConfigFiles returns all golangci-lint config files found in the directory.
func (l *Loader) FindAllConfigFiles(startDir string) []string {
	var found []string

	for _, name := range constants.DefaultConfigFileNames {
		path := filepath.Join(startDir, name)
		if _, err := l.fs.Stat(path); err == nil {
			found = append(found, path)
		}
	}

	return found
}

// HasMultipleConfigFiles checks if multiple golangci-lint config files exist and logs a warning.
func (l *Loader) HasMultipleConfigFiles(startDir string) bool {
	configs := l.FindAllConfigFiles(startDir)

	if len(configs) > 1 {
		l.logger.Warnf("⚠️  Multiple golangci-lint config files detected:")

		for _, cfg := range configs {
			l.logger.Warnf("   - %s", cfg)
		}

		l.logger.Warnf("   golangci-lint uses the first match in search order: %s", configs[0])

		return true
	}

	return false
}

// FindOrGetDefaultConfigPath searches for a config file and returns a default path if none exists.
func (l *Loader) FindOrGetDefaultConfigPath(startDir string) string {
	configFile, err := l.FindConfigFile(startDir)
	if err == nil {
		return configFile
	}

	// Return default path if no config found
	return filepath.Join(startDir, constants.DefaultConfigFileNames[0])
}

// IsGitRepo checks if we're inside a git repository.
func (l *Loader) IsGitRepo(ctx context.Context, startDir string) bool {
	return utils.IsGitRepo(ctx, startDir)
}

// ValidateConfig performs validation on the configuration using struct validation.
func (l *Loader) ValidateConfig(config *types.Config) []error {
	var errs []error

	// Use struct validation from types package
	err := types.ValidateConfig(config)
	if err != nil {
		errs = append(errs, apperrors.NewConfigError("struct validation failed", "", err))
	}

	// Settings key validation — soft warnings for unknown keys
	for _, warning := range ValidateSettingsKeys(config) {
		l.logger.Warnf("⚠️  %s", warning)
	}

	// Additional business logic validation
	if len(config.Linters.Enable) == 0 && len(config.Linters.Disable) == 0 && config.Linters.Default == "" {
		l.logger.Debugf("No linter configuration specified, using defaults")
	}

	return errs
}

// GetLintersEnabled returns the list of explicitly enabled linters.
func (l *Loader) GetLintersEnabled(config *types.Config) []types.LinterName {
	return config.Linters.Enable
}

// GetLintersDisabled returns the list of explicitly disabled linters.
func (l *Loader) GetLintersDisabled(config *types.Config) []types.LinterName {
	return config.Linters.Disable
}

// LinterList represents the JSON output from golangci-lint linters command.
type LinterList struct {
	Enabled []struct {
		Name string `json:"name"`
	} `json:"Enabled"`
	Disabled []struct {
		Name string `json:"name"`
	} `json:"Disabled"`
}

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
