package migration_test

import (
	"github.com/larsartmann/golangci-lint-auto-configure/pkg/migration"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("MigrationFunctions", func() {
	Describe("migrateLintersSettings", func() {
		It("should handle config with no linters settings", func() {
			testDir := GinkgoT().TempDir()
			configContent := `version: "2"
linters:
  enable:
    - errcheck
`
			configPath := writeYMLConfig(testDir, configContent)

			cfg, err := migration.LoadConfig(configPath)
			Expect(err).NotTo(HaveOccurred())
			Expect(cfg.LintersSettingsV1).To(BeNil())
		})
	})

	Describe("migrateFormatters", func() {
		It("should migrate formatters from linters.enable to formatters.enable", func() {
			testDir := GinkgoT().TempDir()
			configContent := `version: "1"
linters:
  enable:
    - gofmt
    - goimports
    - errcheck
`
			configPath := writeYMLConfig(testDir, configContent)

			m, err := migration.NewMigrator(configPath, false)
			Expect(err).NotTo(HaveOccurred())
			m.SetValidator(migration.MockValidator{})

			success, fixes, err := m.MigrateToV2()
			Expect(err).NotTo(HaveOccurred())
			Expect(success).To(BeTrue())
			Expect(fixes).To(BeNumerically(">", 0))

			// Verify formatters were moved - reload config and check
			cfg, err := migration.LoadConfig(configPath)
			Expect(err).NotTo(HaveOccurred())
			Expect(cfg.Formatters.Enable).To(ContainElement("gofmt"))
			Expect(cfg.Formatters.Enable).To(ContainElement("goimports"))
			Expect(cfg.Linters.Enable).NotTo(ContainElement("gofmt"))
			Expect(cfg.Linters.Enable).NotTo(ContainElement("goimports"))
		})
	})

	Describe("migrateOutputProperties", func() {
		It("should remove deprecated output properties", func() {
			testMigrationWithSimpleConfig(`version: "2"
run:
  timeout: 5m
output:
  format: json
  print-issued-lines: true
  print-linter-name: true
  sort-results: true
linters:
  enable:
    - errcheck
`)
		})
	})

	Describe("migrateVersion", func() {
		It("should handle empty version string", func() {
			testDir := GinkgoT().TempDir()
			configContent := `version: ""
linters:
  enable:
    - errcheck
`
			configPath := testMigrationWithConfig(testDir, configContent)

			// Verify version was set to "2"
			cfg, err := migration.LoadConfig(configPath)
			Expect(err).NotTo(HaveOccurred())
			Expect(cfg.Version).To(Equal("2"))
		})

		It("should handle version with v prefix", func() {
			testMigrationWithSimpleConfig(`version: "v1"
linters:
  enable:
    - errcheck
`)
		})
	})

	Describe("migrateRunSettings", func() {
		It("should set default timeout when missing", func() {
			testDir := GinkgoT().TempDir()
			configContent := `version: "2"
run: {}
linters:
  enable:
    - errcheck
`
			configPath := testMigrationWithConfig(testDir, configContent)

			// Verify timeout was set
			cfg, err := migration.LoadConfig(configPath)
			Expect(err).NotTo(HaveOccurred())
			Expect(cfg.Run.Timeout).To(Equal("5m"))
		})
	})

	Describe("migrateIssuesExcludeDirs", func() {
		It("should migrate exclude-dirs to exclusions.paths", func() {
			testMigrationWithSimpleConfig(v2ConfigWithExcludeDirs("vendor", "generated"))
		})
	})

	Describe("migrateIssuesExcludeFiles", func() {
		It("should migrate exclude-files to exclusions.paths", func() {
			testMigrationWithSimpleConfig(v2ConfigWithExcludeFiles("*.gen.go", "**/*_test.go"))
		})
	})

	Describe("migrateLinterSettings", func() {
		It("should remove deprecated cyclop skip-tests property", func() {
			testMigrationWithSimpleConfig(`version: "2"
run:
  timeout: 5m
linters:
  settings:
    cyclop:
      skip-tests: true
      max-complexity: 15
  enable:
    - errcheck
`)
		})

		It("should remove gosec null excludes", func() {
			testMigrationWithSimpleConfig(`version: "2"
run:
  timeout: 5m
linters:
  settings:
    gosec:
      excludes: null
  enable:
    - errcheck
`)
		})

		It("should remove settings for linters without settings", func() {
			testMigrationWithSimpleConfig(`version: "2"
run:
  timeout: 5m
linters:
  settings:
    containedctx:
      some-setting: true
  enable:
    - errcheck
`)
		})

		It("should migrate forbidigo p to pattern rename", func() {
			testMigrationWithSimpleConfig(`version: "2"
run:
  timeout: 5m
linters:
  settings:
    forbidigo:
      forbid:
        - p: fmt.Print.*
  enable:
    - errcheck
`)
		})

		It("should normalize goimports local-prefixes from string to array", func() {
			testMigrationWithSimpleConfig(`version: "2"
run:
  timeout: 5m
linters:
  settings:
    goimports:
      local-prefixes: github.com/myorg
  enable:
    - errcheck
`)
		})
	})

	Describe("migrateFormattersSettings", func() {
		It("should remove gci skip-generated property", func() {
			testMigrationWithSimpleConfig(`version: "2"
run:
  timeout: 5m
formatters:
  settings:
    gci:
      skip-generated: true
      sections:
        - Standard
linters:
  enable:
    - errcheck
`)
		})
	})
})
