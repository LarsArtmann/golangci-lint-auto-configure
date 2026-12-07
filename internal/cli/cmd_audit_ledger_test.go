package cli

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/larsartmann/golangci-lint-auto-configure/pkg/audit"
)

func TestOpenRunLedger_DisabledByFlagOrEnv(t *testing.T) {
	configFile := filepath.Join(t.TempDir(), ".golangci.yml")
	logger := testAuditLogger()

	t.Run("enabled by default", func(t *testing.T) {
		t.Setenv(auditEnvVar, "")
		t.Setenv("XDG_CACHE_HOME", t.TempDir())

		recorder := audit.OpenRunLedger(context.Background(), logger, configFile, false)

		if _, ok := recorder.(audit.NoopRecorder); ok {
			t.Error("expected a real ledger when neither flag nor env disables audit")
		}
	})

	t.Run("disabled via flag", func(t *testing.T) {
		t.Setenv(auditEnvVar, "")

		recorder := audit.OpenRunLedger(context.Background(), logger, configFile, true)

		if _, ok := recorder.(audit.NoopRecorder); !ok {
			t.Errorf("expected audit.NoopRecorder when disabled, got %T", recorder)
		}
	})

	t.Run("disabled via env var", func(t *testing.T) {
		t.Setenv(auditEnvVar, "1")

		recorder := audit.OpenRunLedger(context.Background(), logger, configFile, false)

		if _, ok := recorder.(audit.NoopRecorder); !ok {
			t.Errorf("expected audit.NoopRecorder when env var set, got %T", recorder)
		}
	})
}

func TestOpenRunLedger_DisabledReturnsNoop(t *testing.T) {
	configFile := filepath.Join(t.TempDir(), ".golangci.yml")

	recorder := audit.OpenRunLedger(context.Background(), testAuditLogger(), configFile, true)

	if _, ok := recorder.(audit.NoopRecorder); !ok {
		t.Errorf("expected audit.NoopRecorder when disabled, got %T", recorder)
	}
}

func TestOpenRunLedger_EnabledReturnsLedger(t *testing.T) {
	t.Setenv(auditEnvVar, "")

	// Force a deterministic, writable cache dir so DefaultLedgerPath resolves.
	cacheDir := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", cacheDir)

	configFile := filepath.Join(t.TempDir(), ".golangci.yml")

	recorder := audit.OpenRunLedger(context.Background(), testAuditLogger(), configFile, false)

	ledger, ok := recorder.(*audit.Ledger)
	if !ok {
		t.Fatalf("expected *audit.Ledger when enabled, got %T", recorder)
	}

	if !ledger.Enabled() {
		t.Error("expected ledger to be enabled")
	}

	if ledger.Path() == "" {
		t.Error("expected non-empty ledger path")
	}
}

func TestRunAuditCommand_ClearLedger(t *testing.T) {
	cacheDir := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", cacheDir)

	ledgerPath := audit.DefaultLedgerPath()
	if ledgerPath == "" {
		t.Skip("ledger path unavailable on this platform")
	}

	if err := os.MkdirAll(filepath.Dir(ledgerPath), 0o755); err != nil {
		t.Fatalf("mkdir ledger dir: %v", err)
	}

	writeTestLedger(
		t, ledgerPath,
		sampleEntry("errcheck", audit.ActionAddedToEnable, time.Now()),
	)

	if err := runAuditCommand(testAuditLogger(), false, "", "", true); err != nil {
		t.Fatalf("runAuditCommand clear failed: %v", err)
	}

	if info, err := os.Stat(ledgerPath); err != nil || info.Size() != 0 {
		t.Errorf("ledger should be empty after clear via runAuditCommand")
	}
}
