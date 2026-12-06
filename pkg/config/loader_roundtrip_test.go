package config_test

import (
	"os"
	"path/filepath"

	"charm.land/log/v2"
	"github.com/larsartmann/golangci-lint-auto-configure/pkg/config"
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

	Context("RoundtripFidelity", func() {
		It("should preserve top-level linters-settings (v1) via auto-migration", func() {
			configContent := `version: "1"
linters:
  enable:
    - gosec
    - depguard
linters-settings:
  depguard:
    rules:
      main:
        allow:
          - $gostd
          - github.com/myproject
`
			writeConfigContent(testConfig, configContent)

			cfg, err := loader.LoadConfig(testConfig)
			Expect(err).NotTo(HaveOccurred())

			Expect(cfg.LintersSettingsV1).To(BeNil(), "v1 linters-settings should be migrated, not kept")
			Expect(cfg.Linters.Settings).To(HaveKey("depguard"))

			depguardCfg, ok := cfg.Linters.Settings["depguard"].(map[string]any)
			Expect(ok).To(BeTrue())
			Expect(depguardCfg).To(HaveKey("rules"))

			err = loader.SaveConfig(cfg, testConfig)
			Expect(err).NotTo(HaveOccurred())

			reloaded, err := loader.LoadConfig(testConfig)
			Expect(err).NotTo(HaveOccurred())
			Expect(reloaded.Linters.Settings).To(HaveKey("depguard"))
		})

		It("should preserve nested linters.settings (v2) through load-save-load", func() {
			configContent := `version: "2"
linters:
  enable:
    - gosec
    - depguard
  settings:
    depguard:
      rules:
        main:
          allow:
            - $gostd
            - github.com/myproject
`
			writeConfigContent(testConfig, configContent)

			cfg, err := loader.LoadConfig(testConfig)
			Expect(err).NotTo(HaveOccurred())

			Expect(cfg.Linters.Settings).To(HaveKey("depguard"))

			err = loader.SaveConfig(cfg, testConfig)
			Expect(err).NotTo(HaveOccurred())

			reloaded, err := loader.LoadConfig(testConfig)
			Expect(err).NotTo(HaveOccurred())
			Expect(reloaded.Linters.Settings).To(HaveKey("depguard"))

			depguardCfg, ok := reloaded.Linters.Settings["depguard"].(map[string]any)
			Expect(ok).To(BeTrue())
			Expect(depguardCfg).To(HaveKey("rules"))
		})

		It("should not add linters-settings when config has none", func() {
			configContent := `version: "2"
linters:
  enable:
    - gosec
    - errcheck
`
			writeConfigContent(testConfig, configContent)

			cfg, err := loader.LoadConfig(testConfig)
			Expect(err).NotTo(HaveOccurred())

			err = loader.SaveConfig(cfg, testConfig)
			Expect(err).NotTo(HaveOccurred())

			content, err := os.ReadFile(testConfig)
			Expect(err).NotTo(HaveOccurred())
			Expect(string(content)).NotTo(ContainSubstring("linters-settings"))
		})

		Context("issues cap presence and explicit zeros", func() {
			It("records which issues keys the YAML file carried", func() {
				writeConfigContent(testConfig, `version: "2"
issues:
  max-same-issues: 0
`)

				cfg, err := loader.LoadConfig(testConfig)
				Expect(err).NotTo(HaveOccurred())

				present, known := cfg.Issues.CarriesIssuesKey("max-same-issues")
				Expect(known).To(BeTrue())
				Expect(present).To(BeTrue())

				present, known = cfg.Issues.CarriesIssuesKey("max-issues-per-linter")
				Expect(known).To(BeTrue())
				Expect(present).To(BeFalse())
			})

			It("treats an absent issues section as known-absent keys", func() {
				writeConfigContent(testConfig, `version: "2"
linters:
  enable:
    - gosec
`)

				cfg, err := loader.LoadConfig(testConfig)
				Expect(err).NotTo(HaveOccurred())

				for _, key := range []string{"max-issues-per-linter", "max-same-issues"} {
					present, known := cfg.Issues.CarriesIssuesKey(key)
					Expect(known).To(BeTrue())
					Expect(present).To(BeFalse())
				}
			})

			It("writes zero caps explicitly so they survive a round-trip", func() {
				writeConfigContent(testConfig, `version: "2"
`)

				cfg, err := loader.LoadConfig(testConfig)
				Expect(err).NotTo(HaveOccurred())

				Expect(loader.SaveConfig(cfg, testConfig)).To(Succeed())

				content, readErr := os.ReadFile(testConfig)
				Expect(readErr).NotTo(HaveOccurred())
				Expect(string(content)).To(ContainSubstring("max-issues-per-linter: 0"))
				Expect(string(content)).To(ContainSubstring("max-same-issues: 0"))
			})
		})

		It("should preserve full realistic config with multiple linter settings", func() {
			configContent := `version: "2"
run:
  timeout: 5m
  go: "1.26"
linters:
  enable:
    - gosec
    - errcheck
    - depguard
    - gomodguard
  settings:
    depguard:
      rules:
        main:
          allow:
            - $gostd
            - github.com/myproject
    gomodguard:
      blocked:
        - modules:
            - github.com/pkg/errors:
                recommendations:
                  - fmt
                  - errors
issues:
  max-issues-per-linter: 50
  max-same-issues: 10
output:
  formats:
    text:
      path: stdout
      colors: true
`
			writeConfigContent(testConfig, configContent)

			cfg, err := loader.LoadConfig(testConfig)
			Expect(err).NotTo(HaveOccurred())

			Expect(cfg.Linters.Settings).To(HaveKey("depguard"))
			Expect(cfg.Linters.Settings).To(HaveKey("gomodguard"))
			Expect(cfg.Run.Timeout).To(Equal("5m"))
			Expect(cfg.Output.Formats).To(HaveKey("text"))

			err = loader.SaveConfig(cfg, testConfig)
			Expect(err).NotTo(HaveOccurred())

			reloaded, err := loader.LoadConfig(testConfig)
			Expect(err).NotTo(HaveOccurred())

			Expect(reloaded.Linters.Settings).To(HaveKey("depguard"))
			Expect(reloaded.Linters.Settings).To(HaveKey("gomodguard"))
			Expect(reloaded.Run.Timeout).To(Equal("5m"))
		})
	})
})
