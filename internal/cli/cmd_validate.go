package cli

import (
	"os/exec"

	"charm.land/log/v2"
	errorfamily "github.com/larsartmann/go-error-family"
	"github.com/larsartmann/golangci-lint-auto-configure/pkg/config"
	"github.com/larsartmann/golangci-lint-auto-configure/pkg/constants"
	apperrors "github.com/larsartmann/golangci-lint-auto-configure/pkg/errors"
	"github.com/larsartmann/golangci-lint-auto-configure/pkg/types"
	"github.com/spf13/cobra"
)

func newValidateCommand(builder *CommandBuilder) *cobra.Command {
	var skipGolangciLint bool

	cmd := builder.Build(
		"validate", "Validate golangci-lint configuration",
		func(cmd *cobra.Command, _ []string) error {
			return runValidate(
				cmd,
				builder.Logger(),
				builder.ConfigLoader(),
				builder.Flags(),
				skipGolangciLint,
			)
		},
		WithLong(`Validates the golangci-lint configuration file.

This command performs two levels of validation:
1. Basic YAML parsing and structure validation
2. Schema validation using golangci-lint config verify

Use --skip-golangci-lint to skip the schema validation (faster).
Use --verbose to see detailed validation output.
Use --format sarif to output results as SARIF.`),
	)

	cmd.Flags().
		BoolVar(&skipGolangciLint, "skip-golangci-lint", false, "Skip golangci-lint schema validation")

	return cmd
}

func runValidate(
	cmd *cobra.Command,
	logger *log.Logger,
	configLoader *config.Loader,
	flags *Flags,
	skipGolangciLint bool,
) error {
	setLogLevel(logger, flags.Verbose)

	configFile, err := resolveValidateConfig(cmd, configLoader, logger, flags, skipGolangciLint)
	if err != nil {
		return apperrors.WrapClassified(err, "validate.resolve_config", "resolve config")
	}

	logger.Infof("Validating configuration: %s", configFile)

	err = validateConfig(configLoader, logger, configFile, flags.ReportFormat)
	if err != nil {
		return apperrors.WrapClassified(err, "validate.config", "validate config")
	}

	if skipGolangciLint {
		logger.Infof("✅ Configuration is valid")

		return nil
	}

	return runSchemaValidation(cmd, configFile, logger)
}

func resolveValidateConfig(
	cmd *cobra.Command,
	configLoader *config.Loader,
	logger *log.Logger,
	flags *Flags,
	_ bool,
) (string, error) {
	return resolveConfig(cmd.Context(), configLoader, logger, flags, "resolve config path")
}

func validateConfig(
	configLoader *config.Loader,
	logger *log.Logger,
	configFile string,
	reportFormat string,
) error {
	err := validateLoadedConfig(
		configLoader,
		logger,
		configFile,
		reportFormat,
	) //art-dupl:accept standard Go early-return idiom
	if err == nil {
		return nil
	}

	return apperrors.WrapClassified(
		err,
		"validate.loaded_config",
		"validate loaded config",
	)
}

func validateLoadedConfig(
	loader loadedConfigValidator,
	logger *log.Logger,
	configFile string,
	reportFormat string,
) error {
	cfg, loadErr := loader.LoadConfig(configFile)
	if loadErr != nil {
		if reportFormat == formatSARIF {
			return outputValidationSARIF(nil, configFile, []error{loadErr})
		}

		return logAndFailLoad(logger, loadErr)
	}

	logger.Infof("✓ Basic structure valid")

	validationErrors := loader.ValidateConfig(cfg)
	if len(validationErrors) > 0 {
		if reportFormat == formatSARIF {
			return outputValidationSARIF(cfg, configFile, validationErrors)
		}

		return logAndFailValidation(logger, validationErrors)
	}

	logger.Infof("✓ Internal validation passed")

	return checkConfigHealth(cfg, logger, configFile, reportFormat)
}

func checkConfigHealth(
	cfg *types.Config,
	logger *log.Logger,
	configFile string,
	reportFormat string,
) error {
	health := types.CheckConfigHealthWithCriticalLinters(cfg, constants.CriticalLinters())

	if health.IsHealthy() {
		logger.Infof("✓ Config health check passed")

		return nil
	}

	if reportFormat == formatSARIF {
		return outputHealthSARIF(health, configFile, logger)
	}

	logHealthIssues(logger, health)

	return errorfamily.WrapRejectionf(apperrors.ErrConfigValidationFailed, "validate.health",
		"%d health issues (%d critical, %d warning)",
		len(health.Issues), len(health.CriticalIssues()), len(health.WarningIssues()))
}

func logAndFailLoad(logger *log.Logger, err error) error {
	logger.Errorf("❌ Failed to load configuration")

	return apperrors.WrapClassified(err, "validate.load_config", "failed to load config")
}

func logAndFailValidation(logger *log.Logger, validationErrors []error) error {
	logger.Errorf("❌ Internal validation failed:")

	for _, e := range validationErrors {
		logger.Errorf("  - %v", e)
	}

	return errorfamily.WrapRejectionf(apperrors.ErrConfigValidationFailed, "validate.internal",
		"%d validation errors", len(validationErrors))
}

func runSchemaValidation(cmd *cobra.Command, configFile string, logger *log.Logger) error {
	logger.Infof("Running golangci-lint schema validation...")

	verifyCmd := exec.CommandContext( //nolint:gosec // configFile is resolved and validated by config loader before reaching this point
		cmd.Context(),
		constants.GolangciLintBinaryName,
		"config",
		"verify",
		"--config",
		configFile,
	)

	output, err := verifyCmd.CombinedOutput()
	if err != nil {
		logger.Errorf("❌ Schema validation failed:")
		logger.Errorf("%s", string(output))

		return apperrors.WrapClassified(err, "validate.schema_verify",
			"golangci-lint config verify failed")
	}

	if len(output) > 0 {
		logger.Infof("%s", string(output))
	}

	logger.Infof("✓ Schema validation passed")
	logger.Infof("✅ Configuration is valid")

	return nil
}
