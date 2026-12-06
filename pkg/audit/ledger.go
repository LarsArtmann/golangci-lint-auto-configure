// Package audit provides an append-only ledger that records every config change
// golangci-lint-auto-configure makes to a .golangci.yml file. The ledger lives
// in the OS cache dir (never in the git tree) so it is tamper-resistant across
// branch switches, mirroring BuildFlow's persistence model.
//
// All operations are best-effort: if the ledger file cannot be opened or
// written, the failure is logged and Record returns silently. A run never fails
// because the audit trail could not be persisted.
package audit

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json/v2"
	"os"
	"path/filepath"
	"sync"
	"time"

	"charm.land/log/v2"
	"github.com/larsartmann/golangci-lint-auto-configure/pkg/utils"
)

// EnvVarDisable skips all audit-ledger writes when set to any non-empty
// value. It mirrors the --no-audit flag for callers without flag access
// (the migrate command, embedded SDK consumers) and is the single source of
// truth for the environment variable name.
const EnvVarDisable = "GOLANGCI_LINT_AUTO_CONFIGURE_NO_AUDIT"

const (
	appName           = "golangci-lint-auto-configure"
	ledgerFileName    = "audit.jsonl"
	dirPermissions    = 0o755
	filePermissions   = 0o644
	scannerMinBuffer  = 64 * 1024
	scannerMaxBuffer  = 1024 * 1024
	repoHashHexDigits = 16
	runIDSuffixBytes  = 4
)

// Action describes what happened to a linter (or the config) in a run.
type Action string

const (
	ActionAddedToEnable      Action = "added-to-enable"
	ActionRemovedFromEnable  Action = "removed-from-enable"
	ActionPreservedDisable   Action = "preserved-disable"
	ActionMovedToDisable     Action = "moved-to-disable"
	ActionRemovedFromDisable Action = "removed-from-disable"
	ActionPrunedSettings     Action = "pruned-settings"
	// ActionRetractedProjectSpecific records that a tech-gated linter was
	// removed from enable because the project definitively no longer uses
	// the gating technology (e.g. arangolint without an ArangoDB driver).
	ActionRetractedProjectSpecific Action = "retracted-project-specific"
	// ActionReEnabled records that an unjustified disable was undone (Pillar C enforcement).
	ActionReEnabled Action = "re-enabled"
	// ActionSuppressedReEnable records that a linter was NOT re-added to enable
	// because the tool detected a regression loop: the linter was auto-enabled in
	// a previous run and subsequently removed by the user. This breaks the cycle
	// where configure keeps re-adding linters the user deliberately omitted from
	// enable (the documented golangci-lint v2 way to disable a linter).
	ActionSuppressedReEnable Action = "suppressed-re-enable"
	// ActionFormatterAddedToEnable records a formatter (e.g. gofmt, goimports) being enabled.
	ActionFormatterAddedToEnable Action = "formatter-added-to-enable"
	// ActionFormatterRemovedFromEnable records a formatter being removed from the enable list.
	ActionFormatterRemovedFromEnable Action = "formatter-removed-from-enable"
	// ActionRescuedRunGo records that run.go was rewritten because it targeted
	// a Go version newer than the installed golangci-lint binary supports
	// (golangci-lint refuses to load such configs at all).
	ActionRescuedRunGo Action = "rescued-run-go"
	// ActionExclusionRuleMerged records that a default exclusion rule matched
	// an existing rule by RuleKey and unioned additional linters into it —
	// the observable trace of exclusion-merge dedup.
	ActionExclusionRuleMerged Action = "exclusion-rule-merged"
	// ActionExclusionLinterRenamed records that a deprecated linter name inside
	// linters.exclusions.rules[].linters was rewritten to its replacement name.
	ActionExclusionLinterRenamed Action = "exclusion-linter-renamed"
	// ActionExclusionLinterRemoved records that a linter name removed from
	// golangci-lint (deprecated with no replacement) was dropped from
	// linters.exclusions.rules[].linters.
	ActionExclusionLinterRemoved Action = "exclusion-linter-removed"
	// ActionConfigMigrated records that the migrate command rewrote a v1
	// config to the v2 schema — a whole-file migration, not a per-linter
	// change (the Linter field carries "config").
	ActionConfigMigrated Action = "config-migrated"
	// ActionPresetApplied records that configure --preset rewrote the
	// enable/disable and formatter lists from named presets (the Linter field
	// carries the comma-joined preset names).
	ActionPresetApplied Action = "preset-applied"
)

// Entry is a single audit record, serialized as one JSONL line.
type Entry struct {
	Timestamp time.Time `json:"timestamp"`
	RunID     string    `json:"run_id"`
	RepoHash  string    `json:"repo_hash"`
	RepoPath  string    `json:"repo_path"`
	GitHead   string    `json:"git_head,omitempty"`
	Linter    string    `json:"linter"`
	Action    Action    `json:"action"`
	Reason    string    `json:"reason,omitempty"`
}

// RunContext holds the immutable per-run metadata stamped on every entry.
type RunContext struct {
	RunID    string
	RepoHash string
	RepoPath string
	GitHead  string
}

// Recorder records audit entries. Implementations must be safe for concurrent use.
type Recorder interface {
	Record(action Action, linter, reason string)
}

// NoopRecorder discards all records. The zero value is ready to use.
type NoopRecorder struct{}

// Record implements Recorder by discarding the entry.
func (NoopRecorder) Record(Action, string, string) {}

// PreviouslyAutoEnabled returns nil for the noop recorder (no ledger history).
func (NoopRecorder) PreviouslyAutoEnabled() map[string]bool { return nil }

// Ledger is an append-only audit log writer backed by a JSONL file.
// All operations are best-effort: failures are logged via the provided logger
// and never surface to the caller.
type Ledger struct {
	runCtx  RunContext
	path    string
	logger  *log.Logger
	mu      sync.Mutex
	enabled bool
}

// DefaultLedgerDir resolves the cache directory for the ledger
// ($XDG_CACHE_HOME/golangci-lint-auto-configure or the OS equivalent).
// Returns "" if the OS cache dir cannot be resolved.
func DefaultLedgerDir() string {
	cacheDir, err := os.UserCacheDir()
	if err != nil || cacheDir == "" {
		return ""
	}

	return filepath.Join(cacheDir, appName)
}

// DefaultLedgerPath returns the default ledger file path, or "" if unavailable.
func DefaultLedgerPath() string {
	dir := DefaultLedgerDir()
	if dir == "" {
		return ""
	}

	return filepath.Join(dir, ledgerFileName)
}

// OpenRunLedger creates the per-run ledger for a config mutation: it resolves
// the default ledger path, stamps a fresh RunContext (run ID, repo hash, git
// head), and purges entries past DefaultRetention. It returns a NoopRecorder
// when disabled is true, EnvVarDisable is set, or the ledger path is
// unavailable, so callers never need to nil-check the result.
//
//nolint:ireturn // strategy pattern: returns *Ledger or NoopRecorder
func OpenRunLedger(ctx context.Context, logger *log.Logger, configFile string, disabled bool) Recorder {
	if disabled || os.Getenv(EnvVarDisable) != "" {
		return NoopRecorder{}
	}

	ledgerPath := DefaultLedgerPath()
	if ledgerPath == "" {
		logger.Debugf("Audit ledger disabled: cannot resolve OS cache directory")

		return NoopRecorder{}
	}

	repoPath := filepath.Dir(configFile)
	runCtx := RunContext{
		RunID:    NewRunID(),
		RepoHash: RepoHashOf(repoPath),
		RepoPath: repoPath,
		GitHead:  utils.GitHead(ctx, repoPath),
	}

	ledger := NewLedger(logger, runCtx, ledgerPath)
	ledger.PurgeRetention(DefaultRetention())

	return ledger
}

// NewLedger creates a ledger for the given run. If path is empty, or its parent
// directory cannot be created, the returned ledger is disabled (Record is a
// silent no-op).
func NewLedger(logger *log.Logger, runCtx RunContext, path string) *Ledger {
	enabled := path != ""

	if enabled {
		if dir := filepath.Dir(path); dir != "" && dir != "." {
			if err := os.MkdirAll(dir, dirPermissions); err != nil {
				logger.Warnf("Audit ledger disabled: cannot create dir %s: %v", dir, err)

				enabled = false
			}
		}
	}

	return &Ledger{
		runCtx:  runCtx,
		path:    path,
		logger:  logger,
		mu:      sync.Mutex{},
		enabled: enabled,
	}
}

// Enabled reports whether the ledger is actively persisting to disk.
func (l *Ledger) Enabled() bool {
	return l != nil && l.enabled
}

// Path returns the ledger file path, or "" if disabled.
func (l *Ledger) Path() string {
	if l == nil {
		return ""
	}

	return l.path
}

// PreviouslyAutoEnabled returns the set of linter names that the tool has
// auto-enabled in previous runs for this ledger's repo. Returns nil if the
// ledger is disabled or the file cannot be read.
func (l *Ledger) PreviouslyAutoEnabled() map[string]bool {
	if l == nil || !l.enabled {
		return nil
	}

	return PreviouslyAutoEnabled(l.path, l.runCtx.RepoHash)
}

// Record appends an entry to the ledger. Best-effort: failures are logged, never returned.
func (l *Ledger) Record(action Action, linter, reason string) {
	if l == nil || !l.enabled {
		return
	}

	entry := Entry{
		Timestamp: time.Now().UTC(),
		RunID:     l.runCtx.RunID,
		RepoHash:  l.runCtx.RepoHash,
		RepoPath:  l.runCtx.RepoPath,
		GitHead:   l.runCtx.GitHead,
		Linter:    linter,
		Action:    action,
		Reason:    reason,
	}

	line, err := json.Marshal(entry, json.Deterministic(true))
	if err != nil {
		l.logger.Warnf("Audit ledger: cannot marshal entry: %v", err)

		return
	}

	l.appendLine(append(line, '\n'))
}

// appendLine writes one JSONL line under the mutex. Best-effort.
func (l *Ledger) appendLine(line []byte) {
	l.mu.Lock()
	defer l.mu.Unlock()

	file, err := os.OpenFile(l.path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, filePermissions)
	if err != nil {
		l.logger.Warnf("Audit ledger: cannot open %s: %v", l.path, err)

		return
	}
	defer file.Close()

	if _, err := file.Write(line); err != nil {
		l.logger.Warnf("Audit ledger: write failed: %v", err)
	}
}

// NewRunID generates a timestamped run ID: YYYYMMDD-HHMMSS-<8 hex>.
// The random suffix disambiguates runs that start within the same second.
func NewRunID() string {
	b := make([]byte, runIDSuffixBytes)
	_, _ = rand.Read(b)

	return time.Now().UTC().Format("20060102-150405") + "-" + hex.EncodeToString(b)
}

// RepoHashOf returns the first 16 hex chars of SHA-256 of the absolute repo path,
// isolating per-repo entries in the shared ledger (mirrors BuildFlow's repo_hash).
func RepoHashOf(repoPath string) string {
	abs, err := filepath.Abs(repoPath)
	if err != nil {
		abs = repoPath
	}

	sum := sha256.Sum256([]byte(abs))

	return hex.EncodeToString(sum[:])[:repoHashHexDigits]
}
