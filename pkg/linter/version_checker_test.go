package linter

import (
	"bytes"
	"fmt"
	"strconv"
	"strings"

	"charm.land/log/v2"
	"github.com/larsartmann/golangci-lint-auto-configure/pkg/constants"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"golang.org/x/mod/semver"
)

var _ = Describe("validateVersion", func() {
	var (
		analyzer *Analyzer
		buf      *bytes.Buffer
	)

	BeforeEach(func() {
		buf = &bytes.Buffer{}
		logger := log.NewWithOptions(buf, log.Options{
			Level:           log.WarnLevel,
			ReportTimestamp: false,
		})
		analyzer = NewAnalyzer(logger)
	})

	Context("when version equals expected", func() {
		It("should not warn", func() {
			err := analyzer.validateVersion(constants.ExpectedGolangCILintVersion)
			Expect(err).ToNot(HaveOccurred())
			Expect(buf.String()).To(BeEmpty())
		})
	})

	Context("when version is older than expected but meets minimum", func() {
		It("should warn about unexpected version", func() {
			between := "v2.13.0"
			// Guards rot loudly: bump this spec constant together with the
			// constants when the minimum or recommendation moves.
			Expect(semver.Compare(between, constants.MinGolangCILintVersion)).
				To(BeNumerically(">=", 0), "spec constant must be >= MinGolangCILintVersion — update it when the minimum bumps")
			Expect(semver.Compare(between, constants.ExpectedGolangCILintVersion)).
				To(BeNumerically("<", 0), "spec constant must be < ExpectedGolangCILintVersion — update it when the recommendation bumps")

			err := analyzer.validateVersion(between)
			Expect(err).ToNot(HaveOccurred())
			Expect(buf.String()).To(ContainSubstring(between))
			Expect(buf.String()).To(ContainSubstring(constants.ExpectedGolangCILintVersion))
			Expect(buf.String()).To(ContainSubstring("recommended"))
		})
	})

	Context("when version is newer than expected", func() {
		It("should warn about unexpected version", func() {
			// Derived from the constant so a recommendation bump never breaks
			// this spec again: the next patch release is always "newer".
			newer := nextPatchVersion(constants.ExpectedGolangCILintVersion)
			Expect(semver.Compare(newer, constants.ExpectedGolangCILintVersion)).
				To(BeNumerically(">", 0), "derived spec constant must be > ExpectedGolangCILintVersion")

			err := analyzer.validateVersion(newer)
			Expect(err).ToNot(HaveOccurred())
			Expect(buf.String()).To(ContainSubstring(newer))
			Expect(buf.String()).To(ContainSubstring(constants.ExpectedGolangCILintVersion))
		})
	})

	Context("when version is below minimum", func() {
		It("should return an error without warning", func() {
			below := "v2.9.0"
			Expect(semver.Compare(below, constants.MinGolangCILintVersion)).
				To(BeNumerically("<", 0), "spec constant must be < MinGolangCILintVersion — update it when the minimum bumps")

			err := analyzer.validateVersion(below)
			Expect(err).To(HaveOccurred())
			Expect(buf.String()).To(BeEmpty())
		})
	})
})

// nextPatchVersion returns the version one patch above the given
// "vX.Y.Z" constant, so "newer than expected" scenarios track the
// recommendation instead of hardcoding the next upstream release.
func nextPatchVersion(version string) string {
	parts := strings.Split(strings.TrimPrefix(version, "v"), ".")
	if len(parts) != 3 {
		panic(fmt.Sprintf("nextPatchVersion: expected vX.Y.Z, got %q", version))
	}

	patch, err := strconv.Atoi(parts[2])
	if err != nil {
		panic(fmt.Sprintf("nextPatchVersion: unparsable patch in %q: %v", version, err))
	}

	return fmt.Sprintf("v%s.%s.%d", parts[0], parts[1], patch+1)
}
