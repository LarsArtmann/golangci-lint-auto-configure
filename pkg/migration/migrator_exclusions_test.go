package migration_test

import (
	"os"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"go.yaml.in/yaml/v3"
)

var _ = Describe("v1 exclusion-rule criterion preservation", func() {
	It("carries source and path-except criteria into linters.exclusions.rules", func() {
		testDir := GinkgoT().TempDir()

		configPath := testMigrationWithConfig(testDir, `version: "1"
issues:
  exclude-rules:
    - path: _test\.go
      linters:
        - gocyclo
    - source: "//nolint:gomodguard"
      linters:
        - gomodguard
    - path-except: _test\.go
      linters:
        - dupl
`)

		content, err := os.ReadFile(configPath)
		Expect(err).NotTo(HaveOccurred())

		var migrated struct {
			Linters struct {
				Exclusions struct {
					Rules []struct {
						Path       string   `yaml:"path"`
						PathExcept string   `yaml:"path-except"`
						Text       string   `yaml:"text"`
						Source     string   `yaml:"source"`
						Linters    []string `yaml:"linters"`
					} `yaml:"rules"`
				} `yaml:"exclusions"`
			} `yaml:"linters"`
		}

		Expect(yaml.Unmarshal(content, &migrated)).To(Succeed())

		rules := migrated.Linters.Exclusions.Rules
		Expect(rules).To(HaveLen(3), "every v1 exclusion rule must survive the migration")

		byCriterion := func(criterion string) map[string]any {
			for _, rule := range rules {
				switch criterion {
				case "source":
					if rule.Source != "" {
						return map[string]any{"source": rule.Source, "linters": rule.Linters}
					}
				case "path-except":
					if rule.PathExcept != "" {
						return map[string]any{"path-except": rule.PathExcept, "linters": rule.Linters}
					}
				}
			}

			return nil
		}

		Expect(byCriterion("source")).NotTo(BeNil(),
			"a v1 rule scoped by source must not lose its criterion (previously dropped, leaving a possibly-invalid rule)")
		Expect(byCriterion("path-except")).NotTo(BeNil(),
			"a v1 rule scoped by path-except must not lose its criterion")
	})
})
