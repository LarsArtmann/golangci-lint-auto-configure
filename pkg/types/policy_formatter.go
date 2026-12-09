package types

import "fmt"

type FormatterPolicy struct {
	// Name is the golangci-lint formatter identifier.
	Name FormatterName
	// Priority is the recommendation priority (zero = Low).
	Priority FormatterPriority
	// Rationale is the human-readable reason for recommending the formatter.
	Rationale string
	// Description is the neutral display description (report metadata).
	Description string
	// AutoFix reports whether the formatter rewrites files.
	AutoFix bool
	// Core marks the validated default stack every project gets (the old
	// CoreFormatters list).
	Core bool
	// SupersededBy names a formatter that makes this one redundant when
	// enabled (gofmt -> gofumpt). Zero means none.
	SupersededBy FormatterName
	// Gate is the recommendation gate; zero = RecommendAlways.
	Gate Gate
	// Settings are the safe-default settings blocks.
	Settings []VersionedSettings
}

// Validate checks the record's structural invariants.
func (p FormatterPolicy) Validate() error {
	if p.Name == "" {
		return errPolicy("formatter record without a name")
	}

	if p.Gate.Kind == GateRequiresTech && p.Gate.Tech == "" {
		return fmt.Errorf("%w: formatter %s: RequiresTech gate requires a technology key",
			ErrInvalidPolicy, p.Name)
	}

	return nil
}

func errPolicy(message string) error { return fmt.Errorf("%w: %s", ErrInvalidPolicy, message) }
