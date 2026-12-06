package detection

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"

	errorfamily "github.com/larsartmann/go-error-family"
)

func (d *Detector) hasSwaggoConfigFile() bool {
	swaggoConfigFiles := []string{
		"swag.yml",
		"swag.yaml",
		"docs/swagger.yaml",
		"docs/swagger.json",
	}

	for _, f := range swaggoConfigFiles {
		_, err := os.Stat(filepath.Join(d.rootDir, f))
		if err == nil {
			return true
		}
	}

	return false
}

func (d *Detector) hasSwaggoInCode() (bool, error) {
	found := false

	walkErr := d.walkGoFiles(func(file *os.File) error {
		return d.scanFileForSwaggo(file, &found)
	})
	if walkErr != nil {
		return false, errorfamily.WrapTransient(walkErr, "detector.walk_failed", "walk directory")
	}

	return found, nil
}

func (d *Detector) scanFileForSwaggo(file *os.File, found *bool) error {
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		if d.containsSwaggoPattern(line) {
			*found = true

			return filepath.SkipAll
		}
	}

	if err := scanner.Err(); err != nil {
		return errorfamily.WrapTransient(err, "detector.scan_swaggo", "scan swaggo patterns")
	}

	return nil
}

func (d *Detector) containsSwaggoPattern(line string) bool {
	for _, pattern := range SwaggoPatterns {
		if strings.Contains(line, pattern) {
			return true
		}
	}

	return false
}
