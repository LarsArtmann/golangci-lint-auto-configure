package linter_test

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"charm.land/log/v2"
	"github.com/larsartmann/golangci-lint-auto-configure/pkg/config"
	"github.com/larsartmann/golangci-lint-auto-configure/pkg/linter"
	"github.com/larsartmann/golangci-lint-auto-configure/pkg/types"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// fullyPreparedConfig builds a "fully prepared" golangci-lint config with all
// default exclusion paths, rules, runner settings, and build tags pre-populated.
// It is the shared scaffolding for tests that verify what happens when only one
// specific piece of the config (e.g. issues limits, default linter settings)
// is the focus of the test.
//
// extraLinters is appended to the always-present `gosec` enable entry.
// issuesBlock is the full literal YAML for the `issues:` block (key + value),
// for example `issues: {}` or
// `issues:\n  max-issues-per-linter: 0\n  max-same-issues: 0`.
// Use `emptyIssuesBlock` for an empty object and `defaultIssuesBlock` for the
// fixer-injected defaults.
func fullyPreparedConfig(issuesBlock string, extraLinters ...string) string {
	linterList := strings.Join(append([]string{"gosec"}, extraLinters...), "\n    - ")

	return fmt.Sprintf(`version: "2"
run:
  timeout: 5m
  go: "1.26.0"
  build-tags:
    - goexperiment.arenas
    - goexperiment.goroutineleakprofile
    - goexperiment.jsonv2
    - goexperiment.runtimesecret
    - goexperiment.simd
  allow-parallel-runners: true
  allow-serial-runners: true
linters:
  enable:
    - %s
  exclusions:
    generated: lax
    rules:
      - path: _test\.go
        linters:
          - exhaustruct_v5
          - testpackage
          - gochecknoglobals
          - funlen
          - cyclop
          - goconst
          - forcetypeassert
          - gosec
          - errcheck
          - wrapcheck
          - ireturn
          - recvcheck
          - contextcheck
          - exhaustive
      - path: _test\.go
        text: unused
        linters:
          - unused
    paths:
      - _templ\.go$
      - \.gen\.go$
      - vendor/
%s
`, linterList, issuesBlock)
}

// emptyIssuesBlock is an empty `issues:` object — used to test the fixer
// injects default issue limits when none are present.
const emptyIssuesBlock = `issues: {}`

// defaultIssuesBlock is the issues block produced by the fixer when
// `issues: {}` or no issues block is present: unlimited caps, written
// explicitly so golangci-lint never falls back to its truncating defaults.
const defaultIssuesBlock = `issues:
  max-issues-per-linter: 0
  max-same-issues: 0`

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

	Context("Issues Block Normalization", func() {
		It("should add explicit zero max-issues-per-linter and max-same-issues when issues block is empty", func() {
			content, err := fixAndRead(
				fixer, testConfig,
				fullyPreparedConfig(emptyIssuesBlock),
				types.LinterPriorityHigh, false,
			)
			Expect(err).NotTo(HaveOccurred())
			Expect(content).To(ContainSubstring("max-issues-per-linter: 0"))
			Expect(content).To(ContainSubstring("max-same-issues: 0"))
		})

		It("should converge existing issue limits to unlimited (0)", func() {
			content, err := fixAndRead(
				fixer, testConfig,
				fullyPreparedConfig(`issues:
  max-issues-per-linter: 200
  max-same-issues: 50`),
				types.LinterPriorityHigh, false,
			)
			Expect(err).NotTo(HaveOccurred())
			Expect(content).To(ContainSubstring("max-issues-per-linter: 0"))
			Expect(content).To(ContainSubstring("max-same-issues: 0"))
			Expect(content).NotTo(ContainSubstring("max-issues-per-linter: 200"))
		})

		It("should stay converged when the caps are already explicit zeros", func() {
			writeConfig(testConfig, fullyPreparedConfig(defaultIssuesBlock))
			_, err := fixer.FixConfig(
				context.Background(), testConfig, types.LinterPriorityHigh, false,
			)
			Expect(err).NotTo(HaveOccurred())

			afterFirst, readErr := os.ReadFile(testConfig)
			Expect(readErr).NotTo(HaveOccurred())

			_, err = fixer.FixConfig(
				context.Background(), testConfig, types.LinterPriorityHigh, false,
			)
			Expect(err).NotTo(HaveOccurred())

			afterSecond, readErr := os.ReadFile(testConfig)
			Expect(readErr).NotTo(HaveOccurred())
			Expect(string(afterSecond)).To(Equal(string(afterFirst)), "explicit zeros must be byte-stable across runs")
			Expect(string(afterSecond)).To(ContainSubstring("max-issues-per-linter: 0"))
			Expect(string(afterSecond)).To(ContainSubstring("max-same-issues: 0"))
		})
	})

	Context("Settings Injection Without Other Fixes", func() {
		// These tests verify the P0 silent-drop fix: when a config already has
		// all exclusion paths, rules, runner settings, and build tags, but is
		// missing default settings for an enabled linter, the fixer must still
		// inject and save those settings.
		DescribeTable(
			"should inject <linter> default settings even when no other fixes are needed",
			func(linter, expectedKey, expectedSetting string) {
				content, err := fixAndRead(
					fixer, testConfig,
					fullyPreparedConfig(defaultIssuesBlock, linter),
					types.LinterPriorityHigh, false,
				)
				Expect(err).NotTo(HaveOccurred())
				Expect(content).To(ContainSubstring(expectedKey))
				Expect(content).To(ContainSubstring(expectedSetting))
			},
			Entry("ginkgolinter", "ginkgolinter", "ginkgolinter:", "forbid-focus-container"),
			Entry("testifylint", "testifylint", "testifylint:", "enable-all"),
		)
	})
})
