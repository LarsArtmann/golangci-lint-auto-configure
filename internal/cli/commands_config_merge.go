package cli

import (
	"context"

	"charm.land/log/v2"
	"github.com/larsartmann/golangci-lint-auto-configure/pkg/config"
	apperrors "github.com/larsartmann/golangci-lint-auto-configure/pkg/errors"
	"github.com/larsartmann/golangci-lint-auto-configure/pkg/types"
)

// resolveConfigPath finds the config file if not specified, with multiple config warning.
func resolveConfigPath(
	_ context.Context,
	configLoader *config.Loader,
	logger *log.Logger,
	specifiedPath string,
	isDryRun bool,
	noAutoMerge bool,
) (string, error) {
	configFile := specifiedPath
	if configFile == "" {
		configFile = configLoader.FindOrGetDefaultConfigPath(".")
	}

	return resolveWithAutoMerge(configLoader, logger, configFile, isDryRun, noAutoMerge)
}

// resolveConfig is a helper that resolves config path with a custom error prefix.
func resolveConfig(
	ctx context.Context,
	configLoader *config.Loader,
	logger *log.Logger,
	flags *Flags,
	errorPrefix string,
) (string, error) {
	configFile, err := resolveConfigPath(
		ctx,
		configLoader,
		logger,
		flags.ConfigPath,
		flags.DryRun,
		flags.NoAutoMerge,
	)
	if err != nil {
		return "", apperrors.WrapClassifiedf(err, "cli.resolve_config_path",
			"%s", errorPrefix)
	}

	return configFile, nil
}

func resolveWithAutoMerge(
	lister configLister,
	logger *log.Logger,
	configFile string,
	isDryRun bool,
	noAutoMerge bool,
) (string, error) {
	allConfigs := lister.FindAllConfigFiles(".")

	if len(allConfigs) <= 1 || noAutoMerge {
		if len(allConfigs) > 1 {
			logger.Warnf("⚠️  Multiple config files detected but auto-merge is disabled")
			logger.Warnf("   Using primary config: %s", allConfigs[0])
		}

		return configFile, nil
	}

	merger := config.NewMerger(logger)
	logger.Infof("🔄 Auto-merging %d config files...", len(allConfigs))

	return performAutoMerge(merger, logger, allConfigs, isDryRun, configFile)
}

func performAutoMerge(
	merger *config.Merger,
	logger *log.Logger,
	allConfigs []string,
	isDryRun bool,
	fallbackConfig string,
) (string, error) {
	mergedConfig, mergeResult, err := merger.MergeConfigs(allConfigs)
	if err != nil {
		logger.Warnf("⚠️  Failed to merge configs: %v", err)
		logger.Warnf("   Continuing with primary config: %s", allConfigs[0])

		return fallbackConfig, nil
	}

	logger.Infof("✅ Merged configs (primary: %s)", mergeResult.PrimaryConfig)

	if mergeResult.ChangesApplied > 0 {
		logger.Infof("   Applied %d configuration changes", mergeResult.ChangesApplied)
	}

	if isDryRun {
		logger.Infof("🔍 Dry-run mode: would save merged config to %s", mergeResult.PrimaryConfig)
		logger.Infof("   Secondary configs would be removed: %v", mergeResult.MergedConfigs)

		return mergeResult.PrimaryConfig, nil
	}

	return saveMergedConfigAndReturn(merger, mergedConfig, mergeResult, allConfigs, logger)
}

func saveMergedConfigAndReturn(
	merger *config.Merger,
	mergedConfig *types.Config,
	mergeResult *config.MergeResult,
	allConfigs []string,
	logger *log.Logger,
) (string, error) {
	err := merger.SaveMergedConfig(mergedConfig, mergeResult, true)
	if err != nil {
		logger.Warnf("⚠️  Failed to save merged config: %v", err)

		return allConfigs[0], nil
	}

	logger.Infof("💾 Saved merged config to: %s", mergeResult.PrimaryConfig)

	if len(mergeResult.BackedUpConfigs) > 0 {
		logger.Infof("💾 Backups created:")

		for original, backup := range mergeResult.BackedUpConfigs {
			logger.Infof("   %s -> %s", original, backup)
		}
	}

	if len(mergeResult.RemovedConfigs) > 0 {
		logger.Infof("🗑️  Removed secondary configs: %v", mergeResult.RemovedConfigs)
	}

	return mergeResult.PrimaryConfig, nil
}
