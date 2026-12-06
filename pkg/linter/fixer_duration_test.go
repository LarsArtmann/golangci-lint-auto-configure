package linter_test

import (
	"os"
	"path/filepath"

	"charm.land/log/v2"
	"github.com/larsartmann/golangci-lint-auto-configure/pkg/config"
	"github.com/larsartmann/golangci-lint-auto-configure/pkg/linter"
	"github.com/larsartmann/golangci-lint-auto-configure/pkg/types"
	. "github.com/onsi/ginkgo/v2"
)

// timeoutTestConfig generates a test config with the given timeout value.
func timeoutTestConfig(timeout string) string {
	return `version: "2"
run:
  timeout: ` + timeout + `
linters:
  enable:
    - gosec
`
}

// testTimeoutFixResult is a helper for testing timeout fixes with consistent parameters.
func testTimeoutFixResult(fixer *linter.Fixer, configPath, inputTimeout, expectedTimeout string, dryRun bool) {
	testFixResult(
		fixer,
		configPath,
		timeoutTestConfig(inputTimeout),
		types.LinterPriorityCritical,
		dryRun,
		"timeout: "+expectedTimeout,
	)
}

var _ = Describe("Fixer", func() {
	var (
		fixer       *linter.Fixer
		analyzer    *linter.Analyzer
		testConfig  string
		logger      *log.Logger
		configTypes types.ConfigLoader
	)

	BeforeEach(func() {
		logger = log.NewWithOptions(os.Stdout, log.Options{Level: log.ErrorLevel})
		analyzer = linter.NewAnalyzer(logger)
		configTypes = config.NewLoader(logger)
		fixer = linter.NewFixer(logger, analyzer, configTypes)

		testDir := GinkgoT().TempDir()
		testConfig = filepath.Join(testDir, ".golangci.yml")
	})

	Context("Invalid Duration Fields", func() {
		It("should fix empty timeout field", func() {
			testTimeoutFixResult(fixer, testConfig, `""`, `5m`, false)
		})

		It("should fix invalid timeout format", func() {
			testTimeoutFixResult(fixer, testConfig, `invalid`, `5m`, false)
		})

		It("should keep valid timeout unchanged", func() {
			testTimeoutFixResult(fixer, testConfig, `10m`, `10m`, true)
		})

		It("should NOT fix invalid timeout in dry-run mode (file unchanged)", func() {
			testTimeoutFixResult(fixer, testConfig, `""`, `"`, true)
		})
	})
})
