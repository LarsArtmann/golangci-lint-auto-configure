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

	Context("Default Formatter Settings", func() {
		It("should inject golines max-len when golines formatter is enabled", func() {
			fixHighPriorityAndContain(fixer, testConfig, `version: "2"
linters:
  enable:
    - gosec
    - lll
`, "golines:", "max-len")
		})

		It("should not overwrite existing golines settings", func() {
			fixHighPriorityContainAndNotContain(fixer, testConfig, `version: "2"
linters:
  enable:
    - gosec
    - lll
formatters:
  settings:
    golines:
      max-len: 100
`, []string{"max-len: 100"}, []string{"max-len: 120"})
		})
	})

	Context("Default Exclusion Rules", func() {
		It("should add test file exclusion rules", func() {
			configContent := `version: "2"
linters:
  enable:
    - gosec
`
			content, err := fixAndRead(fixer, testConfig, configContent, types.LinterPriorityHigh, false)
			Expect(err).NotTo(HaveOccurred())
			Expect(content).To(ContainSubstring("_test\\.go"))
			Expect(content).To(ContainSubstring("exhaustruct"))
			Expect(content).To(ContainSubstring("funlen"))
			Expect(content).To(ContainSubstring("cyclop"))
		})

		It("should not duplicate existing test exclusion rules", func() {
			configContent := `version: "2"
linters:
  enable:
    - gosec
  exclusions:
    rules:
      - path: _test\.go
        linters:
          - exhaustruct
          - testpackage
          - gochecknoglobals
          - funlen
          - cyclop
          - goconst
      - path: _test\.go
        text: unused
        linters:
          - unused
`
			content, err := fixAndRead(fixer, testConfig, configContent, types.LinterPriorityHigh, false)
			Expect(err).NotTo(HaveOccurred())

			testRuleCount := countSubstring(content, "_test\\.go")
			Expect(testRuleCount).To(Equal(2))

			By("propagating new default linters into the existing rule")
			Expect(content).To(ContainSubstring("gosec"))
			Expect(content).To(ContainSubstring("errcheck"))
			Expect(content).To(ContainSubstring("wrapcheck"))
		})

		It("should preserve user-added linters in merged exclusion rules", func() {
			configContent := `version: "2"
linters:
  enable:
    - gosec
  exclusions:
    rules:
      - path: _test\.go
        linters:
          - mycustomlinter
          - exhaustruct
`
			content, err := fixAndRead(fixer, testConfig, configContent, types.LinterPriorityHigh, false)
			Expect(err).NotTo(HaveOccurred())

			By("keeping the user's custom linter")
			Expect(content).To(ContainSubstring("mycustomlinter"))

			By("also containing the default linters")
			Expect(content).To(ContainSubstring("gosec"))
			Expect(content).To(ContainSubstring("errcheck"))
		})

		It("should add .gen.go to default exclusion paths", func() {
			fixHighPriorityAndContain(fixer, testConfig, `version: "2"
linters:
  enable:
    - gosec
`, `\.gen\.go$`)
		})
	})

	Context("Default Exclusion Paths", func() {
		It("should add _templ.go$ and vendor/ to linters exclusions", func() {
			fixHighPriorityAndContain(fixer, testConfig, `version: "2"
linters:
  enable:
    - gosec
`, "_templ\\.go$", "vendor/")
		})

		It("should add _templ.go$ to formatters exclusions", func() {
			fixHighPriorityAndContain(fixer, testConfig, `version: "2"
linters:
  enable:
    - gosec
`, "vendor/")
		})

		It("should not duplicate already-present default exclusion paths", func() {
			configContent := `version: "2"
linters:
  enable:
    - gosec
  exclusions:
    paths:
      - _templ\.go$
      - vendor/
formatters:
  exclusions:
    paths:
      - _templ\.go$
`
			content, err := fixAndRead(fixer, testConfig, configContent, types.LinterPriorityHigh, false)
			Expect(err).NotTo(HaveOccurred())

			templCount := countSubstring(content, "_templ\\.go$")
			Expect(templCount).To(Equal(2)) // once in linters, once in formatters

			vendorCount := countSubstring(content, "vendor/")
			Expect(vendorCount).To(Equal(1)) // only in linters
		})

		It("should preserve existing exclusion paths while adding defaults", func() {
			fixHighPriorityAndContain(fixer, testConfig, `version: "2"
linters:
  enable:
    - gosec
  exclusions:
    paths:
      - custom_path/
`, "custom_path/", "_templ\\.go$", "vendor/")
		})
	})
})
