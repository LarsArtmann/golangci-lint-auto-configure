// Copyright (c) 2026 golangci-lint-auto-configure
// SPDX-License-Identifier: Apache-2.0

package migration_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/larsartmann/golangci-lint-auto-configure/pkg/migration"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestMigration(t *testing.T) {
	RegisterFailHandler(Fail) //art-dupl:accept Ginkgo per-package bootstrap
	RunSpecs(t, "Migration Suite")
}

// testMigrationWithExpectedContent tests a migration and verifies expected content in the result.
// writeYMLConfig writes configContent to a .golangci.yml in testDir and returns the path.
func writeYMLConfig(testDir, configContent string) string {
	configPath := filepath.Join(testDir, ".golangci.yml")
	Expect(os.WriteFile(configPath, []byte(configContent), 0o644)).To(Succeed())

	return configPath
}

func testMigrationWithExpectedContent(testDir, configContent, expectedContent string) {
	configPath := writeYMLConfig(testDir, configContent)

	m, err := migration.NewMigrator(configPath, false)
	Expect(err).NotTo(HaveOccurred())
	m.SetValidator(migration.MockValidator{})

	success, fixes, err := m.MigrateToV2()
	Expect(err).NotTo(HaveOccurred())
	Expect(success).To(BeTrue())
	Expect(fixes).To(BeNumerically(">", 0))

	// Verify the file was updated
	content, err := os.ReadFile(configPath)
	Expect(err).NotTo(HaveOccurred())
	Expect(string(content)).To(ContainSubstring(expectedContent))
}

// testSloglintMapping tests the sloglint key-naming-case mapping.
func testSloglintMapping(input, expected string, shouldExist bool) {
	rules := migration.DefaultRules()
	mapped, exists := rules.MapSloglintKeyNamingCase(input)
	Expect(exists).To(Equal(shouldExist))

	if shouldExist {
		Expect(mapped).To(Equal(expected))
	}
}

// runMigration creates a migrator and runs the migration, returning the result.
func runMigration(configPath string) (bool, int, error) {
	migrator, err := migration.NewMigrator(configPath, false)
	if err != nil {
		return false, 0, err
	}

	migrator.SetValidator(migration.MockValidator{})
	success, fixes, err := migrator.MigrateToV2()

	return success, fixes, err
}

// testMigrationWithConfig creates a config file and runs migration.
func testMigrationWithConfig(testDir, configContent string) string {
	configPath := writeYMLConfig(testDir, configContent)

	success, fixes, err := runMigration(configPath)
	Expect(err).NotTo(HaveOccurred())
	Expect(success).To(BeTrue())
	Expect(fixes).To(BeNumerically(">", 0))

	return configPath
}

// testMigrationWithSimpleConfig creates a test dir, writes config and runs migration.
func testMigrationWithSimpleConfig(configContent string) {
	testDir := GinkgoT().TempDir()
	testMigrationWithConfig(testDir, configContent)
}

// v2ConfigWithExcludeDirs returns a v2 config with exclude-dirs.
func v2ConfigWithExcludeDirs(dirs ...string) string {
	var builder strings.Builder

	for _, dir := range dirs {
		builder.WriteString("  - " + dir + "\n")
	}

	return `version: "2"
run:
  timeout: 5m
exclude-dirs:
` + builder.String() + `linters:
  enable:
    - errcheck
`
}

// v2ConfigWithExcludeFiles returns a v2 config with exclude-files.
func v2ConfigWithExcludeFiles(files ...string) string {
	var builder strings.Builder

	for _, file := range files {
		builder.WriteString("  - \"" + file + "\"\n")
	}

	return `version: "2"
run:
  timeout: 5m
exclude-files:
` + builder.String() + `
linters:
  enable:
    - errcheck
`
}
