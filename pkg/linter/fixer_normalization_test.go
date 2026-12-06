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

	Context("Issues Exit Code Normalization", func() {
		DescribeTable(
			"should normalize issues-exit-code",
			func(configContent, expectedSubstring string) {
				content, err := fixAndRead(fixer, testConfig, configContent, types.LinterPriorityHigh, false)
				Expect(err).NotTo(HaveOccurred())
				Expect(content).To(ContainSubstring(expectedSubstring))
			},
			Entry(
				"set to 1 when missing/zero",
				`version: "2"
run:
  timeout: 5m
linters:
  enable:
    - gosec
`,
				"issues-exit-code: 1",
			),
			Entry(
				"preserve existing non-zero value",
				`version: "2"
run:
  timeout: 5m
  issues-exit-code: 2
linters:
  enable:
    - gosec
`,
				"issues-exit-code: 2",
			),
		)
	})

	Context("Output Formats Normalization", func() {
		It("should set output.formats when missing", func() {
			fixHighPriorityAndContain(fixer, testConfig, `version: "2"
linters:
  enable:
    - gosec
`, "output:", "formats:")
		})
	})
})
