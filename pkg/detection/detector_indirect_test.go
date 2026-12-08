package detection_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	detectionpkg "github.com/larsartmann/golangci-lint-auto-configure/pkg/detection"
)

// writeGoModRequireBlock writes a go.mod whose dependencies live in a single
// require block — the shape `go mod tidy` produces and the only place the
// `// indirect` marker appears.
func writeGoModRequireBlock(dir string, requires ...string) error {
	var content strings.Builder

	content.WriteString("module example.com/reports\n\ngo 1.27\n\nrequire (\n")

	for _, req := range requires {
		content.WriteString("\t" + req + "\n")
	}

	content.WriteString(")\n")

	return os.WriteFile(filepath.Join(dir, "go.mod"), []byte(content.String()), 0o644)
}

// Tech gates ask "does this project's own code use the library?". An
// `// indirect` requirement answers "no": another module pulls it in, so the
// gated linter has nothing to check. Counting indirect requirements produced a
// phantom gohumanize recommendation on every configure run of every repo with
// a transitive go-humanize dependency (reports-system, 2026-12-08).
func TestDetector_TechGatesIgnoreIndirectRequirements(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name     string
		require  string
		want     bool
		detected func(string) bool
	}{
		{
			name:     "go-humanize direct opens the gate",
			require:  "github.com/dustin/go-humanize v1.1.0",
			want:     true,
			detected: func(dir string) bool { return detectionpkg.NewDetector(dir).HasGoHumanize() },
		},
		{
			name:     "go-humanize indirect keeps the gate shut",
			require:  "github.com/dustin/go-humanize v1.1.0 // indirect",
			want:     false,
			detected: func(dir string) bool { return detectionpkg.NewDetector(dir).HasGoHumanize() },
		},
		{
			name:     "clickhouse driver indirect keeps the gate shut",
			require:  "github.com/ClickHouse/clickhouse-go/v2 v2.20.0 // indirect",
			want:     false,
			detected: func(dir string) bool { return detectionpkg.NewDetector(dir).HasClickHouse() },
		},
		{
			name:     "arangodb driver indirect keeps the gate shut",
			require:  "github.com/arangodb/go-driver v1.6.0 // indirect",
			want:     false,
			detected: func(dir string) bool { return detectionpkg.NewDetector(dir).HasArangoDB() },
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			dir := t.TempDir()

			err := writeGoModRequireBlock(dir, testCase.require)
			if err != nil {
				t.Fatalf("Setup failed: %v", err)
			}

			if got := testCase.detected(dir); got != testCase.want {
				t.Errorf("detected = %t, want %t (require %q)", got, testCase.want, testCase.require)
			}
		})
	}
}
