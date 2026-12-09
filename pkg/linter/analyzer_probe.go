package linter

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/larsartmann/golangci-lint-auto-configure/pkg/constants"
	apperrors "github.com/larsartmann/golangci-lint-auto-configure/pkg/errors"
)

// FindBinary finds the golangci-lint binary in PATH.
// It warns if multiple golangci-lint binaries are found in different PATH entries —
// exactly once: resolution is memoized per Analyzer, and the converge pipeline
// calls this five times per fix run (detectVersion, verifyAnalyzerContract,
// phase-one env, phase-two env, AnalyzeConfig), each of which re-scanned PATH
// and re-emitted the duplicate-binary warning (2026-11-15 BuildFlow report).
// A failed lookup keeps the memo empty so a later call retries for real.
func (a *Analyzer) FindBinary(_ context.Context) error {
	a.resolveMu.Lock()
	defer a.resolveMu.Unlock()

	if a.golangciLintPath != "" {
		return nil
	}

	path, err := exec.LookPath(constants.GolangciLintBinaryName)
	if err != nil {
		return apperrors.NewAnalysisError("golangci-lint not found in PATH", "", err)
	}

	a.golangciLintPath = path

	if allPaths := lookupAll(constants.GolangciLintBinaryName); len(allPaths) > 1 {
		a.logger.Warnf(
			"Multiple golangci-lint binaries found in PATH (%s); "+
				"using %s — consider removing duplicates to avoid ambiguity",
			strings.Join(allPaths, ", "), path,
		)
	}

	return nil
}

// lookupAll searches every directory in PATH for the named executable
// and returns all matching absolute paths in order.
func lookupAll(name string) []string {
	pathEnv := os.Getenv("PATH")
	if pathEnv == "" {
		return nil
	}

	var found []string

	for _, dir := range filepath.SplitList(pathEnv) {
		candidate := filepath.Join(dir, name)
		if info, err := os.Stat(candidate); err == nil && //nolint:gosec // PATH entries are trusted
			!info.IsDir() && isExecutable(info) {
			if abs, err := filepath.Abs(candidate); err == nil {
				found = append(found, abs)
			}
		}
	}

	return found
}

// isExecutable checks whether the file mode has any execute bit set.
func isExecutable(info os.FileInfo) bool {
	return info.Mode().Perm()&0o111 != 0
}
