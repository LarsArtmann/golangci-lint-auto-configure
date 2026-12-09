package linter

import (
	"context"
	"strconv"
	"strings"

	"github.com/larsartmann/golangci-lint-auto-configure/pkg/types"
)

// configLoadVerifier is the post-apply tripwire surface of the concrete
// *Analyzer (duck-typed like the probe so test doubles skip it).
type configLoadVerifier interface {
	VerifyConfigLoads(ctx context.Context, configPath string) error
}

// verifyWrittenConfig proves the saved config loads with the detected
// binary. Best-effort by design: analyzers without the verifier skip it, and
// a failed verification warns loudly instead of failing the run (the write
// already happened; the check mode is the gating surface that repeats it).
func (f *Fixer) verifyWrittenConfig(ctx context.Context, configPath string) {
	verifier, ok := f.analyzer.(configLoadVerifier)
	if !ok {
		return
	}

	if err := verifier.VerifyConfigLoads(ctx, configPath); err != nil {
		f.logger.Warnf("⚠️  golangci-lint cannot load the config that was just written (%s):", configPath)
		f.logger.Warnf("   %v", err)
		f.logger.Warnf("   Re-run with --check and inspect the last change; this write breaks linting until repaired")
	}
}

// convergeOptions bundles the fixer's user-intent flips for one run.
func (f *Fixer) convergeOptions(
	cfg *types.Config,
	priority types.LinterPriority,
	dryRun bool,
) ConvergeOptions {
	return ConvergeOptions{
		Priority:        priority,
		DryRun:          dryRun,
		ForceSettings:   f.forceSettings,
		Pragmatic:       f.pragmatic,
		CycleSuppressed: f.cycleSuppressionCandidates(cfg),
		NeverEnable:     f.pol.IsNeverEnable,
	}
}

// convergenceOutcome returns the early MigrationResult for dry runs and
// no-op runs; nil means "persist the merged config".
func convergenceOutcome(total int, result *ConvergeResult, dryRun bool) *types.MigrationResult {
	if dryRun {
		return &types.MigrationResult{
			FixesApplied: total,
			Message:      dryRunMessage(total, result),
			NextSteps:    []string{"Run without --dry-run to apply the plan"},
			DryRun:       true,
		}
	}

	if total == 0 {
		return &types.MigrationResult{
			Message: "Config already converged - no changes needed",
		}
	}

	return nil
}

func dryRunMessage(total int, result *ConvergeResult) string {
	if total == 0 {
		return "Dry run: config already converged - no changes needed"
	}

	return "Dry run: " + result.Report()
}

func convergeMessage(total int, result *ConvergeResult) string {
	var message strings.Builder

	message.WriteString("Converged config: applied ")
	message.WriteString(strconv.Itoa(total))
	message.WriteString(" changes (")
	message.WriteString(strconv.Itoa(len(result.NormalizerChanges)))
	message.WriteString(" normalized, ")
	message.WriteString(strconv.Itoa(len(result.Plan)))
	message.WriteString(" planned)")

	return message.String()
}
