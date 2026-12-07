//go:build integration

package cli_test

import (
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

	Context("Configure command", func() {
		It("should create default config", func() {
			configPath := filepath.Join(tempDir, ".golangci.yml")

			output, err := runCLI("configure", "--config", configPath, "--priority", "critical")
			Expect(err).NotTo(HaveOccurred())

			// Check output
			outputStr := string(output)
			Expect(outputStr).To(ContainSubstring("Configuring golangci-lint"))

			// Check file was created
			_, err = os.Stat(configPath)
			Expect(err).NotTo(HaveOccurred())

			// Check file content
			content, err := os.ReadFile(configPath)
			Expect(err).NotTo(HaveOccurred())
			Expect(string(content)).To(ContainSubstring("version:"))
		})

		It("should support dry-run mode", func() {
			output, err := runCLI(
				"configure",
				"--config",
				writeMinimalTestConfig(tempDir),
				"--priority",
				"high",
				"--dry-run",
			)
			Expect(err).NotTo(HaveOccurred())

			Expect(string(output)).To(ContainSubstring("DRY-RUN"))
		})

		It("should support preset mode", func() {
			configPath := filepath.Join(tempDir, ".golangci.yml")

			output, err := runCLI("configure", "--config", configPath, "--preset", "minimal")
			Expect(err).NotTo(HaveOccurred())

			Expect(string(output)).To(ContainSubstring("Applying preset"))
			Expect(string(output)).To(ContainSubstring("minimal"))
		})

		It("should support detect mode", func() {
			// Create a simple Go module
			goModPath := filepath.Join(tempDir, "go.mod")
			err := os.WriteFile(goModPath, []byte("module test\n\ngo 1.21\n"), 0o644)
			Expect(err).NotTo(HaveOccurred())

			// Create a main package
			mainPath := filepath.Join(tempDir, "main.go")
			err = os.WriteFile(mainPath, []byte("package main\n\nfunc main() {}\n"), 0o644)
			Expect(err).NotTo(HaveOccurred())

			configPath := filepath.Join(tempDir, ".golangci.yml")

			// Change to temp dir for detection
			originalWd, err := os.Getwd()
			Expect(err).NotTo(HaveOccurred())
			defer os.Chdir(originalWd)

			err = os.Chdir(tempDir)
			Expect(err).NotTo(HaveOccurred())

			output, err := runCLI("configure", "--config", configPath, "--detect")
			Expect(err).NotTo(HaveOccurred())

			outputStr := string(output)
			Expect(outputStr).To(ContainSubstring("Detected project type"))
			Expect(outputStr).To(ContainSubstring("Selected preset"))
		})
	})

	Context("Check mode", func() {
		It("should exit 0 for optimal config", func() {
			configPath := filepath.Join(tempDir, ".golangci.yml")
			initialContent := `version: "2"
run:
  timeout: 5m
linters:
  enable:
    - gosec
    - errcheck
    - staticcheck
    - govet
`
			err := os.WriteFile(configPath, []byte(initialContent), 0o644)
			Expect(err).NotTo(HaveOccurred())

			_, err = runCLI(
				"configure",
				"--config",
				configPath,
				"--priority",
				"critical",
				"--check",
			)
			Expect(err).NotTo(HaveOccurred())
		})

		It("should exit 1 for suboptimal config", func() {
			configPath := writeMinimalTestConfig(tempDir)

			_, err := runCLI(
				"configure",
				"--config",
				configPath,
				"--priority",
				"critical",
				"--check",
			)
			Expect(err).To(HaveOccurred())
		})
	})

	Context("Diff mode", func() {
		It("should show diff for changes", func() {
			configPath := writeMinimalTestConfig(tempDir)

			output, err := runCLI(
				"configure",
				"--config",
				configPath,
				"--priority",
				"critical",
				"--diff",
			)
			Expect(err).NotTo(HaveOccurred())

			Expect(string(output)).To(ContainSubstring("Added"))
		})
	})
})
