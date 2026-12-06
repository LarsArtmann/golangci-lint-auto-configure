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

type goModInfo struct {
	modulePath string
	imports    []string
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
	}

	return inRequire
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

func (d *Detector) analyzeGoModWithError() (string, []string, error) {
	goModPath := filepath.Join(d.rootDir, "go.mod")

	file, err := os.Open(goModPath)
	if err != nil {
		return "", nil, errorfamily.WrapTransient(err, "detector.open_gomod", "open go.mod")
	}

	defer closeFile(file)

	scanner := bufio.NewScanner(file)
	info := scanGoMod(scanner)

	err = scanner.Err()
	if err != nil {
		return "", nil, errorfamily.WrapTransient(err, "detector.scan_gomod", "scan go.mod")
	}

	return info.modulePath, info.imports, nil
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
	_, imports, err := d.analyzeGoModWithError()
	if err != nil {
		return false
	}

	for _, imp := range imports {
		for _, swaggoImport := range SwaggoImports {
			if strings.Contains(imp, swaggoImport) {
				return true
			}
		}
	}

	return false
}
