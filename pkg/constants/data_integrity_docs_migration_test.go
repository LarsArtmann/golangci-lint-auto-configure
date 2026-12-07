package constants_test

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/larsartmann/golangci-lint-auto-configure/pkg/constants"
	"github.com/larsartmann/golangci-lint-auto-configure/pkg/types"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// deprecatedLinterRecords returns every linter record carrying a supersession
// reason (the FEATURES migration-map contract).
func deprecatedLinterRecords() []types.LinterPolicy {
	var records []types.LinterPolicy

	for _, record := range constants.LinterPolicies {
		if record.SupersessionReason != "" {
			records = append(records, record)
		}
	}

	return records
}

// Docs-integrity derivation (M34): the "Deprecated Linter Migration Map"
// table in FEATURES.md must stay in lockstep with the policy table's
// supersession records — one row per record carrying a supersession reason,
// no extra rows, and the replacement column must match SupersededBy
// ("—" for entries with no direct replacement).
var _ = Describe("FEATURES deprecation migration map", func() {
	parseMigrationTable := func() map[string]string {
		content, err := os.ReadFile(filepath.Join("..", "..", "FEATURES.md"))
		Expect(err).ToNot(HaveOccurred(), "FEATURES.md must be readable from pkg/constants")

		lines := strings.Split(string(content), "\n")
		start := -1

		for i, line := range lines {
			if strings.HasPrefix(line, "### Deprecated Linter Migration Map") {
				start = i

				break
			}
		}

		Expect(start).To(BeNumerically(">=", 0),
			"FEATURES.md is missing the 'Deprecated Linter Migration Map' heading")

		rows := map[string]string{}

		for _, line := range lines[start+1:] {
			if strings.HasPrefix(line, "## ") {
				break
			}

			if !strings.HasPrefix(line, "| ") {
				continue
			}

			cells := strings.Split(strings.Trim(line, "| "), "|")
			for i := range cells {
				cells[i] = strings.TrimSpace(cells[i])
			}

			if cells[0] == "Deprecated" || strings.Contains(cells[0], "--") {
				continue
			}

			replacement := cells[1]
			if replacement == "—" {
				replacement = ""
			}

			rows[cells[0]] = replacement
		}

		return rows
	}

	It("has exactly one row per supersession record", func() {
		rows := parseMigrationTable()

		Expect(rows).To(HaveLen(len(deprecatedLinterRecords())),
			"FEATURES migration table and the policy table must cover the same number of deprecations")
	})

	It("agrees with the policy table on every replacement", func() {
		rows := parseMigrationTable()

		for _, record := range deprecatedLinterRecords() {
			rowReplacement, mapped := rows[string(record.Name)]
			Expect(mapped).
				To(BeTrue(), "deprecated linter %q is missing a row in the FEATURES migration table", record.Name)
			Expect(rowReplacement).
				To(Equal(string(record.SupersededBy)),
					"FEATURES migration table row %q disagrees with the policy table's SupersededBy", record.Name)
		}
	})

	It("has no rows outside the policy table's supersession records", func() {
		rows := parseMigrationTable()

		for deprecated := range rows {
			record, known := constants.PolicyRecord(types.LinterName(deprecated))
			Expect(known && record.SupersessionReason != "").
				To(BeTrue(), "FEATURES migration table row %q has no supersession record in the policy table", deprecated)
		}
	})
})
