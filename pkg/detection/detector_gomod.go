package detection

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"

	errorfamily "github.com/larsartmann/go-error-family"
)

func hasAnyImport(imports, targets []string) bool {
	for _, imp := range imports {
		for _, target := range targets {
			if strings.Contains(imp, target) {
				return true
			}
		}
	}

	return false
}

// hasAnyDirectImport matches targets against the DIRECT requirement set only.
// Tech gates (gohumanize, clickhouselint, arangolint) key on this: an
// `// indirect` requirement sits in the build list because another module
// pulls it in, so this module's own code never imports it and the linter has
// nothing to check. Counting indirect requirements produced phantom
// gohumanize recommendations for every repo with a transitive go-humanize
// dependency.
func hasAnyDirectImport(imports goModInfo, targets []string) bool {
	return hasAnyImport(imports.directImports, targets)
}

type goModInfo struct {
	modulePath string
	imports    []string
	// directImports holds the requirements WITHOUT the `// indirect` marker:
	// the modules this module actually imports.
	directImports []string
}

func scanGoMod(scanner *bufio.Scanner) goModInfo {
	var info goModInfo

	inRequire := false

	for scanner.Scan() {
		inRequire = processGoModLine(scanner.Text(), &info, inRequire)
	}

	return info
}

func processGoModLine(rawLine string, info *goModInfo, inRequire bool) bool {
	line := strings.TrimSpace(rawLine)

	if strings.HasPrefix(line, "module ") {
		info.modulePath = strings.TrimSpace(strings.TrimPrefix(line, "module"))

		return inRequire
	}

	if line == "require (" {
		return true
	}

	if line == ")" {
		return false
	}

	if imp := extractImportFromLine(line, inRequire); imp != "" {
		info.imports = append(info.imports, imp)

		if !isIndirectRequirement(line) {
			info.directImports = append(info.directImports, imp)
		}
	}

	return inRequire
}

// isIndirectRequirement reports whether a require line carries the
// `// indirect` marker, go.mod's signal that this module does not import the
// package itself.
func isIndirectRequirement(line string) bool {
	return strings.Contains(line, "// indirect")
}

func extractImportFromLine(line string, inRequire bool) string {
	if !inRequire && !strings.HasPrefix(line, "require ") {
		return ""
	}

	fields := strings.Fields(line)
	for i, field := range fields {
		if field == "require" && i == 0 {
			continue
		}

		if strings.Contains(field, "/") {
			return field
		}
	}

	return ""
}

func (d *Detector) analyzeGoModWithError() (goModInfo, error) {
	goModPath := filepath.Join(d.rootDir, "go.mod")

	file, err := os.Open(goModPath)
	if err != nil {
		return goModInfo{}, errorfamily.WrapTransient(err, "detector.open_gomod", "open go.mod")
	}

	defer closeFile(file)

	scanner := bufio.NewScanner(file)
	info := scanGoMod(scanner)

	err = scanner.Err()
	if err != nil {
		return goModInfo{}, errorfamily.WrapTransient(err, "detector.scan_gomod", "scan go.mod")
	}

	return info, nil
}

func (d *Detector) hasHTTPFramework(imports []string) bool {
	for _, imp := range imports {
		for _, framework := range HTTPFrameworks {
			if strings.Contains(imp, framework) {
				return true
			}
		}
	}

	return false
}

func (d *Detector) hasCLIFramework(imports []string) bool {
	for _, imp := range imports {
		for _, framework := range CLIFrameworks {
			if strings.Contains(imp, framework) {
				return true
			}
		}
	}

	return false
}

func (d *Detector) hasSwaggoInGoMod() bool {
	imports, err := d.analyzeGoModWithError()
	if err != nil {
		return false
	}

	return hasAnyDirectImport(imports, SwaggoImports)
}
