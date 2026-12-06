package migration_test

import (
	"github.com/larsartmann/golangci-lint-auto-configure/pkg/migration"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Validator", func() {
	Describe("MockValidator", func() {
		It("should always return nil", func() {
			v := migration.MockValidator{}
			Expect(v.ValidateConfig(nil)).To(Succeed())
		})
	})

	Describe("FailingValidator", func() {
		It("should return error with default message", func() {
			v := FailingValidator{}
			err := v.ValidateConfig(nil)
			Expect(err).To(HaveOccurred())
			Expect(err.Error()).To(ContainSubstring("mock validation failed"))
		})

		It("should return error with custom message", func() {
			v := FailingValidator{ErrorMessage: "custom error"}
			err := v.ValidateConfig(nil)
			Expect(err).To(HaveOccurred())
			Expect(err.Error()).To(ContainSubstring("custom error"))
		})
	})
})
