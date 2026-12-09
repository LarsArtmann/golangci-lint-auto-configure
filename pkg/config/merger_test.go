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

var _ = Describe("Merger", func() {
	var (
		merger  *config.Merger
		loader  *config.Loader
		testDir string
	)

	BeforeEach(func() {
		logger := log.NewWithOptions(os.Stdout, log.Options{Level: log.ErrorLevel})
		merger = config.NewMerger(logger)
		loader = config.NewLoader(logger)
		testDir = GinkgoT().TempDir()
	})

	Context("SaveMergedConfig", func() {
		It("should save merged config to primary file", func() {
			ymlPath := filepath.Join(testDir, ".golangci.yml")
			yamlPath := filepath.Join(testDir, ".golangci.yaml")

			writeConfigContent(ymlPath, "version: \"2\"\nlinters:\n  enable:\n    - gosec\n")
			writeConfigContent(yamlPath, "version: \"2\"\nlinters:\n  enable:\n    - errcheck\n")

			cfg, result, err := merger.MergeConfigs([]string{ymlPath, yamlPath})
			Expect(err).NotTo(HaveOccurred())

			// Save without removing secondary
			err = merger.SaveMergedConfig(cfg, result, false)
			Expect(err).NotTo(HaveOccurred())

			// Verify primary has merged content
			loaded, err := loader.LoadConfig(ymlPath)
			Expect(err).NotTo(HaveOccurred())
			Expect(loaded.Linters.Enable).To(ContainElements(types.LinterName("gosec"), types.LinterName("errcheck")))

			// Verify secondary still exists
			_, err = os.Stat(yamlPath)
			Expect(err).NotTo(HaveOccurred())
		})

		It("should remove secondary configs when requested", func() {
			ymlPath := filepath.Join(testDir, ".golangci.yml")
			yamlPath := filepath.Join(testDir, ".golangci.yaml")

			writeConfigContent(ymlPath, "version: \"2\"\nlinters:\n  enable:\n    - gosec\n")
			writeConfigContent(yamlPath, "version: \"2\"\nlinters:\n  enable:\n    - errcheck\n")

			cfg, result, err := merger.MergeConfigs([]string{ymlPath, yamlPath})
			Expect(err).NotTo(HaveOccurred())

			// Save and remove secondary
			err = merger.SaveMergedConfig(cfg, result, true)
			Expect(err).NotTo(HaveOccurred())

			// Verify secondary was removed
			_, err = os.Stat(yamlPath)
			Expect(os.IsNotExist(err)).To(BeTrue())

			// Verify it was tracked in result
			Expect(result.RemovedConfigs).To(ContainElement(yamlPath))
		})
	})

	Context("mergeFormattersConfig", func() {
		It("should merge formatters from secondary config", func() {
			ymlPath := filepath.Join(testDir, ".golangci.yml")
			primaryContent := `
version: "2"
formatters:
  enable:
    - gofmt
`
			writeConfigContent(ymlPath, primaryContent)

			yamlPath := filepath.Join(testDir, ".golangci.yaml")
			secondaryContent := `
version: "2"
formatters:
  enable:
    - goimports
`
			writeConfigContent(yamlPath, secondaryContent)

			cfg, _, err := merger.MergeConfigs([]string{ymlPath, yamlPath})

			Expect(err).NotTo(HaveOccurred())
			Expect(
				cfg.Formatters.Enable,
			).To(ContainElements(types.FormatterName("gofmt"), types.FormatterName("goimports")))
		})
	})

	Context("deep merge of nested linter settings", func() {
		It("should recursively merge nested map settings", func() {
			ymlPath := filepath.Join(testDir, ".golangci.yml")
			primaryContent := `
version: "2"
linters:
  settings:
    funlen:
      lines: 80
      statements: 50
`
			writeConfigContent(ymlPath, primaryContent)

			yamlPath := filepath.Join(testDir, ".golangci.yaml")
			secondaryContent := `
version: "2"
linters:
  settings:
    funlen:
      statements: 40
    gocyclo:
      min-complexity: 15
`
			writeConfigContent(yamlPath, secondaryContent)

			cfg, _, err := merger.MergeConfigs([]string{ymlPath, yamlPath})

			Expect(err).NotTo(HaveOccurred())

			settings, ok := cfg.Linters.Settings["funlen"].(map[string]any)
			Expect(ok).To(BeTrue())
			Expect(settings["lines"]).To(Equal(80))
			Expect(settings["statements"]).To(Equal(50))

			gocycloSettings, ok := cfg.Linters.Settings["gocyclo"].(map[string]any)
			Expect(ok).To(BeTrue())
			Expect(gocycloSettings["min-complexity"]).To(Equal(15))
		})
	})
})

var _ = Describe("ToSortedSlice", func() {
	It("should return unique sorted strings", func() {
		input := []string{"b", "a", "b", "c", "a"}
		result := types.ToSortedSlice(types.NewSet(input...))
		Expect(result).To(Equal([]string{"a", "b", "c"}))
	})

	It("should return nil for empty input", func() {
		result := types.ToSortedSlice(types.NewSet[string]())
		Expect(result).To(BeNil())
	})

	It("should handle single element", func() {
		result := types.ToSortedSlice(types.NewSet("a"))
		Expect(result).To(Equal([]string{"a"}))
	})
})
