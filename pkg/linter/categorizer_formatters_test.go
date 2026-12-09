package linter_test

import (
	"github.com/larsartmann/golangci-lint-auto-configure/pkg/linter"
	"github.com/larsartmann/golangci-lint-auto-configure/pkg/types"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("CategorizeFormatters", func() {
	var analyzer *linter.Analyzer

	BeforeEach(func() {
		analyzer = linter.NewAnalyzer(linter.NewTestLogger())
	})

	Context("Redundant Formatter Detection", func() {
		It("should NOT recommend gofmt when gofumpt is enabled", func() {
			disabledFormatters := []types.FormatterInfo{
				{Name: "gofmt"},
			}

			enabledFormatters := []types.FormatterInfo{
				{Name: "gofumpt"},
			}

			recs := analyzer.CategorizeFormatters(disabledFormatters, enabledFormatters)

			names := extractFormatterNames(recs)
			Expect(names).NotTo(ContainElement("gofmt"))
		})

		It("should recommend gofmt when gofumpt is NOT enabled", func() {
			disabledFormatters := []types.FormatterInfo{
				{Name: "gofmt"},
			}

			recs := analyzer.CategorizeFormatters(disabledFormatters, []types.FormatterInfo{})

			names := extractFormatterNames(recs)
			Expect(names).To(ContainElement("gofmt"))
		})

		It("should recommend non-redundant formatters regardless", func() {
			disabledFormatters := []types.FormatterInfo{
				{Name: "golines"},
				{Name: "goimports"},
				{Name: "gofmt"},
			}

			enabledFormatters := []types.FormatterInfo{
				{Name: "gofumpt"},
			}

			recs := analyzer.CategorizeFormatters(disabledFormatters, enabledFormatters)

			names := extractFormatterNames(recs)
			Expect(names).To(ContainElement("golines"))
			Expect(names).To(ContainElement("goimports"))
			Expect(names).NotTo(ContainElement("gofmt"))
		})

		It("should skip manual-only formatters the fixer will not auto-enable", func() {
			disabledFormatters := []types.FormatterInfo{
				{Name: "gci"},
				{Name: "goimports"},
			}

			recs := analyzer.CategorizeFormatters(disabledFormatters, []types.FormatterInfo{})

			names := extractFormatterNames(recs)
			Expect(names).NotTo(ContainElement("gci"))
			Expect(names).To(ContainElement("goimports"))
		})
	})

	Context("Project-Specific Formatter Detection", func() {
		It("should skip swaggo when projectRoot is empty (fail-open)", func() {
			disabledFormatters := []types.FormatterInfo{
				{Name: "swaggo"},
				{Name: "gci"},
			}

			recs := analyzer.CategorizeFormatters(disabledFormatters, []types.FormatterInfo{})

			names := extractFormatterNames(recs)
			Expect(names).To(ContainElement("swaggo"))
			Expect(names).NotTo(ContainElement("gci"))
		})
	})

	Context("Empty Input", func() {
		It("should return empty recommendations for no disabled formatters", func() {
			recs := analyzer.CategorizeFormatters([]types.FormatterInfo{}, []types.FormatterInfo{})

			Expect(recs).To(BeEmpty())
		})
	})
})

// setupProjectWithGoMod creates a temp directory containing a go.mod with the
// given prefix and require directives. Returns the directory path for use as
