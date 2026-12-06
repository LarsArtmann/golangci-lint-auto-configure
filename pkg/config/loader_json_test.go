package config_test

import (
	"os"
	"path/filepath"

	"charm.land/log/v2"
	"github.com/larsartmann/golangci-lint-auto-configure/pkg/config"
	"github.com/larsartmann/golangci-lint-auto-configure/pkg/types"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("JSON-format config marshal (json/v2 omitzero)", func() {
	var loader *config.Loader

	BeforeEach(func() {
		loader = config.NewLoader(log.NewWithOptions(os.Stdout, log.Options{Level: log.ErrorLevel}))
	})

	saveAndRead := func(cfg *types.Config) string {
		path := filepath.Join(GinkgoT().TempDir(), ".golangci.json")
		Expect(loader.SaveConfig(cfg, path)).To(Succeed())

		data, readErr := os.ReadFile(path)
		Expect(readErr).NotTo(HaveOccurred())

		return string(data)
	}

	It("omits zero bools/ints from JSON output but keeps non-zero values", func() {
		zeroJSON := saveAndRead(&types.Config{
			Run: types.RunConfig{
				Tests:       false,
				Concurrency: 0,
			},
			Output: types.OutputConfig{ShowStats: false},
			Issues: types.IssuesConfig{MaxIssuesPerLinter: 0, MaxSameIssues: 0},
		})

		Expect(zeroJSON).NotTo(ContainSubstring(`"tests"`))
		Expect(zeroJSON).NotTo(ContainSubstring(`"concurrency"`))
		Expect(zeroJSON).NotTo(ContainSubstring(`"show-stats"`))
		Expect(zeroJSON).NotTo(ContainSubstring(`"max-issues-per-linter"`))
		Expect(zeroJSON).NotTo(ContainSubstring(`"max-same-issues"`))
		Expect(zeroJSON).NotTo(ContainSubstring(`"issues-exit-code"`))

		setJSON := saveAndRead(&types.Config{
			Run: types.RunConfig{
				Tests:       true,
				Concurrency: 4,
			},
			Output: types.OutputConfig{ShowStats: true},
			Issues: types.IssuesConfig{MaxIssuesPerLinter: 50, MaxSameIssues: 10},
		})

		Expect(setJSON).To(ContainSubstring(`"tests": true`))
		Expect(setJSON).To(ContainSubstring(`"concurrency": 4`))
		Expect(setJSON).To(ContainSubstring(`"show-stats": true`))
		Expect(setJSON).To(ContainSubstring(`"max-issues-per-linter": 50`))
		Expect(setJSON).To(ContainSubstring(`"max-same-issues": 10`))
	})
})
