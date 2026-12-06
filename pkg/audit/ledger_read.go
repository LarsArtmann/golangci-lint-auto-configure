package audit

import (
	"bufio"
	"encoding/json/v2"
	"os"
	"strings"

	errorfamily "github.com/larsartmann/go-error-family"
)

// ReadAll reads all entries from the ledger file at path.
// Malformed lines are skipped (crash resilience, mirroring BuildFlow's loader).
func ReadAll(path string) ([]Entry, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, errorfamily.WrapTransientf(err, "audit.open_ledger",
			"open audit ledger %q", path)
	}
	defer file.Close()

	var entries []Entry

	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, scannerMinBuffer), scannerMaxBuffer)

	for scanner.Scan() {
		if entry, ok := parseEntry(scanner.Text()); ok {
			entries = append(entries, entry)
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, errorfamily.WrapTransientf(err, "audit.scan_ledger",
			"scan audit ledger %q", path)
	}

	return entries, nil
}

// parseEntry decodes one JSONL line into an Entry. Returns ok=false for blank or
// malformed lines (malformed lines are skipped for crash resilience).
func parseEntry(line string) (Entry, bool) {
	line = strings.TrimSpace(line)
	if line == "" {
		return Entry{}, false
	}

	var entry Entry
	if err := json.Unmarshal([]byte(line), &entry); err != nil {
		return Entry{}, false
	}

	return entry, true
}

// PreviouslyAutoEnabled reads the ledger at path and returns the set of linter
// names that the tool has auto-enabled (ActionAddedToEnable) for the given
// repoHash. This is used by the fixer to detect regression loops: if a linter
// was auto-enabled in a previous run and is now absent from both enable and
// disable, the user deliberately removed it and the tool should not re-add it.
//
// Returns nil if path is empty, the file does not exist, or no entries match.
// Errors are not returned — cycle detection is best-effort and must never block
// a configure run.
func PreviouslyAutoEnabled(path, repoHash string) map[string]bool {
	if path == "" || repoHash == "" {
		return nil
	}

	entries, err := ReadAll(path)
	if err != nil {
		return nil
	}

	result := make(map[string]bool)

	for _, entry := range entries {
		if entry.RepoHash == repoHash && entry.Action == ActionAddedToEnable {
			result[entry.Linter] = true
		}
	}

	return result
}
