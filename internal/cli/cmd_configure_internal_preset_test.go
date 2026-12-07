package cli

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/larsartmann/golangci-lint-auto-configure/pkg/constants"
	"github.com/larsartmann/golangci-lint-auto-configure/pkg/types"
	"go.yaml.in/yaml/v3"
)

// mockPresetConfigLoader is a mock implementation of presetConfigLoader for testing.
type mockPresetConfigLoader struct {
	loadFunc  func(path string) (*types.Config, error)
	saveFunc  func(config *types.Config, path string) error
	loadErr   error
	saveErr   error
	savedCfg  *types.Config
	savedPath string
}

func (m *mockPresetConfigLoader) LoadConfig(path string) (*types.Config, error) {
	if m.loadFunc != nil {
		return m.loadFunc(path)
	}

	if m.loadErr != nil {
		return nil, m.loadErr
	}

	return &types.Config{
		Version: "2",
		Linters: types.LintersConfig{
			Enable:  []types.LinterName{"errcheck"},
			Disable: []types.LinterName{},
		},
	}, nil
}

func (m *mockPresetConfigLoader) SaveConfig(config *types.Config, path string) error {
	m.savedCfg = config
	m.savedPath = path

	if m.saveFunc != nil {
		return m.saveFunc(config, path)
	}

	return m.saveErr
}

func TestApplyPreset_ValidPreset(t *testing.T) {
	mock := &mockPresetConfigLoader{}
	logger := newTestLogger()

	err := applyPreset(
		context.Background(),
		logger,
		mock,
		"/test/config.yml",
		[]string{"minimal"},
		false,
		nil,
	)
	if err != nil {
		t.Errorf("applyPreset() error = %v, want nil", err)
	}

	// Verify config was saved
	if mock.savedCfg == nil {
		t.Error("applyPreset() did not save config")
	}

	// Verify minimal preset has linters
	expectedLinters := constants.PresetLinters["minimal"]
	if len(mock.savedCfg.Linters.Enable) != len(expectedLinters) {
		t.Errorf(
			"applyPreset() enabled %d linters, want %d",
			len(mock.savedCfg.Linters.Enable),
			len(expectedLinters),
		)
	}
}

func TestApplyPreset_DryRun(t *testing.T) {
	mock := &mockPresetConfigLoader{}
	logger := newTestLogger()

	err := applyPreset(
		context.Background(),
		logger,
		mock,
		"/test/config.yml",
		[]string{"minimal"},
		true,
		nil,
	)
	if err != nil {
		t.Errorf("applyPreset() dry-run error = %v, want nil", err)
	}

	// Verify config was NOT saved in dry-run mode
	if mock.savedCfg != nil {
		t.Error("applyPreset() dry-run should not save config")
	}
}

func TestApplyPreset_UnknownPreset(t *testing.T) {
	mock := &mockPresetConfigLoader{}
	logger := newTestLogger()

	err := applyPreset(
		context.Background(),
		logger,
		mock,
		"/test/config.yml",
		[]string{"nonexistent"},
		false,
		nil,
	)
	if err == nil {
		t.Error("applyPreset() expected error for unknown preset, got nil")
	}
}

func TestApplyPreset_LoadError(t *testing.T) {
	mock := &mockPresetConfigLoader{
		loadErr: errors.New("failed to load config"),
	}
	logger := newTestLogger()

	err := applyPreset(
		context.Background(),
		logger,
		mock,
		"/test/config.yml",
		[]string{"minimal"},
		false,
		nil,
	)
	if err == nil {
		t.Error("applyPreset() expected error when load fails, got nil")
	}
}

func TestApplyPreset_SaveError(t *testing.T) {
	mock := &mockPresetConfigLoader{
		saveErr: errors.New("failed to save config"),
	}
	logger := newTestLogger()

	err := applyPreset(
		context.Background(),
		logger,
		mock,
		"/test/config.yml",
		[]string{"minimal"},
		false,
		nil,
	)
	if err == nil {
		t.Error("applyPreset() expected error when save fails, got nil")
	}
}

func TestApplyPreset_AllPresets(t *testing.T) {
	presets := []string{
		"minimal",
		"standard",
		"strict",
		"security",
		"performance",
		"reference",
		"format",
	}

	for _, preset := range presets {
		t.Run(preset, func(t *testing.T) {
			mock := &mockPresetConfigLoader{}
			logger := newTestLogger()

			err := applyPreset(
				context.Background(),
				logger,
				mock,
				"/test/config.yml",
				[]string{preset},
				false,
				nil,
			)
			if err != nil {
				t.Errorf("applyPreset(%q) error = %v, want nil", preset, err)
			}

			// Verify linters were set
			if len(mock.savedCfg.Linters.Enable) == 0 {
				t.Errorf("applyPreset(%q) enabled no linters", preset)
			}
		})
	}
}

func TestApplyPreset_FormatEnablesFormatters(t *testing.T) {
	mock := &mockPresetConfigLoader{}
	logger := newTestLogger()

	err := applyPreset(
		context.Background(),
		logger,
		mock,
		"/test/config.yml",
		[]string{"format"},
		false,
		nil,
	)
	if err != nil {
		t.Fatalf("applyPreset(\"format\") error = %v, want nil", err)
	}

	if mock.savedCfg == nil {
		t.Fatal("applyPreset(\"format\") did not save config")
	}

	expectedFormatters := []types.FormatterName{"gofumpt", "goimports", "golines"}
	if len(mock.savedCfg.Formatters.Enable) != len(expectedFormatters) {
		t.Fatalf(
			"expected %d formatters, got %d",
			len(expectedFormatters),
			len(mock.savedCfg.Formatters.Enable),
		)
	}

	formatterSet := make(map[types.FormatterName]bool)
	for _, f := range mock.savedCfg.Formatters.Enable {
		formatterSet[f] = true
	}

	for _, expected := range expectedFormatters {
		if !formatterSet[expected] {
			t.Errorf("expected formatter %q not found in enabled formatters", expected)
		}
	}
}

func TestApplyPreset_FormatYAMLIntegration(t *testing.T) {
	mock := &mockPresetConfigLoader{}
	logger := newTestLogger()

	err := applyPreset(
		context.Background(),
		logger,
		mock,
		"/test/config.yml",
		[]string{"format"},
		false,
		nil,
	)
	if err != nil {
		t.Fatalf("applyPreset(\"format\") error = %v, want nil", err)
	}

	if mock.savedCfg == nil {
		t.Fatal("applyPreset(\"format\") did not save config")
	}

	data, err := yaml.Marshal(mock.savedCfg)
	if err != nil {
		t.Fatalf("failed to marshal saved config: %v", err)
	}

	yamlStr := string(data)
	for _, expected := range []string{"goimports", "gofumpt"} {
		if !strings.Contains(yamlStr, expected) {
			t.Errorf("YAML output missing formatter %q in:\n%s", expected, yamlStr)
		}
	}
}
