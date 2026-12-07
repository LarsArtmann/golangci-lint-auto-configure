//go:build integration

package cli_test

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// CLITimeout is the timeout for CLI command execution.
const CLITimeout = 30 * time.Second

// findBinary locates the CLI binary.
func findBinary() string {
	candidates := []string{
		"../../../bin/golangci-lint-auto-configure", // from internal/cli/
		"../../bin/golangci-lint-auto-configure",    // from cli/ (if compiled elsewhere)
		"bin/golangci-lint-auto-configure",          // from project root
	}

	// Also try relative to the test binary location
	if exe, err := os.Executable(); err == nil {
		dir := filepath.Dir(exe)
		for dir != "/" {
			candidate := filepath.Join(dir, "bin", "golangci-lint-auto-configure")
			candidates = append(candidates, candidate)
			parent := filepath.Dir(dir)
			if parent == dir {
				break
			}
			dir = parent
		}
	}

	for _, candidate := range candidates {
		if _, err := os.Stat(candidate); err == nil {
			return candidate
		}
	}

	return "../../../bin/golangci-lint-auto-configure" // fallback
}

// runCLI runs the CLI binary with the given arguments and returns output.
func runCLI(args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), CLITimeout)
	defer cancel()

	cmd := exec.CommandContext(ctx, findBinary(), args...)
	return cmd.CombinedOutput()
}

// minimalConfigContent returns a minimal valid v2 config for testing.
const minimalConfigContent = `version: "2"
run:
  timeout: 5m
linters:
  enable:
    - gosec
`

// writeTestConfig writes a test config to the given temp dir and returns the path.
func writeTestConfig(tempDir, content string) string {
	configPath := filepath.Join(tempDir, ".golangci.yml")
	Expect(os.WriteFile(configPath, []byte(content), 0o644)).To(Succeed())

	return configPath
}

// writeMinimalTestConfig writes the standard minimal test config and returns the path.
func writeMinimalTestConfig(tempDir string) string {
	return writeTestConfig(tempDir, minimalConfigContent)
}

// testConfigCommand creates a test config file, runs a CLI command, and returns the output.
func testConfigCommand(tempDir, command, configContent string) ([]byte, error) {
	configPath := writeTestConfig(tempDir, configContent)
	return runCLI(command, "--config", configPath)
}

// validConfigContent returns a config that passes all validation checks.
func validConfigContent() string {
	return `version: "2"
run:
  timeout: 5m
linters:
  enable:
    - gosec
    - errcheck
    - staticcheck
    - govet
`
}

// testStandardConfigCommand runs a CLI command with a standard test config
func testStandardConfigCommand(tempDir, command string) {
	output, err := testConfigCommand(tempDir, command, validConfigContent())
	// May fail if golangci-lint not installed, but should handle gracefully
	Expect(err).ToNot(HaveOccurred())
	Expect(output).ToNot(BeEmpty())
}

// testStandardCommandContext creates a Ginkgo Context and It block for testing a CLI command.
func testStandardCommandContext(tempDir, command string) {
	Context(command+" command", func() {
		It("should "+command+" config", func() {
			testStandardConfigCommand(tempDir, command)
		})
	})
}

// TestIntegration runs integration tests for the CLI.
func TestIntegration(t *testing.T) {
	// Skip if binary doesn't exist
	if _, err := os.Stat("../../../bin/golangci-lint-auto-configure"); os.IsNotExist(err) {
		t.Skip(
			"CLI binary not found, run 'go build -o bin/golangci-lint-auto-configure ./cmd/golangci-lint-auto-configure' first",
		)
	}

	RegisterFailHandler(Fail) //art-dupl:accept Ginkgo per-package bootstrap
	RunSpecs(t, "Integration Suite")
}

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

	Context("Help command", func() {
		It("should show help text", func() {
			output, err := runCLI("--help")
			Expect(err).NotTo(HaveOccurred())
			Expect(string(output)).To(ContainSubstring("golangci-lint-auto-configure"))
			Expect(string(output)).To(ContainSubstring("configure"))
		})

		It("should show configure help", func() {
			output, err := runCLI("configure", "--help")
			Expect(err).NotTo(HaveOccurred())
			Expect(string(output)).To(ContainSubstring("--priority"))
			Expect(string(output)).To(ContainSubstring("--preset"))
			Expect(string(output)).To(ContainSubstring("--detect"))
		})
	})

	Context("Version command", func() {
		It("should show version", func() {
			output, err := runCLI("--version")
			Expect(err).NotTo(HaveOccurred())
			// Version output varies, just check it doesn't fail
			Expect(len(output)).To(BeNumerically(">", 0))
		})
	})
})
