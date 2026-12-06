package linter_test

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"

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

	Context("Audit Ledger Recording", func() {
		It("records added-to-enable entries when recommenders add linters", func() {
			recorder := &captureRecorder{}
			fixer.SetLedger(recorder)

			configContent := `version: "2"
linters:
  enable:
    - gosec
`
			writeConfig(testConfig, configContent)
			result, err := fixer.FixConfig(context.Background(), testConfig, types.LinterPriorityMedium, false)
			Expect(err).NotTo(HaveOccurred())
			Expect(result.IsSuccess()).To(BeTrue())

			Expect(recorder.countByAction(audit.ActionAddedToEnable)).To(BeNumerically(">", 0))
		})

		It("records moved-to-disable and removed-from-enable when a tool-disabled linter is enabled", func() {
			recorder := &captureRecorder{}
			fixer.SetLedger(recorder)

			configContent := `version: "2"
linters:
  enable:
    - gosec
    - noinlineerr
`
			writeConfig(testConfig, configContent)
			_, err := fixer.FixConfig(context.Background(), testConfig, types.LinterPriorityHigh, false)
			Expect(err).NotTo(HaveOccurred())

			Expect(recorder.hasAction(audit.ActionMovedToDisable, "noinlineerr")).To(BeTrue())
			Expect(recorder.hasAction(audit.ActionRemovedFromEnable, "noinlineerr")).To(BeTrue())
		})

		It("records pruned-settings when an orphaned settings block is removed", func() {
			recorder := &captureRecorder{}
			fixer.SetLedger(recorder)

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
`
			writeConfig(testConfig, configContent)
			_, err := fixer.FixConfig(context.Background(), testConfig, types.LinterPriorityMedium, false)
			Expect(err).NotTo(HaveOccurred())

			Expect(recorder.hasAction(audit.ActionPrunedSettings, "mnd")).To(BeTrue())
		})

		It("does not record anything in dry-run mode", func() {
			recorder := &captureRecorder{}
			fixer.SetLedger(recorder)

			configContent := `version: "2"
linters:
  enable:
    - gosec
    - noinlineerr
`
			writeConfig(testConfig, configContent)
			_, err := fixer.FixConfig(context.Background(), testConfig, types.LinterPriorityHigh, true)
			Expect(err).NotTo(HaveOccurred())

			Expect(recorder.actions).To(BeEmpty())
		})
	})

	Context("Cycle Suppression (regression loop detection)", func() {
		It("does not re-enable a linter the ledger shows was auto-enabled then removed", func() {
			var warnings bytes.Buffer

			warnLogger := log.NewWithOptions(&warnings, log.Options{Level: log.WarnLevel})
			cycleFixer := linter.NewFixer(warnLogger, analyzer, configTypes)
			recorder := &captureRecorder{previously: map[string]bool{"gosec": true}}
			cycleFixer.SetLedger(recorder)

			configContent := `version: "2"
linters:
  enable:
    - errcheck
`
			writeConfig(testConfig, configContent)
			_, err := cycleFixer.FixConfig(context.Background(), testConfig, types.LinterPriorityMedium, false)
			Expect(err).NotTo(HaveOccurred())

			parsed, err := configTypes.LoadConfig(testConfig)
			Expect(err).NotTo(HaveOccurred())
			Expect(parsed.Linters.Enable).NotTo(ContainElement(types.LinterName("gosec")))

			Expect(recorder.hasAction(audit.ActionSuppressedReEnable, "gosec")).To(BeTrue())
			Expect(warnings.String()).To(ContainSubstring("never-enable:"))
			Expect(warnings.String()).To(ContainSubstring("gosec:"))
			Expect(strings.Count(warnings.String(), "remove/re-add loop detected")).To(Equal(1))
		})

		It("keeps a manually re-enabled linter despite ledger history", func() {
			recorder := &captureRecorder{previously: map[string]bool{"gosec": true}}
			fixer.SetLedger(recorder)

			configContent := `version: "2"
linters:
  enable:
    - gosec
`
			writeConfig(testConfig, configContent)
			_, err := fixer.FixConfig(context.Background(), testConfig, types.LinterPriorityMedium, false)
			Expect(err).NotTo(HaveOccurred())

			parsed, err := configTypes.LoadConfig(testConfig)
			Expect(err).NotTo(HaveOccurred())
			Expect(parsed.Linters.Enable).To(ContainElement(types.LinterName("gosec")))
			Expect(recorder.hasAction(audit.ActionSuppressedReEnable, "gosec")).To(BeFalse())
		})

		It("stays silent without ledger history", func() {
			var warnings bytes.Buffer

			warnLogger := log.NewWithOptions(&warnings, log.Options{Level: log.WarnLevel})
			cycleFixer := linter.NewFixer(warnLogger, analyzer, configTypes)
			cycleFixer.SetLedger(&captureRecorder{})

			configContent := `version: "2"
linters:
  enable:
    - errcheck
`
			writeConfig(testConfig, configContent)
			_, err := cycleFixer.FixConfig(context.Background(), testConfig, types.LinterPriorityMedium, false)
			Expect(err).NotTo(HaveOccurred())

			parsed, err := configTypes.LoadConfig(testConfig)
			Expect(err).NotTo(HaveOccurred())
			// Without history the recommendable set is rendered as usual.
			Expect(parsed.Linters.Enable).To(ContainElement(types.LinterName("gosec")))
			Expect(warnings.String()).NotTo(ContainSubstring("remove/re-add loop detected"))
		})
	})
})
