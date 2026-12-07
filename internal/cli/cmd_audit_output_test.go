package cli

import (
	"encoding/json/v2"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/larsartmann/golangci-lint-auto-configure/pkg/audit"
)

func TestOutputEntries_EmptyReturnsNoError(t *testing.T) {
	logger := testAuditLogger()

	if err := outputEntries(logger, nil, false, "/tmp/ledger.jsonl"); err != nil {
		t.Errorf("outputEntries with empty slice should not error, got %v", err)
	}
}

func TestOutputEntries_Table(t *testing.T) {
	logger := testAuditLogger()
	entries := []audit.Entry{
		sampleEntry(
			"errcheck",
			audit.ActionAddedToEnable,
			time.Date(2026, 1, 15, 12, 0, 0, 0, time.UTC),
		),
	}

	out := captureStdout(t, func() {
		if err := outputEntries(logger, entries, false, "/tmp/ledger.jsonl"); err != nil {
			t.Errorf("unexpected error: %v", err)
		}
	})

	if !strings.Contains(out, "TIMESTAMP") || !strings.Contains(out, "errcheck") {
		t.Errorf("expected table header and linter name in output, got:\n%s", out)
	}

	if !strings.Contains(out, "added-to-enable") {
		t.Errorf("expected action in output, got:\n%s", out)
	}
}

func TestOutputEntries_JSON(t *testing.T) {
	logger := testAuditLogger()
	entries := []audit.Entry{
		sampleEntry(
			"errcheck",
			audit.ActionReEnabled,
			time.Date(2026, 1, 15, 12, 0, 0, 0, time.UTC),
		),
	}

	out := captureStdout(t, func() {
		if err := outputEntries(logger, entries, true, "/tmp/ledger.jsonl"); err != nil {
			t.Errorf("unexpected error: %v", err)
		}
	})

	trimmed := strings.TrimSpace(out)

	var parsed []audit.Entry
	if err := json.Unmarshal([]byte(trimmed), &parsed); err != nil {
		t.Fatalf("JSON output should be valid JSON, got error: %v\noutput:\n%s", err, out)
	}

	if len(parsed) != 1 {
		t.Fatalf("expected 1 parsed entry, got %d", len(parsed))
	}

	if parsed[0].Linter != "errcheck" {
		t.Errorf("expected linter errcheck, got %q", parsed[0].Linter)
	}

	if parsed[0].Action != audit.ActionReEnabled {
		t.Errorf("expected action re-enabled, got %q", parsed[0].Action)
	}
}

func TestDisplayAuditEntries_NoLedgerReturnsNoError(t *testing.T) {
	logger := testAuditLogger()
	missingPath := filepath.Join(t.TempDir(), "does-not-exist.jsonl")

	if err := displayAuditEntries(logger, missingPath, false, "", ""); err != nil {
		t.Errorf("missing ledger should return nil (info message), got %v", err)
	}
}

func TestDisplayAuditEntries_ReadsAndFilters(t *testing.T) {
	logger := testAuditLogger()
	dir := t.TempDir()
	ledgerPath := filepath.Join(dir, "audit.jsonl")

	writeTestLedger(
		t,
		ledgerPath,
		sampleEntry(
			"errcheck",
			audit.ActionAddedToEnable,
			time.Date(2026, 1, 15, 12, 0, 0, 0, time.UTC),
		),
		sampleEntry(
			"gofmt",
			audit.ActionMovedToDisable,
			time.Date(2026, 1, 15, 12, 0, 0, 0, time.UTC),
		),
	)

	out := captureStdout(t, func() {
		if err := displayAuditEntries(logger, ledgerPath, false, "", "errcheck"); err != nil {
			t.Errorf("unexpected error: %v", err)
		}
	})

	if !strings.Contains(out, "errcheck") {
		t.Errorf("expected errcheck in filtered output, got:\n%s", out)
	}

	if strings.Contains(out, "gofmt") {
		t.Errorf("gofmt should be filtered out, got:\n%s", out)
	}
}

func TestClearAuditLedger(t *testing.T) {
	logger := testAuditLogger()
	dir := t.TempDir()
	ledgerPath := filepath.Join(dir, "audit.jsonl")

	writeTestLedger(
		t, ledgerPath,
		sampleEntry("errcheck", audit.ActionAddedToEnable, time.Now()),
	)

	if err := clearAuditLedger(logger, ledgerPath); err != nil {
		t.Fatalf("clearAuditLedger failed: %v", err)
	}

	info, err := os.Stat(ledgerPath)
	if err != nil {
		t.Fatalf("ledger file should still exist after clear: %v", err)
	}

	if info.Size() != 0 {
		t.Errorf("ledger should be empty after clear, got size %d", info.Size())
	}
}
