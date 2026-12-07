//go:build integration

package cli_test

import (
	"encoding/json/v2"
	"os"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("CLI Integration", func() {
	var tempDir string

	BeforeEach(func() {
		var err error
		tempDir, err = os.MkdirTemp("", "integration-test-*")
		Expect(err).NotTo(HaveOccurred())
	})

	AfterEach(func() {
		os.RemoveAll(tempDir)
	})

	// analyzeWithFormat runs analyze with a format and verifies the output contains expected substrings.
	analyzeWithFormat := func(format string, expected ...string) {
		configPath := writeMinimalTestConfig(tempDir)
		output, err := runCLI("analyze", "--config", configPath, "--format", format)
		Expect(err).NotTo(HaveOccurred())
		for _, e := range expected {
			Expect(string(output)).To(ContainSubstring(e))
		}
	}

	testStandardCommandContext(tempDir, "analyze")
	testStandardCommandContext(tempDir, "validate")

	Context("Analyze command", func() {
		It("should analyze with JSON output", func() {
			analyzeWithFormat("json", "recommendations")
		})

		It("should emit PascalCase JSON keys", func() {
			configPath := writeMinimalTestConfig(tempDir)
			output, err := runCLI("analyze", "--config", configPath, "--format", "json")
			Expect(err).NotTo(HaveOccurred())

			var raw map[string]any
			Expect(json.Unmarshal(output, &raw)).To(Succeed())

			Expect(raw).To(HaveKey("ConfigPath"))
			Expect(raw).To(HaveKey("EnabledLinters"))
			Expect(raw).To(HaveKey("DisabledLinters"))
			Expect(raw).To(HaveKey("CriticalCount"))
			Expect(raw).To(HaveKey("HighValueCount"))

			Expect(raw).NotTo(HaveKey("config_path"))
			Expect(raw).NotTo(HaveKey("enabled_linters"))
			Expect(raw).NotTo(HaveKey("critical_count"))
		})

		It("should analyze with SARIF output", func() {
			analyzeWithFormat("sarif", "$schema")
		})
	})

	Context("Validate command", func() {
		It("should validate a valid config", func() {
			configPath := writeMinimalTestConfig(tempDir)

			output, err := runCLI("validate", "--config", configPath)
			Expect(err).NotTo(HaveOccurred())

			Expect(string(output)).To(ContainSubstring("valid"))
		})

		It("should reject an invalid config", func() {
			configPath := writeTestConfig(tempDir, "version: \"1\"\n")

			_, err := runCLI("validate", "--config", configPath)
			Expect(err).To(HaveOccurred())
		})
	})

	Context("Report command", func() {
		It("should generate JSON report", func() {
			configPath := writeMinimalTestConfig(tempDir)

			reportPath := filepath.Join(tempDir, "report.json")
			output, err := runCLI(
				"report",
				"--config",
				configPath,
				"--format",
				"json",
				"--output",
				reportPath,
			)
			Expect(err).NotTo(HaveOccurred())

			Expect(string(output)).To(ContainSubstring("Report generated"))

			_, err = os.Stat(reportPath)
			Expect(err).NotTo(HaveOccurred())
		})

		It("should emit PascalCase JSON keys in report file", func() {
			configPath := writeMinimalTestConfig(tempDir)

			reportPath := filepath.Join(tempDir, "report.json")
			_, err := runCLI(
				"report",
				"--config",
				configPath,
				"--format",
				"json",
				"--output",
				reportPath,
			)
			Expect(err).NotTo(HaveOccurred())

			data, readErr := os.ReadFile(reportPath)
			Expect(readErr).NotTo(HaveOccurred())

			var raw map[string]any
			Expect(json.Unmarshal(data, &raw)).To(Succeed())

			Expect(raw).To(HaveKey("ConfigPath"))
			Expect(raw).To(HaveKey("Summary"))
			Expect(raw).To(HaveKey("EnabledLinters"))

			Expect(raw).NotTo(HaveKey("config_path"))
			Expect(raw).NotTo(HaveKey("enabled_linters"))
		})
	})

	Context("Migrate command", func() {
		It("should migrate v1 config to v2", func() {
			configPath := filepath.Join(tempDir, ".golangci.yml")
			v1Content := `linters-settings:
  gci:
    sections:
      - Standard
linters:
  enable:
    - gosec
`
			err := os.WriteFile(configPath, []byte(v1Content), 0o644)
			Expect(err).NotTo(HaveOccurred())

			output, err := runCLI("migrate", "--config", configPath)
			Expect(err).NotTo(HaveOccurred())

			Expect(string(output)).To(ContainSubstring("Migrated"))

			// Verify v2 format
			content, err := os.ReadFile(configPath)
			Expect(err).NotTo(HaveOccurred())
			Expect(string(content)).To(ContainSubstring("version: \"2\""))
		})
	})
})
