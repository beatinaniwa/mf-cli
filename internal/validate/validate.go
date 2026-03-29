package validate

import (
	"fmt"
	"path/filepath"
	"strings"
	"time"
)

// ValidateDate checks that s is a valid YYYY-MM-DD date.
func ValidateDate(s string) error {
	if _, err := time.Parse("2006-01-02", s); err != nil {
		return fmt.Errorf("invalid date %q: expected YYYY-MM-DD format", s)
	}
	return nil
}

// ValidateDateRange checks that start and end are valid dates and start <= end.
func ValidateDateRange(start, end string) error {
	if err := ValidateDate(start); err != nil {
		return fmt.Errorf("start date: %w", err)
	}
	if err := ValidateDate(end); err != nil {
		return fmt.Errorf("end date: %w", err)
	}
	s, _ := time.Parse("2006-01-02", start)
	e, _ := time.Parse("2006-01-02", end)
	if s.After(e) {
		return fmt.Errorf("start date %s is after end date %s", start, end)
	}
	return nil
}

// ValidateControlChars rejects strings containing ASCII control characters
// other than TAB (0x09), LF (0x0A), and CR (0x0D).
func ValidateControlChars(s string) error {
	for i, r := range s {
		if r < 0x20 && r != 0x09 && r != 0x0A && r != 0x0D {
			return fmt.Errorf("invalid control character 0x%02x at position %d", r, i)
		}
	}
	return nil
}

// ValidateFilePath resolves symlinks and rejects paths containing traversal components.
func ValidateFilePath(path string) error {
	resolved, err := filepath.EvalSymlinks(path)
	if err != nil {
		return fmt.Errorf("resolving path %q: %w", path, err)
	}
	cleaned := filepath.Clean(resolved)
	for _, part := range strings.Split(cleaned, string(filepath.Separator)) {
		if part == ".." {
			return fmt.Errorf("path traversal detected in %q", path)
		}
	}
	return nil
}

// ValidateEnum checks that value is one of the allowed values.
func ValidateEnum(value string, allowed []string) error {
	for _, a := range allowed {
		if value == a {
			return nil
		}
	}
	return fmt.Errorf("invalid value %q: must be one of [%s]", value, strings.Join(allowed, ", "))
}

// ValidateBatchSize checks that count does not exceed max.
func ValidateBatchSize(count, max int, name string) error {
	if count > max {
		return fmt.Errorf("%s batch size %d exceeds maximum of %d", name, count, max)
	}
	return nil
}

// ValidateJournalType checks that s is a valid journal type.
func ValidateJournalType(s string) error {
	return ValidateEnum(s, []string{"journal_entry", "adjusting_entry"})
}

// ValidateTransitionType checks that s is a valid transition type.
func ValidateTransitionType(s string) error {
	return ValidateEnum(s, []string{"monthly"})
}
