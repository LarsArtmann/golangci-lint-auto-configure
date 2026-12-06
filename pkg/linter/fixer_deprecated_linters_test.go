package linter_test

import (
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

	Context("Deprecated Linters", func() {
		It("should detect deprecated linter wsl and suggest wsl_v5", func() {
			configContent := `version: "2"
run:
  timeout: 5m
linters:
  enable:
    - gosec
    - wsl
`
			testDeprecatedLinterDryRun(fixer, testConfig, configContent)
		})

		It("should handle config with only deprecated linters", func() {
			configContent := `version: "2"
run:
  timeout: 5m
linters:
  enable:
    - wsl
`
			testDeprecatedLinterDryRun(fixer, testConfig, configContent)
		})

		DescribeTable(
			"should fix deprecated linters in non-dry-run mode",
			func(linterName, replacement, absentSubstr string) {
				testLinterModification(
					fixer, testConfig, linterName,
					types.LinterPriorityHigh, false,
					func(content string) {
						Expect(content).To(ContainSubstring(replacement))
						Expect(content).NotTo(ContainSubstring(absentSubstr))
					},
				)
			},
			Entry("wsl -> wsl_v5", "wsl", "wsl_v5", "wsl:"),
			Entry("gomodguard -> gomodguard_v2", "gomodguard", "gomodguard_v2", "- gomodguard\n"),
			Entry("exhaustruct -> exhaustruct_v5", "exhaustruct", "exhaustruct_v5", "- exhaustruct\n"),
		)

		It("should detect deprecated linter gomodguard and suggest gomodguard_v2", func() {
			configContent := `version: "2"
run:
  timeout: 5m
linters:
  enable:
    - gosec
    - gomodguard
`
			testDeprecatedLinterDryRun(fixer, testConfig, configContent)
		})

		It("should migrate gomodguard settings to gomodguard_v2", func() {
			configContent := `version: "2"
run:
  timeout: 5m
linters:
  enable:
    - gosec
    - gomodguard
  settings:
    gomodguard:
      allowed:
        modules:
          - golang.org/x/mod
`
			writeConfig(testConfig, configContent)
			content, err := fixAndRead(fixer, testConfig, configContent, types.LinterPriorityHigh, false)
			Expect(err).NotTo(HaveOccurred())
			Expect(content).To(ContainSubstring("gomodguard_v2"))
			Expect(content).To(ContainSubstring("golang.org/x/mod"))
			Expect(content).NotTo(ContainSubstring("- gomodguard\n"))
		})
	})
})
