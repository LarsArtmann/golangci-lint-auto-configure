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

var _ = Describe("Loader", func() {
	var (
		loader     *config.Loader
		testDir    string
		testConfig string
	)

	BeforeEach(func() {
		logger := log.NewWithOptions(os.Stdout, log.Options{Level: log.ErrorLevel})
		loader = config.NewLoader(logger)
		testDir = GinkgoT().TempDir()
		testConfig = filepath.Join(testDir, ".golangci.yml")
	})

	Context("SaveConfig", func() {
		It("should save config to file", func() {
			cfg := &types.Config{
				Version: "1",
				Linters: types.LintersConfig{
					Enable: []types.LinterName{"gosec", "errcheck"},
				},
			}

			err := loader.SaveConfig(cfg, testConfig)

			Expect(err).NotTo(HaveOccurred())

			content, err := os.ReadFile(testConfig)
			Expect(err).NotTo(HaveOccurred())
			Expect(string(content)).To(ContainSubstring("gosec"))
			Expect(string(content)).To(ContainSubstring("errcheck"))
		})

		It("should preserve complex config structure", func() {
			cfg := &types.Config{
				Version: "1",
				Run: types.RunConfig{
					Timeout: "5m",
					Go:      "1.21",
				},
				Linters: types.LintersConfig{
					Enable:  []types.LinterName{"gosec", "errcheck"},
					Disable: []types.LinterName{"unused"},
				},
			}

			err := loader.SaveConfig(cfg, testConfig)
			Expect(err).NotTo(HaveOccurred())

			loaded, err := loader.LoadConfig(testConfig)
			Expect(err).NotTo(HaveOccurred())
			Expect(loaded.Run.Timeout).To(Equal("5m"))
			Expect(loaded.Linters.Enable).To(HaveLen(2))
			Expect(loaded.Linters.Disable).To(HaveLen(1))
		})

		It("should preserve 2-space indentation from existing file", func() {
			original := "version: \"2\"\nlinters:\n  enable:\n    - gosec\n  disable:\n    - unused\n"
			Expect(os.WriteFile(testConfig, []byte(original), 0o644)).To(Succeed())

			cfg := &types.Config{
				Version: "2",
				Linters: types.LintersConfig{
					Enable:  []types.LinterName{"gosec", "errcheck"},
					Disable: []types.LinterName{"unused"},
				},
			}
			err := loader.SaveConfig(cfg, testConfig)
			Expect(err).NotTo(HaveOccurred())

			content, err := os.ReadFile(testConfig)
			Expect(err).NotTo(HaveOccurred())
			Expect(string(content)).To(ContainSubstring("\n  enable:\n"))
		})

		It("should preserve 4-space indentation from existing file", func() {
			original := "version: \"2\"\nlinters:\n    enable:\n        - gosec\n    disable:\n        - unused\n"
			Expect(os.WriteFile(testConfig, []byte(original), 0o644)).To(Succeed())

			cfg := &types.Config{
				Version: "2",
				Linters: types.LintersConfig{
					Enable:  []types.LinterName{"gosec", "errcheck"},
					Disable: []types.LinterName{"unused"},
				},
			}
			err := loader.SaveConfig(cfg, testConfig)
			Expect(err).NotTo(HaveOccurred())

			content, err := os.ReadFile(testConfig)
			Expect(err).NotTo(HaveOccurred())
			Expect(string(content)).To(ContainSubstring("\n    enable:\n"))
		})

		It("should default to 2-space indent for new file", func() {
			cfg := &types.Config{
				Version: "2",
				Linters: types.LintersConfig{
					Enable: []types.LinterName{"gosec"},
				},
			}
			err := loader.SaveConfig(cfg, testConfig)
			Expect(err).NotTo(HaveOccurred())

			content, err := os.ReadFile(testConfig)
			Expect(err).NotTo(HaveOccurred())
			Expect(string(content)).To(ContainSubstring("\n  enable:\n"))
			Expect(string(content)).NotTo(ContainSubstring("\n    enable:\n"))
		})
	})

	Context("ConfigFormatSupport", func() {
		It("should load and save TOML config files", func() {
			tomlConfig := filepath.Join(testDir, ".golangci.toml")
			configContent := `
version = "2"
[linters]
enable = ["gosec", "errcheck"]
[run]
timeout = "5m"
`
			Expect(os.WriteFile(tomlConfig, []byte(configContent), 0o644)).To(Succeed())

			cfg, err := loader.LoadConfig(tomlConfig)

			Expect(err).NotTo(HaveOccurred())
			Expect(cfg.Version).To(Equal(types.ConfigVersionV2))
			Expect(cfg.Linters.Enable).To(ContainElements(types.LinterName("gosec"), types.LinterName("errcheck")))
			Expect(cfg.Run.Timeout).To(Equal("5m"))
		})

		It("should load and save JSON config files", func() {
			jsonConfig := filepath.Join(testDir, ".golangci.json")
			configContent := `{
  "version": "2",
  "linters": {
    "enable": ["gosec", "errcheck"]
  },
  "run": {
    "timeout": "5m"
  }
}`
			Expect(os.WriteFile(jsonConfig, []byte(configContent), 0o644)).To(Succeed())

			cfg, err := loader.LoadConfig(jsonConfig)

			Expect(err).NotTo(HaveOccurred())
			Expect(cfg.Version).To(Equal(types.ConfigVersionV2))
			Expect(cfg.Linters.Enable).To(ContainElements(types.LinterName("gosec"), types.LinterName("errcheck")))
		})

		It("should save config in TOML format", func() {
			tomlConfig := filepath.Join(testDir, ".golangci.toml")
			cfg := &types.Config{
				Version: "2",
				Linters: types.LintersConfig{
					Enable: []types.LinterName{"gosec"},
				},
			}

			err := loader.SaveConfig(cfg, tomlConfig)
			Expect(err).NotTo(HaveOccurred())

			content, err := os.ReadFile(tomlConfig)
			Expect(err).NotTo(HaveOccurred())
			Expect(string(content)).To(ContainSubstring("version"))
			Expect(string(content)).To(ContainSubstring("gosec"))
		})
	})
})
