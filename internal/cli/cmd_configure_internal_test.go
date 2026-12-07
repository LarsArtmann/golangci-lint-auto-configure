package cli

import (
	"errors"
	"testing"

	"charm.land/log/v2"
	apperrors "github.com/larsartmann/golangci-lint-auto-configure/pkg/errors"
	"github.com/larsartmann/golangci-lint-auto-configure/pkg/types"
)

// newTestLogger creates a logger for tests with error-level output.
func newTestLogger() *log.Logger {
	return log.NewWithOptions(&mockWriter{}, log.Options{Level: log.ErrorLevel})
}

func TestParsePriorityParam(t *testing.T) {
	validTests := []struct {
		input    string
		expected types.LinterPriority
	}{
		{"critical", types.LinterPriorityCritical},
		{"high", types.LinterPriorityHigh},
		{"medium", types.LinterPriorityMedium},
		{"optional", types.LinterPriorityOptional},
	}

	for _, tt := range validTests {
		t.Run("valid/"+tt.input, func(t *testing.T) {
			result, err := ParsePriorityParam(tt.input)
			if err != nil {
				t.Fatalf("ParsePriorityParam(%q) returned unexpected error: %v", tt.input, err)
			}

			if result != tt.expected {
				t.Errorf("ParsePriorityParam(%q) = %v, want %v", tt.input, result, tt.expected)
			}
		})
	}

	invalidTests := []string{"unknown", "", "CRITICAL", "MEDIUM"}

	for _, input := range invalidTests {
		t.Run("invalid/"+input, func(t *testing.T) {
			_, err := ParsePriorityParam(input)
			if err == nil {
				t.Errorf("ParsePriorityParam(%q) expected error, got nil", input)
			}
		})
	}
}

func TestParsePriorityParam_AllPriorities(t *testing.T) {
	priorities := map[string]types.LinterPriority{
		"critical": types.LinterPriorityCritical,
		"high":     types.LinterPriorityHigh,
		"medium":   types.LinterPriorityMedium,
		"optional": types.LinterPriorityOptional,
	}

	for input, expected := range priorities {
		result, err := ParsePriorityParam(input)
		if err != nil {
			t.Fatalf("ParsePriorityParam(%q) returned unexpected error: %v", input, err)
		}

		if result != expected {
			t.Errorf("ParsePriorityParam(%q) = %v, want %v", input, result, expected)
		}
	}
}

// mockWriter implements io.Writer for charmbracelet log.
type mockWriter struct{}

func (m *mockWriter) Write(p []byte) (int, error) {
	return len(p), nil
}

func TestHandleCheckMode(t *testing.T) {
	t.Run("returns nil when check is false", func(t *testing.T) {
		err := handleCheckMode(false, &types.MigrationResult{FixesApplied: 5}, nil)
		if err != nil {
			t.Errorf("expected nil, got %v", err)
		}
	})

	t.Run("returns nil when check true but no fixes", func(t *testing.T) {
		err := handleCheckMode(true, &types.MigrationResult{FixesApplied: 0}, nil)
		if err != nil {
			t.Errorf("expected nil, got %v", err)
		}
	})

	t.Run("returns ErrChangesNeeded when check true and fixes applied", func(t *testing.T) {
		logger := newTestLogger()

		err := handleCheckMode(true, &types.MigrationResult{FixesApplied: 3}, logger)
		if !errors.Is(err, apperrors.ErrChangesNeeded) { // sentinel value match
			t.Errorf("expected ErrChangesNeeded, got %v", err)
		}
	})
}

func TestCaptureOriginalConfig(t *testing.T) {
	t.Run("returns nil when shouldClone is false", func(t *testing.T) {
		result := captureOriginalConfig(false, nil, "", nil)
		if result != nil {
			t.Errorf("expected nil, got %v", result)
		}
	})
}

func TestDisplayFixResult(t *testing.T) {
	t.Run("does not panic", func(t *testing.T) {
		displayFixResult("test.yml", &types.MigrationResult{
			FixesApplied: 2,
			Message:      "test",
		})
	})
}

func TestConvertNames(t *testing.T) {
	input := []types.LinterName{"gosec", "errcheck"}
	result := convertNames(input)

	if len(result) != 2 {
		t.Fatalf("expected 2, got %d", len(result))
	}

	if result[0] != "gosec" {
		t.Errorf("expected gosec, got %s", result[0])
	}
}
