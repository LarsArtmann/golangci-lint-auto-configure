package linter_test

import (
	"context"
	"os"
	"path/filepath"

	"charm.land/log/v2"
	"github.com/larsartmann/golangci-lint-auto-configure/pkg/config"
	"github.com/larsartmann/golangci-lint-auto-configure/pkg/linter"
	"github.com/larsartmann/golangci-lint-auto-configure/pkg/types"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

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

	Context("Dry-Run Accuracy", func() {
		It("should count config-level fixes in dry-run mode", func() {
			configContent := `version: "2"
linters:
  enable:
    - gosec
    - ginkgolinter
`
			writeConfig(testConfig, configContent)
			result, err := fixer.FixConfig(
				context.Background(), testConfig, types.LinterPriorityHigh, true,
			)
			Expect(err).NotTo(HaveOccurred())
			Expect(result.IsSuccess()).To(BeTrue())
			Expect(result.FixesApplied).To(BeNumerically(">", 0))
		})

		It("should not modify the file in dry-run mode", func() {
			configContent := `version: "2"
linters:
  enable:
    - gosec
`
			writeConfig(testConfig, configContent)
			_, err := fixer.FixConfig(
				context.Background(), testConfig, types.LinterPriorityHigh, true,
			)
			Expect(err).NotTo(HaveOccurred())

			content, err := os.ReadFile(testConfig)
			Expect(err).NotTo(HaveOccurred())
			Expect(string(content)).To(ContainSubstring("version: \"2\""))
			Expect(string(content)).NotTo(ContainSubstring("max-issues-per-linter"))
			Expect(string(content)).NotTo(ContainSubstring("goexperiment"))
		})
	})

	Context("Idempotency", func() {
		It("should report 0 fixes on second run", func() {
			configContent := `version: "2"
linters:
  enable:
    - gosec
`
			// First run — applies all fixes
			content, err := fixAndRead(fixer, testConfig, configContent, types.LinterPriorityHigh, false)
			Expect(err).NotTo(HaveOccurred())

			// Second run — should be a no-op
			writeConfig(testConfig, content)
			result, err := fixer.FixConfig(
				context.Background(), testConfig, types.LinterPriorityHigh, false,
			)
			Expect(err).NotTo(HaveOccurred())
			Expect(result.FixesApplied).To(Equal(0))
		})
	})
})
