package migration_test

import (
	"os"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"go.yaml.in/yaml/v3"
)

var _ = Describe("wrapcheck setting renames", func() {
	It("renames every v1 camelCase key to its v2 kebab-case successor", func() {
		testDir := GinkgoT().TempDir()

		configPath := testMigrationWithConfig(testDir, `version: "1"
linters-settings:
  wrapcheck:
    ignoreSigs:
      - ".Errorf("
    ignoreSigRegexps:
      - "fmt\\."
    ignorePackageGlobs:
      - "encoding/*"
    ignoreInterfaceRegexps:
      - "^Endable$"
`)

		content, err := os.ReadFile(configPath)
		Expect(err).NotTo(HaveOccurred())

		var migrated struct {
			Linters struct {
				Settings struct {
					Wrapcheck map[string]any `yaml:"wrapcheck"`
				} `yaml:"settings"`
			} `yaml:"linters"`
		}

		Expect(yaml.Unmarshal(content, &migrated)).To(Succeed())

		wrapcheck := migrated.Linters.Settings.Wrapcheck
		Expect(wrapcheck).NotTo(BeNil(), "wrapcheck settings block must survive the migration")

		for _, key := range []string{"ignore-sigs", "ignore-sig-regexps", "ignore-package-globs", "ignore-interface-regexps"} {
			Expect(wrapcheck).To(HaveKey(key),
				"v1 camelCase keys must be renamed with their values intact, not dropped: missing %s", key)
		}

		for _, legacy := range []string{"ignoreSigs", "ignoreSigRegexps", "ignorePackageGlobs", "ignoreInterfaceRegexps"} {
			Expect(wrapcheck).NotTo(HaveKey(legacy), "legacy key %s must not survive the v2 migration", legacy)
		}
	})
})

var _ = Describe("v1→v2 settings conversions from the upstream migration guide", func() {
	// parseSettingsAfterMigration runs the migrator on configContent and returns
	// the migrated settings map for linterName (linters.settings.<linterName>).
	parseSettingsAfterMigration := func(configContent, linterName string) map[string]any {
		testDir := GinkgoT().TempDir()
		configPath := testMigrationWithConfig(testDir, configContent)

		content, err := os.ReadFile(configPath)
		Expect(err).NotTo(HaveOccurred())

		var migrated struct {
			Linters struct {
				Settings map[string]map[string]any `yaml:"settings"`
			} `yaml:"linters"`
		}

		Expect(yaml.Unmarshal(content, &migrated)).To(Succeed())

		return migrated.Linters.Settings[linterName]
	}

	It("renames misspell.ignore-words to ignore-rules", func() {
		settings := parseSettingsAfterMigration(`version: "1"
linters-settings:
  misspell:
    ignore-words:
      - "unknown"
`, "misspell")

		Expect(settings).To(HaveKey("ignore-rules"))
		Expect(settings).NotTo(HaveKey("ignore-words"))
		Expect(settings["ignore-rules"]).To(ContainElement("unknown"))
	})

	It("renames predeclared.q to qualified-name and converts ignore string to a list", func() {
		settings := parseSettingsAfterMigration(`version: "1"
linters-settings:
  predeclared:
    q: true
    ignore: "cap"
`, "predeclared")

		Expect(settings).To(HaveKey("qualified-name"))
		Expect(settings).NotTo(HaveKey("q"))
		Expect(settings["ignore"]).To(SatisfyAny(
			BeAssignableToTypeOf([]string{}),
			BeAssignableToTypeOf([]any{}),
		), "v1 bare-string ignore must become a v2 list, not a bare string")
		Expect(settings["ignore"]).To(ContainElement("cap"))
	})

	It("converts sloglint.context-only=true to context: all and drops context-only=false", func() {
		settings := parseSettingsAfterMigration(`version: "1"
linters-settings:
  sloglint:
    context-only: true
    no-global-all: false
`, "sloglint")

		Expect(settings).To(HaveKeyWithValue("context", "all"))
		Expect(settings).NotTo(HaveKey("context-only"))

		settings = parseSettingsAfterMigration(`version: "1"
linters-settings:
  sloglint:
    context-only: false
`, "sloglint")

		Expect(settings).NotTo(HaveKey("context-only"), "false context-only is the v1 default and must be dropped")
		Expect(settings).NotTo(HaveKey("context"))
	})

	It("converts govet.check-shadowing=true to enabling the shadow analyzer", func() {
		settings := parseSettingsAfterMigration(`version: "1"
linters-settings:
  govet:
    check-shadowing: true
`, "govet")

		Expect(settings).NotTo(HaveKey("check-shadowing"))
		Expect(settings["enable"]).To(ContainElement("shadow"))

		settings = parseSettingsAfterMigration(`version: "1"
linters-settings:
  govet:
    check-shadowing: true
    enable:
      - "shadow"
      - "asmdecl"
`, "govet")

		Expect(settings["enable"]).To(HaveLen(2),
			"shadow must not be appended twice when the user already enables it")
	})

	It("drops removed errcheck, unused, and usestdlibvars keys", func() {
		settings := parseSettingsAfterMigration(`version: "1"
linters-settings:
  errcheck:
    exclude: "errcheck-exclude.txt"
    check-type-assertions: true
  unused:
    exported-is-used: false
  usestdlibvars:
    os-dev-null: true
    http-method: true
`, "errcheck")

		Expect(settings).NotTo(HaveKey("exclude"), "v1 errcheck.exclude is removed upstream with no 1:1 successor")
		Expect(settings).To(HaveKey("check-type-assertions"), "valid errcheck settings must survive")

		unused := parseSettingsAfterMigration(`version: "1"
linters-settings:
  unused:
    exported-is-used: true
`, "unused")
		Expect(unused).NotTo(HaveKey("exported-is-used"))

		usestdlibvars := parseSettingsAfterMigration(`version: "1"
linters-settings:
  usestdlibvars:
    os-dev-null: true
    syslog-priority: true
    http-method: true
`, "usestdlibvars")
		Expect(usestdlibvars).NotTo(HaveKey("os-dev-null"))
		Expect(usestdlibvars).NotTo(HaveKey("syslog-priority"))
		Expect(usestdlibvars).To(HaveKey("http-method"), "valid usestdlibvars settings must survive")
	})

	It("rewrites gocritic ruleguard paths from ${configDir} to ${base-path}", func() {
		settings := parseSettingsAfterMigration(`version: "1"
linters-settings:
  gocritic:
    settings:
      ruleguard:
        rules: "rules.go,${configDir}/more-rules.go"
`, "gocritic")

		ruleguard := settings["settings"].(map[string]any)["ruleguard"].(map[string]any)
		Expect(ruleguard["rules"]).To(Equal("rules.go,${base-path}/more-rules.go"))
	})
})
