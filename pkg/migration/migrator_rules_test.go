package migration_test

import (
	"github.com/larsartmann/golangci-lint-auto-configure/pkg/migration"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("MigrationRules", func() {
	Describe("DefaultRules", func() {
		It("should return rules with valid versions", func() {
			rules := migration.DefaultRules()
			Expect(rules).NotTo(BeNil())
			Expect(rules.IsValidVersion("2")).To(BeTrue())
			Expect(rules.IsValidVersion("2.8")).To(BeTrue())
			Expect(rules.IsValidVersion("2.12")).To(BeTrue())
			Expect(rules.IsValidVersion("2.12.2")).To(BeTrue())
			Expect(rules.IsValidVersion("1")).To(BeFalse())
			Expect(rules.IsValidVersion("1.57")).To(BeFalse())
		})

		It("should return deprecated properties for known linters", func() {
			rules := migration.DefaultRules()
			props := rules.GetDeprecatedProperties("cyclop")
			Expect(props).To(ContainElement("skip-tests"))
		})

		It("should return empty slice for unknown linters", func() {
			rules := migration.DefaultRules()
			props := rules.GetDeprecatedProperties("unknown-linter")
			Expect(props).To(BeEmpty())
		})

		It("should identify linters without settings", func() {
			rules := migration.DefaultRules()
			Expect(rules.IsLinterWithoutSettings("containedctx")).To(BeTrue())
			Expect(rules.IsLinterWithoutSettings("errcheck")).To(BeFalse())
		})

		It("should map modernize disable values", func() {
			rules := migration.DefaultRules()
			mapped, exists := rules.MapModernizeDisable("forvar")
			Expect(exists).To(BeTrue())
			Expect(mapped).To(Equal("forvar"))
		})

		It("should return false for unknown modernize disable values", func() {
			rules := migration.DefaultRules()
			_, exists := rules.MapModernizeDisable("unknown")
			Expect(exists).To(BeFalse())
		})

		It("should map sloglint key-naming-case values", func() {
			testSloglintMapping("snake", "snake", true)
		})

		It("should map camelCase to camel", func() {
			testSloglintMapping("camelCase", "camel", true)
		})

		It("should return false for unknown sloglint values", func() {
			testSloglintMapping("unknown", "", false)
		})
	})
})
