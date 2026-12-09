package linter

import (
	"context"
	"fmt"
	"path/filepath"

	"github.com/larsartmann/golangci-lint-auto-configure/pkg/policy"
	"github.com/larsartmann/golangci-lint-auto-configure/pkg/types"
)

// loadPolicy reads the disable-reason sidecar file (if it exists) alongside the
// config file. When the sidecar is present, the fixer projects it into the
// plan overlay: unjustified disables are re-enabled and never-enable linters
// are never added to enable. When the sidecar is absent, all disables are
// respected as before.
func (f *Fixer) loadPolicy(configPath string) {
	sidecarPath := filepath.Join(filepath.Dir(configPath), policy.SidecarFileName)

	pol, err := policy.Load(sidecarPath)
	if err != nil {
		f.logger.Warnf("⚠️  Failed to load policy file %s: %v", sidecarPath, err)

		f.pol = nil

		return
	}

	if pol != nil {
		f.logger.Infof("📋 Loaded policy from %s (%d justified disables, %d never-enable)",
			sidecarPath, len(pol.Disabled), len(pol.NeverEnable))
	}

	f.pol = pol
}

// convergeFixConfig drives the declarative reconciler end to end:
// rescue (unloadable run.go) -> converge (collect -> normalize -> render ->
// plan -> apply) -> save -> audit. I/O and audit live HERE and only here; the
// pipeline itself (Converge) is pure.
func (f *Fixer) convergeFixConfig(
	ctx context.Context,
	cfg *types.Config,
	configPath string,
	priority types.LinterPriority,
	dryRun bool,
) (*types.MigrationResult, error) {
	version := f.detectVersion(ctx)

	// Analyzer contract: the reconciler needs the binary and a parsable
	// version. Failures carry the legacy classified exit codes
	// (Infrastructure 69 for a missing binary, Corruption 65 for garbage
	// version output) instead of degrading silently.
	if f.analyzer != nil {
		if err := f.verifyAnalyzerContract(ctx); err != nil {
			return nil, err
		}
	}

	if err := f.rescueOverspecifiedRunGo(cfg, configPath, dryRun); err != nil {
		return migrationError("rescue run.go", priority, dryRun, configPath, version, err)
	}

	f.loadPolicy(configPath)

	overlay := f.sidecarOverlay(cfg)

	working, normalizeChanges, phaseOneErr := f.convergePhaseOne(
		ctx, cfg, configPath, overlay, priority, dryRun, version,
	)
	if phaseOneErr != nil {
		return nil, phaseOneErr
	}

	return f.convergePhaseTwo(ctx, working, configPath, overlay, priority, dryRun, version, normalizeChanges)
}

// verifyAnalyzerContract proves the analyzer can run: the binary exists and
// its version parses. The classified failure carries the legacy exit codes
// (Infrastructure 69, Corruption 65).
func (f *Fixer) verifyAnalyzerContract(ctx context.Context) error {
	if err := f.analyzer.FindBinary(ctx); err != nil {
		return analysisError("find golangci-lint binary", 0, false, "", "", err)
	}

	if err := f.analyzer.CheckVersion(ctx); err != nil {
		return analysisError("check golangci-lint version", 0, false, "", "", err)
	}

	return nil
}

// convergePhaseOne normalizes WITHOUT analysis (golangci-lint cannot list
// linters for a config still naming removed ones) and persists the
// normalized state so phase two analyzes reality. Returns the working
// config for phase two.
func (f *Fixer) convergePhaseOne(
	ctx context.Context,
	cfg *types.Config,
	configPath string,
	overlay *sidecarOverlay,
	priority types.LinterPriority,
	dryRun bool,
	version string,
) (*types.Config, []Change, error) {
	var neverEnable func(types.LinterName) bool
	if overlay != nil {
		neverEnable = overlay.neverEnable
	}

	baseEnv, envErr := CollectEnvBase(ctx, f.analyzer, f.goVersionProvider, configPath)
	if envErr != nil {
		return nil, nil, analysisError("collect environment", priority, dryRun, configPath, version, envErr)
	}

	normalized, normalizeChanges := NormalizeConfig(cfg, baseEnv.Tool, neverEnable, baseEnv.BinaryKnown, baseEnv.Tech)
	if len(normalizeChanges) > 0 && !dryRun {
		if err := f.configLoader.SaveConfig(normalized, configPath); err != nil {
			return nil, nil, analysisError("save normalized config", priority, dryRun, configPath, version, err)
		}

		return normalized, normalizeChanges, nil
	}

	return cfg, normalizeChanges, nil
}

// convergePhaseTwo collects the full environment (with the analyzer run),
// converges, persists the result, and records the audit trail.
func (f *Fixer) convergePhaseTwo(
	ctx context.Context,
	cfg *types.Config,
	configPath string,
	overlay *sidecarOverlay,
	priority types.LinterPriority,
	dryRun bool,
	version string,
	normalizeChanges []Change,
) (*types.MigrationResult, error) {
	env, envErr := CollectEnv(ctx, f.analyzer, f.goVersionProvider, configPath)
	if envErr != nil {
		return migrationError("collect environment", priority, dryRun, configPath, version, envErr)
	}

	result, err := Converge(ctx, cfg, env, overlay, f.convergeOptions(cfg, priority, dryRun))
	if err != nil {
		return migrationError("converge config", priority, dryRun, configPath, version, err)
	}

	return f.finalizeConvergence(ctx, configPath, result, normalizeChanges, priority, dryRun, version)
}

// finalizeConvergence projects the convergence onto reports, logs, audit, and
// persistence: normalizations from phase one are attached (never
// double-counted), unsupported recommendations are surfaced, and non-dry-run
// results are saved with a post-apply load check.
func (f *Fixer) finalizeConvergence(
	ctx context.Context,
	configPath string,
	result *ConvergeResult,
	normalizeChanges []Change,
	priority types.LinterPriority,
	dryRun bool,
	version string,
) (*types.MigrationResult, error) {
	f.logMergedExclusionRules(result)
	f.warnUnsupportedRecommendations(result)
	f.warnCycleSuppressed(result)

	// Normalizations already persisted in phase one must not be
	// double-counted. Phase one and Converge OVERLAP rather than replace
	// each other: both derive the four shared config passes, Converge alone
	// adds the redundancy pass. Union by change identity keeps every repair
	// exactly once; the overwrite this replaces silently discarded
	// Converge-only repairs (redundancy removals), short-circuiting apply
	// with "already converged" while the report-only path still planned the
	// same drift — a detect/apply divergence (2026-10-17 BuildFlow incident).
	result.NormalizerChanges = mergeNormalizerChanges(normalizeChanges, result.NormalizerChanges)

	total := len(result.NormalizerChanges) + len(result.Plan)

	if outcome := convergenceOutcome(total, result, dryRun); outcome != nil {
		return outcome, nil
	}

	return f.persistConvergence(ctx, configPath, result, total, priority, dryRun, version)
}

// mergeNormalizerChanges unions the phase-one normalizations with the
// in-memory normalizations Converge derived, deduplicating by change
// identity. Both sides derive the shared passes identically, so equal keys
// are the same repair seen twice; a key on only one side is that side's
// exclusive repair (config-shape repairs only phase one runs, the redundancy
// pass only Converge runs). Pure.
func mergeNormalizerChanges(persisted, derived []Change) []Change {
	merged := make([]Change, 0, len(persisted)+len(derived))
	seen := make(map[string]bool, len(persisted)+len(derived))

	for _, change := range persisted {
		seen[change.Key()] = true
		merged = append(merged, change)
	}

	for _, change := range derived {
		if seen[change.Key()] {
			continue
		}

		seen[change.Key()] = true
		merged = append(merged, change)
	}

	return merged
}

// persistConvergence saves the merged config and records the audit trail;
// it is the only non-dry-run path past the no-op outcome.
func (f *Fixer) persistConvergence(
	ctx context.Context,
	configPath string,
	result *ConvergeResult,
	total int,
	priority types.LinterPriority,
	dryRun bool,
	version string,
) (*types.MigrationResult, error) {
	if err := f.configLoader.SaveConfig(result.Merged, configPath); err != nil {
		return migrationError("save converged config", priority, dryRun, configPath, version, err)
	}

	f.recordConvergeAudit(result)
	f.verifyWrittenConfig(ctx, configPath)

	return &types.MigrationResult{
		FixesApplied: total,
		Message:      convergeMessage(total, result),
	}, nil
}

// warnUnsupportedRecommendations surfaces the recommendations withheld
// because the detected binary cannot name them (plugin linters on stock
// binaries): the project qualifies, the binary does not — silence here would
// read as "the tool sees nothing to add".
func (f *Fixer) warnUnsupportedRecommendations(result *ConvergeResult) {
	for _, name := range result.Unsupported {
		tool := "the detected golangci-lint"
		if !result.Env.Tool.IsZero() {
			tool = fmt.Sprintf("golangci-lint %s", result.Env.Tool)
		}

		f.logger.Warnf(
			"⚠️  %s is recommended for this project but %s does not include it; no enable entry was written "+
				"(build a custom golangci-lint binary with the linter as a module plugin to adopt it)",
			name, tool,
		)
	}
}

// warnCycleSuppressed offers the durable signal for every regression-loop
// suppression: the per-machine audit ledger broke this loop, but only a
// committed never-enable sidecar entry protects every other machine and CI.
// Non-interactive by design — the CLI stays scriptable; nothing is written.
func (f *Fixer) warnCycleSuppressed(result *ConvergeResult) {
	for _, name := range result.CycleSuppressed {
		f.logger.Warnf(
			"⚠️  %s: not re-enabled (the audit ledger shows it was auto-enabled before and then removed — remove/re-add loop detected)",
			name,
		)
		f.logger.Warnf("    To make this durable across machines, add to .golangci-lint-auto-configure.yml:")
		f.logger.Warnf("      never-enable:")
		f.logger.Warnf("        %s:", name)
		f.logger.Warnf("          reason: \"removed by maintainer; do not auto-enable\"")
		f.logger.Warnf("          category: convention")
	}
}
