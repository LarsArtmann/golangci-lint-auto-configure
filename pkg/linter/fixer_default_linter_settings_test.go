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

	Context("Default Linter Settings", func() {
		It("should inject ireturn defaults when ireturn is enabled without settings", func() {
			configContent := `version: "2"
linters:
  enable:
    - gosec
    - ireturn
`
			content, err := fixAndRead(fixer, testConfig, configContent, types.LinterPriorityMedium, false)
			Expect(err).NotTo(HaveOccurred())
			Expect(content).To(ContainSubstring("ireturn:"))
			Expect(content).To(ContainSubstring("generic"))
		})

		It("should not overwrite existing linter settings", func() {
			configContent := `version: "2"
linters:
  enable:
    - gosec
    - ireturn
  settings:
    ireturn:
      accept:
        - error
        - empty
`
			content, err := fixAndRead(fixer, testConfig, configContent, types.LinterPriorityMedium, false)
			Expect(err).NotTo(HaveOccurred())
			Expect(content).To(ContainSubstring("ireturn:"))
			Expect(content).NotTo(ContainSubstring("generic"))
		})

		It("should inject defaults for multiple linters simultaneously", func() {
			configContent := `version: "2"
linters:
  enable:
    - gosec
    - ireturn
    - makezero
`
			content, err := fixAndRead(fixer, testConfig, configContent, types.LinterPriorityMedium, false)
			Expect(err).NotTo(HaveOccurred())
			Expect(content).To(ContainSubstring("ireturn:"))
			Expect(content).To(ContainSubstring("generic"))
			Expect(content).To(ContainSubstring("makezero:"))
			Expect(content).To(ContainSubstring("always: true"))
		})

		It("should inject revive defaults when revive is enabled without settings", func() {
			fixHighPriorityAndContain(fixer, testConfig, `version: "2"
linters:
  enable:
    - gosec
    - revive
`, "revive:", "exported", "package-comments")
		})

		It("should inject varnamelen defaults when varnamelen is enabled", func() {
			configContent := `version: "2"
linters:
  enable:
    - gosec
    - varnamelen
`
			content, err := fixAndRead(fixer, testConfig, configContent, types.LinterPriorityMedium, false)
			Expect(err).NotTo(HaveOccurred())
			Expect(content).To(ContainSubstring("varnamelen:"))
			Expect(content).To(ContainSubstring("ignore-map-index-ok"))
			Expect(content).To(ContainSubstring("ignore-type-assert-ok"))
		})

		It("should inject gomoddirectives defaults when enabled", func() {
			fixHighPriorityAndContain(fixer, testConfig, `version: "2"
linters:
  enable:
    - gosec
    - gomoddirectives
`, "gomoddirectives:", "replace-local")
		})

		It("should inject cyclop defaults when cyclop is enabled", func() {
			fixHighPriorityAndContain(fixer, testConfig, `version: "2"
linters:
  enable:
    - gosec
    - cyclop
`, "cyclop:", "max-complexity")
		})

		It("should inject makezero defaults when makezero is enabled", func() {
			configContent := `version: "2"
linters:
  enable:
    - gosec
    - makezero
`
			content, err := fixAndRead(fixer, testConfig, configContent, types.LinterPriorityMedium, false)
			Expect(err).NotTo(HaveOccurred())
			Expect(content).To(ContainSubstring("makezero:"))
			Expect(content).To(ContainSubstring("always: true"))
		})

		It("should not overwrite existing makezero settings", func() {
			configContent := `version: "2"
linters:
  enable:
    - gosec
    - makezero
  settings:
    makezero:
      always: false
`
			content, err := fixAndRead(fixer, testConfig, configContent, types.LinterPriorityMedium, false)
			Expect(err).NotTo(HaveOccurred())
			Expect(content).To(ContainSubstring("makezero:"))
			Expect(content).To(ContainSubstring("always: false"))
			Expect(content).NotTo(ContainSubstring("always: true"))
		})

		It("should inject exhaustruct_v5 stdlib ignore-patterns when exhaustruct is enabled", func() {
			configContent := `version: "2"
linters:
  enable:
    - gosec
    - exhaustruct
`
			content, err := fixAndRead(fixer, testConfig, configContent, types.LinterPriorityMedium, false)
			Expect(err).NotTo(HaveOccurred())

			By("replacing the deprecated exhaustruct with exhaustruct_v5")
			Expect(content).To(ContainSubstring("exhaustruct_v5:"))
			Expect(content).To(ContainSubstring("ignore-patterns:"))
			Expect(content).NotTo(ContainSubstring("exhaustruct:"))
			Expect(content).To(ContainSubstring("net/http.Client"))
			Expect(content).To(ContainSubstring("net/http.Server"))
			Expect(content).To(ContainSubstring("os/exec.Cmd"))
		})

		It("should inject gosec excludes when gosec is enabled without settings", func() {
			configContent := `version: "2"
linters:
  enable:
    - errcheck
    - gosec
`
			content, err := fixAndRead(fixer, testConfig, configContent, types.LinterPriorityMedium, false)
			Expect(err).NotTo(HaveOccurred())
			Expect(content).To(ContainSubstring("gosec:"))
			Expect(content).To(ContainSubstring("G304"))
			Expect(content).To(ContainSubstring("G115"))
			Expect(content).ToNot(ContainSubstring("G104"))
		})

		It("should inject errcheck exclude-functions when errcheck is enabled without settings", func() {
			configContent := `version: "2"
linters:
  enable:
    - gosec
    - errcheck
`
			content, err := fixAndRead(fixer, testConfig, configContent, types.LinterPriorityMedium, false)
			Expect(err).NotTo(HaveOccurred())
			Expect(content).To(ContainSubstring("errcheck:"))
			Expect(content).To(ContainSubstring("exclude-functions"))
			Expect(content).To(ContainSubstring("(*os.File).Close"))
			Expect(content).To(ContainSubstring("fmt.Fprintf"))
		})
	})

	Context("NeverAutoEnable Linters (exhaustruct_v5 round-trip)", func() {
		It(
			"should preserve a manually-enabled exhaustruct as exhaustruct_v5 in the enable list, inject safe defaults, and add test exclusions",
			func() {
				configContent := `version: "2"
linters:
  enable:
    - gosec
    - exhaustruct
`
				content, err := fixAndRead(fixer, testConfig, configContent, types.LinterPriorityHigh, false)
				Expect(err).NotTo(HaveOccurred())

				By("keeping the (migrated) linter in the enable list")

				loaded, loadErr := configTypes.LoadConfig(testConfig)
				Expect(loadErr).NotTo(HaveOccurred())
				Expect(configTypes.GetLintersEnabled(loaded)).To(ContainElement(types.LinterName("exhaustruct_v5")))
				Expect(configTypes.GetLintersDisabled(loaded)).NotTo(ContainElement(types.LinterName("exhaustruct_v5")))

				By("injecting exhaustruct_v5 safe defaults")
				Expect(content).To(ContainSubstring("exhaustruct_v5:"))
				Expect(content).To(ContainSubstring("net/http.Client"))

				By("adding the _test.go exclusion rule referencing exhaustruct_v5")
				Expect(content).To(ContainSubstring("_test\\.go"))
			},
		)

		It("should not strip exhaustruct_v5 even when the disable list already contains other linters", func() {
			configContent := `version: "2"
linters:
  enable:
    - gosec
    - exhaustruct
  disable:
    - funcorder
`
			_, err := fixAndRead(fixer, testConfig, configContent, types.LinterPriorityHigh, false)
			Expect(err).NotTo(HaveOccurred())

			loaded, loadErr := configTypes.LoadConfig(testConfig)
			Expect(loadErr).NotTo(HaveOccurred())
			Expect(configTypes.GetLintersEnabled(loaded)).To(ContainElement(types.LinterName("exhaustruct_v5")))
			Expect(configTypes.GetLintersDisabled(loaded)).NotTo(ContainElement(types.LinterName("exhaustruct_v5")))
		})
	})
})
