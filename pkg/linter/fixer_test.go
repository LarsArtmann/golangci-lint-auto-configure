package linter_test

import (
	"context"
	"fmt"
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

// writeConfig writes the given content to the test config file.
func writeConfig(path, content string) {
	Expect(os.WriteFile(path, []byte(content), 0o644)).To(Succeed())
}

// fixAndRead writes config, runs fix, and returns the resulting file content.
func fixAndRead(
	fixer *linter.Fixer,
	configPath, content string,
	priority types.LinterPriority,
	dryRun bool,
) (string, error) {
	writeConfig(configPath, content)

	_, err := fixer.FixConfig(context.Background(), configPath, priority, dryRun)
	if err != nil {
		return "", err
	}

	result, err := os.ReadFile(configPath)
	if err != nil {
		return "", err
	}

	return string(result), nil
}

// testDeprecatedLinterDryRun tests a deprecated linter scenario in dry-run mode.
func testDeprecatedLinterDryRun(fixer *linter.Fixer, configPath, content string) {
	writeConfig(configPath, content)
	result, err := fixer.FixConfig(context.Background(), configPath, types.LinterPriorityHigh, true)
	Expect(err).NotTo(HaveOccurred())
	Expect(result.IsSuccess()).To(BeTrue())
	Expect(result.FixesApplied).To(BeNumerically(">", 0))
}

// testFixResult writes config, runs fix, and verifies the result contains expected substring.
func testFixResult(
	fixer *linter.Fixer,
	configPath, content string,
	priority types.LinterPriority,
	dryRun bool,
	expected string,
) {
	contentResult, err := fixAndRead(fixer, configPath, content, priority, dryRun)
	Expect(err).NotTo(HaveOccurred())
	Expect(contentResult).To(ContainSubstring(expected))
}

// testFixSuccess writes config and runs fix, verifying success without checking content.
func testFixSuccess(fixer *linter.Fixer, configPath, content string, priority types.LinterPriority, dryRun bool) {
	writeConfig(configPath, content)
	result, err := fixer.FixConfig(context.Background(), configPath, priority, dryRun)
	Expect(err).NotTo(HaveOccurred())
	Expect(result.IsSuccess()).To(BeTrue())
}

// testLinterModification tests modification of a specific linter in the config.
func testLinterModification(
	fixer *linter.Fixer,
	configPath string,
	initialLinter string,
	priority types.LinterPriority,
	dryRun bool,
	assertFunc func(string),
) {
	configContent := fmt.Sprintf(`version: "2"
run:
  timeout: 5m
linters:
  enable:
    - gosec
    - %s
`, initialLinter)
	writeConfig(configPath, configContent)
	contentResult, err := fixAndRead(fixer, configPath, configContent, priority, dryRun)
	Expect(err).NotTo(HaveOccurred())
	assertFunc(contentResult)
}

// minimalTestConfig returns a minimal test config with optional linters.
func minimalTestConfig(linters ...string) string {
	if len(linters) == 0 {
		return `version: "2"
linters:
  enable:
    - gosec
`
	}

	return fmt.Sprintf(`version: "2"
linters:
  enable:
    - gosec
    - %s
`, strings.Join(linters, "\n    - "))
}

// fixHighPriorityAndContain writes config, runs fix at high priority (non-dry-run),
// asserts no error, and verifies the result contains all expected substrings.
func fixHighPriorityAndContain(
	fixer *linter.Fixer,
	configPath, content string,
	expected ...string,
) {
	fixHighPriority(fixer, configPath, content, func(result string) {
		for _, e := range expected {
			Expect(result).To(ContainSubstring(e))
		}
	})
}

// fixHighPriorityContainAndNotContain is like fixHighPriorityAndContain but also
// verifies the result does NOT contain the specified substrings.
func fixHighPriorityContainAndNotContain(
	fixer *linter.Fixer,
	configPath, content string,
	contain []string,
	notContain []string,
) {
	fixHighPriority(fixer, configPath, content, func(result string) {
		for _, e := range contain {
			Expect(result).To(ContainSubstring(e))
		}

		for _, e := range notContain {
			Expect(result).NotTo(ContainSubstring(e))
		}
	})
}

// fixHighPriority writes config, runs fix at high priority (non-dry-run), asserts no error,
// then calls assertFunc with the result.
func fixHighPriority(
	fixer *linter.Fixer,
	configPath, content string,
	assertFunc func(string),
) {
	fixAndAssert(fixer, configPath, content, types.LinterPriorityHigh, false, assertFunc)
}

// fixAndAssert writes config, runs fix, asserts no error, then calls assertFunc with the result.
func fixAndAssert(
	fixer *linter.Fixer,
	configPath, content string,
	priority types.LinterPriority,
	dryRun bool,
	assertFunc func(string),
) {
	contentResult, err := fixAndRead(fixer, configPath, content, priority, dryRun)
	Expect(err).NotTo(HaveOccurred())
	assertFunc(contentResult)
}

func countSubstring(s, substr string) int {
	return strings.Count(s, substr)
}

// recordedAction captures one ledger Record call for test assertions.
type recordedAction struct {
	action audit.Action
	linter string
	reason string
}

// captureRecorder is a test fake for audit.Recorder that collects all Record calls.
type captureRecorder struct {
	actions []recordedAction
	// previously seeds ledger history for cycle-suppression specs: linters
	// the (fake) ledger saw auto-enabled before. Nil keeps cycle detection off.
	previously map[string]bool
}

func (c *captureRecorder) Record(action audit.Action, linter, reason string) {
	c.actions = append(c.actions, recordedAction{action: action, linter: linter, reason: reason})
}

// PreviouslyAutoEnabled satisfies the ledgerReader surface so SetLedger picks
// the fake's history up exactly like a real *audit.Ledger.
func (c *captureRecorder) PreviouslyAutoEnabled() map[string]bool { return c.previously }

func (c *captureRecorder) hasAction(action audit.Action, linter string) bool {
	for _, a := range c.actions {
		if a.action == action && a.linter == linter {
			return true
		}
	}

	return false
}

func (c *captureRecorder) countByAction(action audit.Action) int {
	count := 0

	for _, a := range c.actions {
		if a.action == action {
			count++
		}
	}

	return count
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

	Context("Version Field", func() {
		It("should fix empty version field", func() {
			configContent := `version: ""
run:
  timeout: 10m
linters:
  enable:
    - gosec
`
			testFixResult(fixer, testConfig, configContent, types.LinterPriorityCritical, false, `version: "2"`)
		})

		It("should keep existing version 2", func() {
			testFixSuccess(fixer, testConfig, minimalTestConfig(), types.LinterPriorityCritical, true)
		})
	})

	Context("Configuration Modification", func() {
		It("should run in dry-run mode without modifying file", func() {
			testFixSuccess(fixer, testConfig, minimalTestConfig("errcheck"), types.LinterPriorityCritical, true)
		})

		It("should handle missing config file gracefully", func() {
			_, err := fixer.FixConfig(
				context.Background(),
				"/non/existent/config.yml",
				types.LinterPriorityCritical,
				true,
			)

			Expect(err).To(HaveOccurred())
		})

		It("should handle invalid YAML", func() {
			configContent := `linters:
  enable: [unclosed bracket`
			Expect(os.WriteFile(testConfig, []byte(configContent), 0o644)).To(Succeed())

			_, err := fixer.FixConfig(context.Background(), testConfig, types.LinterPriorityCritical, true)

			Expect(err).To(HaveOccurred())
		})
	})
})
