package constants_test

import (
	"github.com/larsartmann/golangci-lint-auto-configure/pkg/constants"
	"github.com/larsartmann/golangci-lint-auto-configure/pkg/types"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// v0110WrapcheckBlock re-expresses the v0.11.x wrapcheck curated default
// independently of constants.wrapcheckV0110Block: the test pin is only as
// strong as its independence from the code under test.
func v0110WrapcheckBlock() map[string]any {
	return map[string]any{
		"ignore-sigs": []any{
			".Errorf(", "errors.New(", "errors.Unwrap(", "errors.Join(",
			".Wrap(", ".Wrapf(", ".WithMessage(", ".WithMessagef(", ".WithStack(",
		},
		"ignore-sig-regexps": []any{
			"encoding/json", "fmt\\.", "errors\\.", "slices\\.", "maps\\.",
			"sort\\.", "time\\.", "net/http", "os\\.", "io\\.", "strings\\.",
			"strconv\\.", "path\\.", "filepath\\.", "compress/gzip",
			"\\(context\\.Context\\)\\.Err",
		},
	}
}

func currentCuratedLinterBlock(name string) map[string]any {
	block, ok := constants.LinterSettings(types.LinterName(name))
	if !ok {
		return nil
	}

	return block
}

// sixKeyBlock builds a six-key settings block by inserting the given keys in
// order, so specs can hash the same block built under different insertions.
func sixKeyBlock(insertionOrder []string) map[string]any {
	values := map[string]any{
		"ignore-sigs":        []any{".Errorf(", "errors.New("},
		"ignore-sig-regexps": []any{"fmt\\.", "os\\."},
		"min-len":            4,
		"max-len":            80,
		"line-length":        120,
		"run-timeout":        "5m",
	}

	block := map[string]any{}
	for _, key := range insertionOrder {
		block[key] = values[key]
	}

	return block
}

var _ = Describe("Managed settings provenance", func() {
	Describe("HashSettingsBlock", func() {
		It("hashes structurally equal blocks identically regardless of key insertion order", func() {
			orders := [][]string{
				{"ignore-sigs", "ignore-sig-regexps", "min-len", "max-len", "line-length", "run-timeout"},
				{"run-timeout", "line-length", "max-len", "min-len", "ignore-sig-regexps", "ignore-sigs"},
				{"min-len", "run-timeout", "ignore-sigs", "line-length", "ignore-sig-regexps", "max-len"},
				{"max-len", "min-len", "line-length", "run-timeout", "ignore-sigs", "ignore-sig-regexps"},
			}

			hashes := make([]string, 0, len(orders))
			for _, order := range orders {
				hashes = append(hashes, constants.HashSettingsBlock(sixKeyBlock(order)))
			}

			for i, hash := range hashes {
				Expect(hash).To(Equal(hashes[0]), "insertion order %d produced a different hash", i)
			}
		})

		It("yields one identical hash across 50 repeated calls on the same block", func() {
			block := sixKeyBlock([]string{
				"run-timeout", "ignore-sigs", "line-length", "max-len", "ignore-sig-regexps", "min-len",
			})
			expected := constants.HashSettingsBlock(block)

			for range 50 {
				Expect(constants.HashSettingsBlock(block)).To(Equal(expected))
			}
		})

		It("distinguishes blocks that differ in any value", func() {
			a := map[string]any{"min-len": 4}
			b := map[string]any{"min-len": 5}

			Expect(constants.HashSettingsBlock(a)).NotTo(Equal(constants.HashSettingsBlock(b)))
		})

		It("preserves list order in the hash (order is semantic)", func() {
			a := map[string]any{"ignore-sigs": []any{"x", "y"}}
			b := map[string]any{"ignore-sigs": []any{"y", "x"}}

			Expect(constants.HashSettingsBlock(a)).NotTo(Equal(constants.HashSettingsBlock(b)))
		})
	})

	Describe("ManagedSettingsHistory", func() {
		It("records the v0.11.0 wrapcheck generation as tool-written but stale", func() {
			Expect(constants.IsHistoricalCuratedLinterBlock("wrapcheck", v0110WrapcheckBlock())).To(BeTrue())
		})

		It("does not claim user-tuned or unknown blocks", func() {
			tuned := v0110WrapcheckBlock()
			tuned["ignore-sigs"] = []any{".Errorf(", "my custom sig("}

			Expect(constants.IsHistoricalCuratedLinterBlock("wrapcheck", tuned)).To(BeFalse())

			gosecBlock := map[string]any{"excludes": []any{"G304"}}

			Expect(constants.IsHistoricalCuratedLinterBlock("gosec", gosecBlock)).To(BeFalse())
			Expect(constants.IsHistoricalCuratedLinterBlock("wrapcheck", map[string]any{})).To(BeFalse())
		})

		It("never records a stale entry that equals the live curated block (it would be noise)", func() {
			for _, generation := range constants.ManagedSettingsHistory {
				for name := range generation.LinterSettings {
					current := currentCuratedLinterBlock(name)
					Expect(current).NotTo(BeNil(), "history names %q, which must exist in the live table", name)
					Expect(constants.IsHistoricalCuratedLinterBlock(name, current)).
						To(BeFalse(), "history entry %s@%s equals the live curated block; "+
							"the entry is dead weight and the content change it recorded never shipped",
							name, generation.Since)
				}
			}
		})
	})
})
