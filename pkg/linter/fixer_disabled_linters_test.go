package linter_test

import (
	"context"
	"os"
	"path/filepath"

	"charm.land/log/v2"
	"github.com/larsartmann/golangci-lint-auto-configure/pkg/audit"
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

	Context("Disabled Linters", func() {
		It("should move noinlineerr from enable to disable", func() {
			configContent := `version: "2"
linters:
  enable:
    - gosec
    - noinlineerr
`
			writeConfig(testConfig, configContent)
			_, err := fixer.FixConfig(context.Background(), testConfig, types.LinterPriorityHigh, false)
			Expect(err).NotTo(HaveOccurred())

			parsed, err := configTypes.LoadConfig(testConfig)
			Expect(err).NotTo(HaveOccurred())
			Expect(parsed.Linters.Enable).NotTo(ContainElement(types.LinterName("noinlineerr")))
			Expect(parsed.Linters.Disable).To(ContainElement(types.LinterName("noinlineerr")))
		})

		It("should respect depguard when manually enabled (never-auto-enable)", func() {
			configContent := `version: "2"
linters:
  enable:
    - gosec
    - depguard
`
			writeConfig(testConfig, configContent)
			_, err := fixer.FixConfig(context.Background(), testConfig, types.LinterPriorityHigh, false)
			Expect(err).NotTo(HaveOccurred())

			parsed, err := configTypes.LoadConfig(testConfig)
			Expect(err).NotTo(HaveOccurred())
			Expect(parsed.Linters.Enable).To(ContainElement(types.LinterName("depguard")))
			Expect(parsed.Linters.Disable).NotTo(ContainElement(types.LinterName("depguard")))
		})
	})

	Context("User-Disabled Linters", func() {
		It("should preserve the user's disable list across a configure run", func() {
			configContent := `version: "2"
linters:
  enable:
    - gosec
  disable:
    - mnd
    - varnamelen`
			writeConfig(testConfig, configContent)
			_, err := fixer.FixConfig(context.Background(), testConfig, types.LinterPriorityMedium, false)
			Expect(err).NotTo(HaveOccurred())

			parsed, err := configTypes.LoadConfig(testConfig)
			Expect(err).NotTo(HaveOccurred())
			Expect(parsed.Linters.Disable).To(ContainElement(types.LinterName("mnd")))
			Expect(parsed.Linters.Disable).To(ContainElement(types.LinterName("varnamelen")))
		})

		It("should not re-add a recommended linter that is in the disable list", func() {
			configContent := `version: "2"
linters:
  enable:
    - gosec
  disable:
    - ireturn`
			writeConfig(testConfig, configContent)
			_, err := fixer.FixConfig(context.Background(), testConfig, types.LinterPriorityMedium, false)
			Expect(err).NotTo(HaveOccurred())

			parsed, err := configTypes.LoadConfig(testConfig)
			Expect(err).NotTo(HaveOccurred())
			Expect(parsed.Linters.Enable).NotTo(ContainElement(types.LinterName("ireturn")))
			Expect(parsed.Linters.Disable).To(ContainElement(types.LinterName("ireturn")))
		})

		It("should preserve the disable list across repeated runs (idempotency)", func() {
			configContent := `version: "2"
linters:
  enable:
    - gosec
  disable:
    - mnd
    - tagalign
    - varnamelen`
			writeConfig(testConfig, configContent)
			_, err := fixer.FixConfig(context.Background(), testConfig, types.LinterPriorityMedium, false)
			Expect(err).NotTo(HaveOccurred())

			afterFirst, err := configTypes.LoadConfig(testConfig)
			Expect(err).NotTo(HaveOccurred())

			_, err = fixer.FixConfig(context.Background(), testConfig, types.LinterPriorityMedium, false)
			Expect(err).NotTo(HaveOccurred())

			afterSecond, err := configTypes.LoadConfig(testConfig)
			Expect(err).NotTo(HaveOccurred())

			Expect(
				afterSecond.Linters.Disable,
			).To(ContainElements(types.LinterName("mnd"), types.LinterName("tagalign"), types.LinterName("varnamelen")))
			Expect(afterSecond.Linters.Enable).NotTo(ContainElement(types.LinterName("mnd")))
			Expect(afterSecond.Linters.Disable).To(Equal(afterFirst.Linters.Disable))
		})

		It("should prune orphaned settings blocks for disabled linters", func() {
			configContent := `version: "2"
linters:
  enable:
    - gosec
  disable:
    - mnd
  settings:
    mnd:
      checks:
        - argument
        - case
    gosec:
      excludes:
        - G104`
			writeConfig(testConfig, configContent)
			_, err := fixer.FixConfig(context.Background(), testConfig, types.LinterPriorityMedium, false)
			Expect(err).NotTo(HaveOccurred())

			parsed, err := configTypes.LoadConfig(testConfig)
			Expect(err).NotTo(HaveOccurred())
			Expect(parsed.Linters.Settings).NotTo(HaveKey("mnd"))
			Expect(parsed.Linters.Settings).To(HaveKey("gosec"))
		})

		It("keeps settings for linters that run via the standard default set", func() {
			configContent := `version: "2"
linters:
  settings:
    unused:
      field-alignment: struct
    mnd:
      checks:
        - argument`
			// At PriorityCritical, `unused` (high) is not rendered into the
			// enable set, but the binary runs it anyway via the implicit
			// standard default — its settings are live and must survive the
			// orphan prune. `mnd` neither runs by default nor is enabled:
			// dead weight, pruned as before.
			writeConfig(testConfig, configContent)
			_, err := fixer.FixConfig(context.Background(), testConfig, types.LinterPriorityCritical, false)
			Expect(err).NotTo(HaveOccurred())

			parsed, err := configTypes.LoadConfig(testConfig)
			Expect(err).NotTo(HaveOccurred())
			Expect(parsed.Linters.Settings).To(HaveKey("unused"),
				"unused runs via the standard default set; its settings are live")
			Expect(parsed.Linters.Settings).NotTo(HaveKey("mnd"))
		})

		It("still prunes default-set linter settings under default: none", func() {
			configContent := `version: "2"
linters:
  default: none
  settings:
    unused:
      field-alignment: struct`
			// With nothing enabled implicitly, unused's settings are dead
			// weight: the prune must stay byte-identical for default: none.
			writeConfig(testConfig, configContent)
			_, err := fixer.FixConfig(context.Background(), testConfig, types.LinterPriorityCritical, false)
			Expect(err).NotTo(HaveOccurred())

			parsed, err := configTypes.LoadConfig(testConfig)
			Expect(err).NotTo(HaveOccurred())
			Expect(parsed.Linters.Settings).NotTo(HaveKey("unused"))
		})

		It("retracts project-specific linters whose tech dependency is gone", func() {
			configContent := `version: "2"
linters:
  enable:
    - arangolint
    - errcheck`
			// The temp project has no ArangoDB driver anywhere, so the
			// arangolint entry (written when the dependency existed) can
			// never fire: the next configure pass retracts it.
			writeConfig(testConfig, configContent)
			_, err := fixer.FixConfig(context.Background(), testConfig, types.LinterPriorityMedium, false)
			Expect(err).NotTo(HaveOccurred())

			parsed, err := configTypes.LoadConfig(testConfig)
			Expect(err).NotTo(HaveOccurred())
			Expect(parsed.Linters.Enable).NotTo(ContainElement(types.LinterName("arangolint")))
			Expect(parsed.Linters.Enable).To(ContainElement(types.LinterName("errcheck")))
		})

		It("records retracted-project-specific when a stale tech-gated entry is removed", func() {
			recorder := &captureRecorder{}
			fixer.SetLedger(recorder)

			configContent := `version: "2"
linters:
  enable:
    - arangolint`
			writeConfig(testConfig, configContent)
			_, err := fixer.FixConfig(context.Background(), testConfig, types.LinterPriorityMedium, false)
			Expect(err).NotTo(HaveOccurred())

			Expect(recorder.hasAction(audit.ActionRetractedProjectSpecific, "arangolint")).To(BeTrue())
		})

		It("should resolve a linter present in both enable and disable", func() {
			configContent := `version: "2"
linters:
  enable:
    - gosec
    - mnd
  disable:
    - mnd`
			writeConfig(testConfig, configContent)
			_, err := fixer.FixConfig(context.Background(), testConfig, types.LinterPriorityMedium, false)
			Expect(err).NotTo(HaveOccurred())

			parsed, err := configTypes.LoadConfig(testConfig)
			Expect(err).NotTo(HaveOccurred())
			Expect(parsed.Linters.Enable).To(ContainElement(types.LinterName("mnd")))
			Expect(parsed.Linters.Disable).NotTo(ContainElement(types.LinterName("mnd")))
		})
	})
})
