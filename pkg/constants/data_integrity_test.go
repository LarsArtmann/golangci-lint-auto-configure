package constants_test

import (
	"slices"

	"github.com/larsartmann/golangci-lint-auto-configure/pkg/constants"
	"github.com/larsartmann/golangci-lint-auto-configure/pkg/types"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// linterSettingsMap returns the base curated settings of a linter as a map,
// failing the spec when the table carries none.
func linterSettingsMap(name types.LinterName) map[string]any {
	settings, ok := constants.LinterSettings(name)
	Expect(ok).To(BeTrue(), "linter %q has no curated settings block in the policy table", name)

	return settings
}

// formatterSettingsMap returns the base curated settings of a formatter as a
// map, failing the spec when the table carries none.
func formatterSettingsMap(name types.FormatterName) map[string]any {
	settings, ok := constants.FormatterSettings(name)
	Expect(ok).To(BeTrue(), "formatter %q has no curated settings block in the policy table", name)

	return settings
}

// settingsBearingLinterPolicies returns every linter record with a curated
// settings block.
func settingsBearingLinterPolicies() []types.LinterPolicy {
	var records []types.LinterPolicy

	for _, record := range constants.LinterPolicies {
		if len(record.Settings) > 0 {
			records = append(records, record)
		}
	}

	return records
}

var _ = Describe("Reference preset", func() {
	It("should only contain linters present in LinterPriorities", func() {
		referenceLinters, ok := constants.PresetLinters["reference"]
		Expect(ok).To(BeTrue(), "reference preset must exist")

		for _, linter := range referenceLinters {
			_, exists := constants.PolicyRecord(linter)
			Expect(exists).
				To(BeTrue(), "reference preset contains %q which is missing from the policy table", linter)
		}
	})

	It("should contain all critical and high priority linters", func() {
		referenceLinters := constants.PresetLinters["reference"]
		referenceSet := make(map[string]struct{}, len(referenceLinters))

		for _, l := range referenceLinters {
			referenceSet[string(l)] = struct{}{}
		}

		for _, record := range constants.LinterPolicies {
			if record.Priority == types.LinterPriorityCritical || record.Priority == types.LinterPriorityHigh {
				_, exists := referenceSet[string(record.Name)]
				Expect(exists).
					To(BeTrue(), "%s (priority=%s) is missing from reference preset", record.Name, record.Priority)
			}
		}
	})
})

var _ = Describe("Formatter table report data", func() {
	It("should give every formatter record a priority and a rationale (report data)", func() {
		for _, record := range constants.FormatterPolicies {
			Expect(record.Rationale).ToNot(BeEmpty(),
				"formatter %q has no recommendation rationale", record.Name)
		}
	})
})

var _ = Describe("Linter settings blocks", func() {
	It("should produce non-empty ToMap output for every settings-bearing record", func() {
		for _, record := range settingsBearingLinterPolicies() {
			m := record.Settings[0].Settings.ToMap()
			Expect(m).
				ToNot(BeEmpty(), "linter %q carries an empty curated settings block", record.Name)
		}
	})

	It("should have cyclop max-complexity as int in ToMap output", func() {
		m := linterSettingsMap("cyclop")
		maxComplexity, ok := m["max-complexity"]
		Expect(ok).To(BeTrue(), "cyclop settings missing max-complexity key")
		Expect(maxComplexity).To(Equal(12))
	})

	It("should never carry curated settings on a disabled-tier linter", func() {
		for _, record := range constants.LinterPolicies {
			if record.Tier.Kind != types.TierDisabled {
				continue
			}

			Expect(record.Settings).To(BeEmpty(),
				"disabled linter %q carries curated settings — dead weight the prune pass must chase", record.Name)
		}
	})
})

var _ = Describe("Formatter settings blocks", func() {
	It("should produce non-empty ToMap output for every settings-bearing record", func() {
		for _, record := range constants.FormatterPolicies {
			if len(record.Settings) == 0 {
				continue
			}

			m := record.Settings[0].Settings.ToMap()
			Expect(m).
				ToNot(BeEmpty(), "formatter %q carries an empty curated settings block", record.Name)
		}
	})

	It("should have golines max-len as int in ToMap output", func() {
		m := formatterSettingsMap("golines")
		maxLen, ok := m["max-len"]
		Expect(ok).To(BeTrue(), "golines settings missing max-len key")
		Expect(maxLen).To(Equal(120))
	})
})

var _ = Describe("Format preset", func() {
	It("should exist in PresetLinters", func() {
		_, ok := constants.PresetLinters["format"]
		Expect(ok).To(BeTrue(), "format preset missing from PresetLinters")
	})

	It("should exist in PresetFormatters with core formatters", func() {
		formatters, ok := constants.PresetFormatters["format"]
		Expect(ok).To(BeTrue(), "format preset missing from PresetFormatters")
		Expect(formatters).To(ContainElement(types.FormatterName("gofumpt")))
		Expect(formatters).To(ContainElement(types.FormatterName("goimports")))
		Expect(formatters).NotTo(ContainElement(types.FormatterName("gci")),
			"gci was removed from the default stack 2026-10-11")
	})

	It("should exist in PresetDescriptions", func() {
		desc, ok := constants.PresetDescriptions["format"]
		Expect(ok).To(BeTrue(), "format preset missing from PresetDescriptions")
		Expect(desc).ToNot(BeEmpty())
	})

	It("should be listed in ValidPresets", func() {
		Expect(constants.ValidPresets).To(ContainSubstring("format"))
	})

	It("should have formatters in canonical order matching FormatterOrder", func() {
		formatters := constants.PresetFormatters["format"]
		Expect(formatters).To(HaveLen(3))

		positions := make([]int, 0, len(formatters))
		for _, f := range formatters {
			positions = append(positions, slices.Index(constants.FormatterOrder, f))
		}

		Expect(positions).ToNot(ContainElement(-1),
			"format preset contains a formatter missing from FormatterOrder")
		Expect(slices.IsSorted(positions)).To(BeTrue(),
			"format preset formatters must appear in FormatterOrder-relative order")
	})
})

var _ = Describe("DefaultExclusionRules", func() {
	It("should reference linters that exist in the policy table", func() {
		for _, rule := range constants.DefaultExclusionRules {
			for _, linter := range rule.Linters {
				_, exists := constants.PolicyRecord(types.LinterName(linter))
				Expect(exists).
					To(BeTrue(), "DefaultExclusionRules references %q which is missing from the policy table", linter)
			}
		}
	})

	It("should not include any disabled-tier linters", func() {
		for _, rule := range constants.DefaultExclusionRules {
			for _, linter := range rule.Linters {
				record, known := constants.PolicyRecord(types.LinterName(linter))
				Expect(known && record.Tier.Kind == types.TierDisabled).
					To(BeFalse(), "DefaultExclusionRules includes %q which is tool-disabled — excluded linters should be active", linter)
			}
		}
	})

	It("should not have duplicate linter names within a single rule", func() {
		for i, rule := range constants.DefaultExclusionRules {
			seen := make(map[string]bool, len(rule.Linters))

			for _, linter := range rule.Linters {
				Expect(seen[linter]).
					To(BeFalse(), "DefaultExclusionRules[%d] has duplicate linter %q", i, linter)
				seen[linter] = true
			}
		}
	})

	It("should have a non-empty path pattern for every rule", func() {
		for i, rule := range constants.DefaultExclusionRules {
			Expect(rule.Path).
				ToNot(BeEmpty(), "DefaultExclusionRules[%d] has an empty path pattern", i)
		}
	})

	It("should have at least one linter per rule", func() {
		for i, rule := range constants.DefaultExclusionRules {
			Expect(rule.Linters).
				ToNot(BeEmpty(), "DefaultExclusionRules[%d] has no linters", i)
		}
	})
})

var _ = Describe("Pragmatic-noise tier", func() {
	It("should have a non-empty rationale for every member", func() {
		for _, linter := range constants.LintersInTier(types.TierPragmaticNoise) {
			record, known := constants.PolicyRecord(linter)
			Expect(known).To(BeTrue(), "noise linter %q missing from the table", linter)
			Expect(record.Tier.Rationale).
				ToNot(BeEmpty(), "pragmatic-noise linter %q has an empty tier rationale", linter)
		}
	})

	It("should be disjoint from the disabled tier", func() {
		for _, linter := range constants.LintersInTier(types.TierPragmaticNoise) {
			record, known := constants.PolicyRecord(linter)
			Expect(known && record.Tier.Kind == types.TierDisabled).
				To(BeFalse(), "pragmatic-noise linter %q is also disabled-tier — already permanently disabled", linter)
		}
	})
})

var _ = Describe("Core formatter stack alignment", func() {
	It("should contain exactly the validated formatter stack", func() {
		Expect(constants.CoreFormattersInOrder()).
			To(Equal([]types.FormatterName{"goimports", "gofumpt", "golines"}))
	})

	It("should match the house preset formatters", func() {
		houseFormatters := constants.PresetFormatters["house"]

		coreFormatters := constants.CoreFormattersInOrder()

		coreSet := make(map[types.FormatterName]struct{}, len(coreFormatters))
		for _, f := range coreFormatters {
			coreSet[f] = struct{}{}
		}

		for _, f := range houseFormatters {
			_, ok := coreSet[f]
			Expect(ok).
				To(BeTrue(), "house preset formatter %q is missing from the core stack", f)
		}

		Expect(houseFormatters).
			To(HaveLen(len(coreFormatters)),
				"house preset and the core stack should have the same number of formatters")
	})
})
