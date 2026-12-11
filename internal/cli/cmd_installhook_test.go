package cli_test

import (
	"os"
	"os/exec"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Context("install-hook command", func() {
	It("should install pre-commit hook in a git repo", func() {
		binaryPath := buildBinary()
		hookDir := filepath.Join(testDir, ".git", "hooks")
		Expect(os.MkdirAll(hookDir, 0o755)).To(Succeed())

		cmd := exec.Command("git", "init", testDir)
		_, err := cmd.CombinedOutput()
		Expect(err).NotTo(HaveOccurred())

		cmd = exec.Command(binaryPath, "install-hook")
		cmd.Dir = testDir
		output, err := cmd.CombinedOutput()
		Expect(err).NotTo(HaveOccurred(), string(output))
		Expect(string(output)).To(ContainSubstring("hook"))
	})

	It("writes only the git hook and never touches the config", func() {
		binaryPath := buildBinary()
		hookDir := filepath.Join(testDir, ".git", "hooks")
		Expect(os.MkdirAll(hookDir, 0o755)).To(Succeed())

		cmd := exec.Command("git", "init", testDir)
		_, err := cmd.CombinedOutput()
		Expect(err).NotTo(HaveOccurred())

		cmd = exec.Command(binaryPath, "install-hook")
		cmd.Dir = testDir
		output, err := cmd.CombinedOutput()
		Expect(err).NotTo(HaveOccurred(), string(output))

		Expect(filepath.Join(hookDir, "pre-commit")).To(BeAnExistingFile(),
			"the hook file is the only thing installhook may write")
		Expect(filepath.Join(testDir, ".golangci.yml")).NotTo(BeAnExistingFile(),
			"installhook must never create or mutate .golangci.yml — config convergence is configure's job")
	})

	It("refuses to overwrite an existing hook and leaves no staging file behind", func() {
		binaryPath := buildBinary()
		hookDir := filepath.Join(testDir, ".git", "hooks")
		Expect(os.MkdirAll(hookDir, 0o755)).To(Succeed())

		cmd := exec.Command("git", "init", testDir)
		_, err := cmd.CombinedOutput()
		Expect(err).NotTo(HaveOccurred())

		hookPath := filepath.Join(hookDir, "pre-commit")
		Expect(os.WriteFile(hookPath, []byte("#!/bin/sh\nexit 0\n"), 0o755)).To(Succeed())

		cmd = exec.Command(binaryPath, "install-hook")
		cmd.Dir = testDir
		output, err := cmd.CombinedOutput()
		Expect(err).To(HaveOccurred(), string(output))
		Expect(string(output)).To(ContainSubstring("already exists"))

		kept, err := os.ReadFile(hookPath)
		Expect(err).NotTo(HaveOccurred())
		Expect(string(kept)).To(Equal("#!/bin/sh\nexit 0\n"))

		entries, err := filepath.Glob(filepath.Join(hookDir, ".pre-commit.staged-*"))
		Expect(err).NotTo(HaveOccurred())
		Expect(entries).To(BeEmpty(), "the staged temp file must not survive a refused install")
	})

	It("creates the hooks directory when git kept only the sample dir", func() {
		binaryPath := buildBinary()

		Expect(os.RemoveAll(filepath.Join(testDir, ".git", "hooks"))).To(Succeed())

		cmd := exec.Command("git", "init", testDir)
		_, err := cmd.CombinedOutput()
		Expect(err).NotTo(HaveOccurred())
		Expect(os.RemoveAll(filepath.Join(testDir, ".git", "hooks"))).To(Succeed())

		cmd = exec.Command(binaryPath, "install-hook")
		cmd.Dir = testDir
		output, err := cmd.CombinedOutput()
		Expect(err).NotTo(HaveOccurred(), string(output))

		info, err := os.Stat(filepath.Join(testDir, ".git", "hooks", "pre-commit"))
		Expect(err).NotTo(HaveOccurred())
		Expect(info.Mode().Perm()).To(Equal(os.FileMode(0o755)))
	})
})
