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

	Context("Typecheck Linter", func() {
		It("should remove typecheck from enabled linters", func() {
			fixHighPriorityContainAndNotContain(fixer, testConfig, `version: "2"
run:
  timeout: 5m
linters:
  enable:
    - gosec
    - typecheck
`, []string{"gosec"}, []string{"- typecheck"})
		})

		It("should remove typecheck from disabled linters", func() {
			configContent := `version: "2"
run:
  timeout: 5m
linters:
  enable:
    - gosec
  disable:
    - typecheck
`
			content, err := fixAndRead(fixer, testConfig, configContent, types.LinterPriorityHigh, false)
			Expect(err).NotTo(HaveOccurred())
			Expect(content).NotTo(ContainSubstring("typecheck"))
		})

		It("should handle typecheck in dry-run mode", func() {
			configContent := `version: "2"
run:
  timeout: 5m
linters:
  enable:
    - typecheck
`
			testDeprecatedLinterDryRun(fixer, testConfig, configContent)
		})
	})
})
