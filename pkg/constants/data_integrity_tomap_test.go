package constants_test

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("DefaultLinterSettings ToMap equivalence", func() {
	It("ireturn should produce correct allow list", func() {
		m := linterSettingsMap("ireturn")
		allow, ok := m["allow"]
		Expect(ok).To(BeTrue(), "ireturn settings missing allow key")
		allowSlice, ok := allow.([]any)
		Expect(ok).To(BeTrue(), "ireturn allow is not []any")
		Expect(allowSlice).To(HaveLen(5))
	})

	It("gocritic should produce disabled-checks list", func() {
		m := linterSettingsMap("gocritic")
		checks, ok := m["disabled-checks"]
		Expect(ok).To(BeTrue(), "gocritic settings missing disabled-checks key")
		checksSlice, ok := checks.([]any)
		Expect(ok).To(BeTrue(), "gocritic disabled-checks is not []any")
		Expect(checksSlice).To(ContainElement(ContainSubstring("ifElseChain")))
	})

	It("exhaustruct_v5 should produce ignore-patterns list", func() {
		m := linterSettingsMap("exhaustruct_v5")
		patterns, ok := m["ignore-patterns"]
		Expect(ok).To(BeTrue(), "exhaustruct_v5 settings missing ignore-patterns key")
		patternsSlice, ok := patterns.([]any)
		Expect(ok).To(BeTrue(), "exhaustruct_v5 ignore-patterns is not []any")
		Expect(patternsSlice).To(ContainElement(ContainSubstring("os/exec.Cmd")))
	})

	It("exhaustruct_v5 ignore-patterns should contain the canonical stdlib structs", func() {
		m := linterSettingsMap("exhaustruct_v5")
		patterns, ok := m["ignore-patterns"]
		Expect(ok).To(BeTrue(), "exhaustruct_v5 settings missing ignore-patterns key")
		patternsSlice, ok := patterns.([]any)
		Expect(ok).To(BeTrue(), "exhaustruct_v5 ignore-patterns is not []any")

		// These stdlib structs are the top sources of exhaustruct false-positive
		// noise (954 nolints across 146 configs in the cross-project audit).
		required := []string{
			"net/http.Client", "net/http.Server", "net/http.Request",
			"net/http.Response", "net/http.Transport", "net/http.Cookie",
			"net.TCPAddr", "net.Dialer", "log/slog.HandlerOptions",
			"sync.WaitGroup", "bytes.Buffer", "time.Ticker", "time.Timer",
			"os/exec.Cmd",
		}

		patternStrings := make([]string, 0, len(patternsSlice))
		for _, e := range patternsSlice {
			patternStrings = append(patternStrings, e.(string))
		}

		for _, r := range required {
			Expect(patternStrings).To(ContainElement(r),
				"exhaustruct_v5 ignore-patterns must contain canonical stdlib struct %q", r)
		}
	})

	It("revive should produce rules with disabled entries", func() {
		m := linterSettingsMap("revive")
		rules, ok := m["rules"]
		Expect(ok).To(BeTrue(), "revive settings missing rules key")
		rulesSlice, ok := rules.([]any)
		Expect(ok).To(BeTrue(), "revive rules is not []any")
		Expect(rulesSlice).To(HaveLen(2))
	})

	It("varnamelen should produce ignore flags and names", func() {
		m := linterSettingsMap("varnamelen")
		Expect(m["ignore-map-index-ok"]).To(BeTrue())
		Expect(m["ignore-type-assert-ok"]).To(BeTrue())
		names, ok := m["ignore-names"]
		Expect(ok).To(BeTrue())
		namesSlice, ok := names.([]any)
		Expect(ok).To(BeTrue())
		Expect(namesSlice).To(HaveLen(11))
	})

	It("gomoddirectives should produce replace-local bool", func() {
		m := linterSettingsMap("gomoddirectives")
		Expect(m["replace-local"]).To(BeTrue())
	})

	It("ginkgolinter should produce forbid flags", func() {
		m := linterSettingsMap("ginkgolinter")
		Expect(m["forbid-focus-container"]).To(BeTrue())
		Expect(m["forbid-spec-pollution"]).To(BeTrue())
	})

	It("testifylint should produce enable-all and disable list", func() {
		m := linterSettingsMap("testifylint")
		Expect(m["enable-all"]).To(BeTrue())
		disable, ok := m["disable"]
		Expect(ok).To(BeTrue())
		disableSlice, ok := disable.([]any)
		Expect(ok).To(BeTrue())
		Expect(disableSlice).To(ContainElement(ContainSubstring("go-require")))
	})

	It("makezero should produce always bool", func() {
		m := linterSettingsMap("makezero")
		Expect(m["always"]).To(BeTrue())
	})

	It("funlen should produce lines and statements thresholds", func() {
		m := linterSettingsMap("funlen")
		Expect(m["lines"]).To(Equal(200))
		Expect(m["statements"]).To(Equal(100))
	})

	It("gosec should produce excludes list", func() {
		m := linterSettingsMap("gosec")
		excludes, ok := m["excludes"]
		Expect(ok).To(BeTrue(), "gosec settings missing excludes key")
		excludesSlice, ok := excludes.([]any)
		Expect(ok).To(BeTrue(), "gosec excludes is not []any")
		Expect(excludesSlice).To(ContainElement(Equal("G304")))
		Expect(excludesSlice).To(ContainElement(Equal("G115")))
		// G104 (unhandled errors) is intentionally NOT excluded here —
		// errcheck's exclude-functions handles known-benign unhandled errors
		// surgically, while gosec catches security-relevant ones.
		Expect(excludesSlice).ToNot(ContainElement(Equal("G104")))
	})

	It("errcheck should produce exclude-functions list", func() {
		m := linterSettingsMap("errcheck")
		fns, ok := m["exclude-functions"]
		Expect(ok).To(BeTrue(), "errcheck settings missing exclude-functions key")
		fnsSlice, ok := fns.([]any)
		Expect(ok).To(BeTrue(), "errcheck exclude-functions is not []any")
		Expect(fnsSlice).To(ContainElement(Equal("(*os.File).Close")))
		Expect(fnsSlice).To(ContainElement(Equal("fmt.Fprintf")))
	})

	It("mnd should produce ignored-files list for test exclusion", func() {
		m := linterSettingsMap("mnd")
		files, ok := m["ignored-files"]
		Expect(ok).To(BeTrue(), "mnd settings missing ignored-files key")

		filesSlice, ok := files.([]any)
		Expect(ok).To(BeTrue(), "mnd ignored-files is not []any")
		Expect(filesSlice).To(ContainElement(Equal("_test\\.go")))
	})
})
