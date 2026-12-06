package migration_test

import (
	"os"
	"path/filepath"

	"github.com/larsartmann/golangci-lint-auto-configure/pkg/migration"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("YAMLLoader", func() {
	Describe("LoadConfig", func() {
		It("should load valid YAML config", func() {
			testDir := GinkgoT().TempDir()
			configContent := `version: "2"
run:
  timeout: 5m
linters:
  enable:
    - errcheck
`
			configPath := writeYMLConfig(testDir, configContent)

			cfg, err := migration.LoadConfig(configPath)
			Expect(err).NotTo(HaveOccurred())
			Expect(cfg).NotTo(BeNil())
			Expect(cfg.Version).To(Equal("2"))
			Expect(cfg.Run.Timeout).To(Equal("5m"))
		})

		It("should return error for non-existent file", func() {
			_, err := migration.LoadConfig("/non/existent/path.yml")
			Expect(err).To(HaveOccurred())
			Expect(err.Error()).To(ContainSubstring("failed to read config file"))
		})

		It("should return error for invalid YAML", func() {
			testDir := GinkgoT().TempDir()
			configPath := writeYMLConfig(testDir, "invalid: yaml: content:")

			_, err := migration.LoadConfig(configPath)
			Expect(err).To(HaveOccurred())
		})
	})

	Describe("SaveConfig", func() {
		It("should save config to file", func() {
			testDir := GinkgoT().TempDir()
			configPath := filepath.Join(testDir, ".golangci.yml")
			cfg := &migration.Config{
				Version: "2",
				Run: migration.Run{
					Timeout: "5m",
				},
				Linters: migration.Linters{
					Enable: []string{"errcheck"},
				},
			}

			err := migration.SaveConfig(cfg, configPath)
			Expect(err).NotTo(HaveOccurred())

			// Verify the file was written
			content, err := os.ReadFile(configPath)
			Expect(err).NotTo(HaveOccurred())
			Expect(string(content)).To(ContainSubstring("version: \"2\""))
		})

		It("should return error for invalid path", func() {
			cfg := &migration.Config{
				Version: "2",
			}

			err := migration.SaveConfig(cfg, "/invalid/path/.golangci.yml")
			Expect(err).To(HaveOccurred())
		})
	})
})

var _ = Describe("ConfigTypes", func() {
	Describe("UnmarshalYAML", func() {
		It("should handle v1 issues structure", func() {
			testDir := GinkgoT().TempDir()
			configContent := `version: "2"
run:
  timeout: 5m
issues:
  exclude-rules:
    - linters:
        - errcheck
      text: "error checked"
linters:
  enable:
    - errcheck
`
			configPath := writeYMLConfig(testDir, configContent)

			cfg, err := migration.LoadConfig(configPath)
			Expect(err).NotTo(HaveOccurred())
			Expect(cfg).NotTo(BeNil())
		})

		It("should handle nested issues structure from v1", func() {
			testDir := GinkgoT().TempDir()
			configContent := `version: "1"
run:
  issues:
    exclude-use-default: true
    exclude-rules:
      - linters:
          - errcheck
        text: "error checked"
linters:
  enable:
    - errcheck
`
			configPath := writeYMLConfig(testDir, configContent)

			cfg, err := migration.LoadConfig(configPath)
			Expect(err).NotTo(HaveOccurred())
			Expect(cfg).NotTo(BeNil())
		})
	})
})
