package validate

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestValidateDate_ValidFormats(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		input string
	}{
		{"standard date", "2024-01-15"},
		{"leap day", "2024-02-29"},
		{"year boundary start", "2024-01-01"},
		{"year boundary end", "2024-12-31"},
		{"far future", "2099-06-30"},
		{"past date", "1990-03-01"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if err := ValidateDate(tt.input); err != nil {
				t.Errorf("ValidateDate(%q) returned error: %v", tt.input, err)
			}
		})
	}
}

func TestValidateDate_InvalidFormats(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		input string
	}{
		{"empty string", ""},
		{"wrong separator", "2024/01/15"},
		{"no separator", "20240115"},
		{"month out of range", "2024-13-01"},
		{"day out of range", "2024-01-32"},
		{"non-leap Feb 29", "2023-02-29"},
		{"missing day", "2024-01"},
		{"text", "not-a-date"},
		{"extra part", "2024-01-15T00:00:00"},
		{"reversed order", "15-01-2024"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			err := ValidateDate(tt.input)
			if err == nil {
				t.Errorf("ValidateDate(%q) expected error, got nil", tt.input)
			}
		})
	}
}

func TestValidateDateRange_ValidRanges(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		start string
		end   string
	}{
		{"same day", "2024-03-15", "2024-03-15"},
		{"one day apart", "2024-03-15", "2024-03-16"},
		{"different months", "2024-01-01", "2024-06-30"},
		{"different years", "2023-12-31", "2024-01-01"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if err := ValidateDateRange(tt.start, tt.end); err != nil {
				t.Errorf("ValidateDateRange(%q, %q) returned error: %v", tt.start, tt.end, err)
			}
		})
	}
}

func TestValidateDateRange_InvalidStartDate(t *testing.T) {
	t.Parallel()
	err := ValidateDateRange("bad-date", "2024-03-15")
	if err == nil {
		t.Fatal("expected error for invalid start date, got nil")
	}
	if got := err.Error(); !strings.Contains(got, "start date") {
		t.Errorf("error should mention 'start date', got: %s", got)
	}
}

func TestValidateDateRange_InvalidEndDate(t *testing.T) {
	t.Parallel()
	err := ValidateDateRange("2024-03-15", "bad-date")
	if err == nil {
		t.Fatal("expected error for invalid end date, got nil")
	}
	if got := err.Error(); !strings.Contains(got, "end date") {
		t.Errorf("error should mention 'end date', got: %s", got)
	}
}

func TestValidateDateRange_StartAfterEnd(t *testing.T) {
	t.Parallel()
	err := ValidateDateRange("2024-06-15", "2024-01-01")
	if err == nil {
		t.Fatal("expected error when start is after end, got nil")
	}
	if got := err.Error(); !strings.Contains(got, "after") {
		t.Errorf("error should mention 'after', got: %s", got)
	}
}

func TestValidateControlChars_Valid(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		input string
	}{
		{"empty string", ""},
		{"plain ASCII", "hello world"},
		{"tab allowed", "col1\tcol2"},
		{"newline allowed", "line1\nline2"},
		{"carriage return allowed", "line1\r\nline2"},
		{"unicode", "こんにちは世界"},
		{"mixed allowed controls", "a\tb\nc\r\n"},
		{"printable special chars", "!@#$%^&*()"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if err := ValidateControlChars(tt.input); err != nil {
				t.Errorf("ValidateControlChars(%q) returned error: %v", tt.input, err)
			}
		})
	}
}

func TestValidateControlChars_Invalid(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		input    string
		wantChar byte
		wantPos  int
	}{
		{"null byte", "\x00abc", 0x00, 0},
		{"bell", "ab\x07c", 0x07, 2},
		{"backspace", "a\x08b", 0x08, 1},
		{"escape", "\x1bfoo", 0x1b, 0},
		{"form feed", "x\x0cy", 0x0c, 1},
		{"start of heading", "\x01", 0x01, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			err := ValidateControlChars(tt.input)
			if err == nil {
				t.Fatalf("ValidateControlChars(%q) expected error, got nil", tt.input)
			}
			got := err.Error()
			if !strings.Contains(got, "control character") {
				t.Errorf("error should mention 'control character', got: %s", got)
			}
		})
	}
}

func TestValidateFilePath_ValidPaths(t *testing.T) {
	t.Parallel()
	tmp := t.TempDir()

	// Create a file inside the temp dir.
	filePath := filepath.Join(tmp, "testfile.txt")
	if err := os.WriteFile(filePath, []byte("data"), 0o644); err != nil {
		t.Fatal(err)
	}

	// Create a subdirectory with a file.
	subDir := filepath.Join(tmp, "sub")
	if err := os.MkdirAll(subDir, 0o755); err != nil {
		t.Fatal(err)
	}
	subFile := filepath.Join(subDir, "nested.txt")
	if err := os.WriteFile(subFile, []byte("nested"), 0o644); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name string
		path string
	}{
		{"temp dir itself", tmp},
		{"file in temp dir", filePath},
		{"nested file", subFile},
		{"subdirectory", subDir},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if err := ValidateFilePath(tt.path); err != nil {
				t.Errorf("ValidateFilePath(%q) returned error: %v", tt.path, err)
			}
		})
	}
}

func TestValidateFilePath_NonexistentPath(t *testing.T) {
	t.Parallel()
	err := ValidateFilePath("/nonexistent/path/that/does/not/exist")
	if err == nil {
		t.Fatal("expected error for nonexistent path, got nil")
	}
}

func TestValidateFilePath_Symlink(t *testing.T) {
	t.Parallel()
	tmp := t.TempDir()

	target := filepath.Join(tmp, "target.txt")
	if err := os.WriteFile(target, []byte("target"), 0o644); err != nil {
		t.Fatal(err)
	}

	link := filepath.Join(tmp, "link.txt")
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}

	// Symlink to an existing file should succeed (resolved path is clean).
	if err := ValidateFilePath(link); err != nil {
		t.Errorf("ValidateFilePath(symlink) returned error: %v", err)
	}
}

func TestValidateFilePath_BrokenSymlink(t *testing.T) {
	t.Parallel()
	tmp := t.TempDir()

	link := filepath.Join(tmp, "broken")
	if err := os.Symlink("/nonexistent/target", link); err != nil {
		t.Fatal(err)
	}

	err := ValidateFilePath(link)
	if err == nil {
		t.Fatal("expected error for broken symlink, got nil")
	}
}

func TestValidateEnum_Valid(t *testing.T) {
	t.Parallel()
	allowed := []string{"alpha", "beta", "gamma"}
	tests := []struct {
		name  string
		value string
	}{
		{"first option", "alpha"},
		{"middle option", "beta"},
		{"last option", "gamma"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if err := ValidateEnum(tt.value, allowed); err != nil {
				t.Errorf("ValidateEnum(%q, %v) returned error: %v", tt.value, allowed, err)
			}
		})
	}
}

func TestValidateEnum_Invalid(t *testing.T) {
	t.Parallel()
	allowed := []string{"alpha", "beta", "gamma"}
	tests := []struct {
		name  string
		value string
	}{
		{"not in list", "delta"},
		{"empty string", ""},
		{"case mismatch", "Alpha"},
		{"substring", "alph"},
		{"with space", " alpha"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			err := ValidateEnum(tt.value, allowed)
			if err == nil {
				t.Errorf("ValidateEnum(%q, %v) expected error, got nil", tt.value, allowed)
			}
			got := err.Error()
			if !strings.Contains(got, "must be one of") {
				t.Errorf("error should contain 'must be one of', got: %s", got)
			}
		})
	}
}

func TestValidateEnum_EmptyAllowed(t *testing.T) {
	t.Parallel()
	err := ValidateEnum("anything", nil)
	if err == nil {
		t.Fatal("expected error when allowed list is empty, got nil")
	}
}

func TestValidateBatchSize_WithinLimit(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		count int
		max   int
	}{
		{"zero count", 0, 100},
		{"well under max", 50, 100},
		{"exactly at max", 100, 100},
		{"max of one", 1, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if err := ValidateBatchSize(tt.count, tt.max, "items"); err != nil {
				t.Errorf("ValidateBatchSize(%d, %d, %q) returned error: %v", tt.count, tt.max, "items", err)
			}
		})
	}
}

func TestValidateBatchSize_ExceedsLimit(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		count    int
		max      int
		itemName string
	}{
		{"one over", 101, 100, "records"},
		{"way over", 1000, 50, "entries"},
		{"one exceeds zero", 1, 0, "items"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			err := ValidateBatchSize(tt.count, tt.max, tt.itemName)
			if err == nil {
				t.Fatalf("ValidateBatchSize(%d, %d, %q) expected error, got nil", tt.count, tt.max, tt.itemName)
			}
			got := err.Error()
			if !strings.Contains(got, tt.itemName) {
				t.Errorf("error should contain item name %q, got: %s", tt.itemName, got)
			}
			if !strings.Contains(got, "exceeds maximum") {
				t.Errorf("error should contain 'exceeds maximum', got: %s", got)
			}
		})
	}
}

func TestValidateJournalType_Valid(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		input string
	}{
		{"journal_entry", "journal_entry"},
		{"adjusting_entry", "adjusting_entry"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if err := ValidateJournalType(tt.input); err != nil {
				t.Errorf("ValidateJournalType(%q) returned error: %v", tt.input, err)
			}
		})
	}
}

func TestValidateJournalType_Invalid(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		input string
	}{
		{"empty", ""},
		{"unknown type", "credit_entry"},
		{"case mismatch", "Journal_Entry"},
		{"partial", "journal"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			err := ValidateJournalType(tt.input)
			if err == nil {
				t.Errorf("ValidateJournalType(%q) expected error, got nil", tt.input)
			}
		})
	}
}

func TestValidateTransitionType_Valid(t *testing.T) {
	t.Parallel()
	if err := ValidateTransitionType("monthly"); err != nil {
		t.Errorf("ValidateTransitionType(%q) returned error: %v", "monthly", err)
	}
}

func TestValidateTransitionType_Invalid(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		input string
	}{
		{"empty", ""},
		{"daily", "daily"},
		{"weekly", "weekly"},
		{"yearly", "yearly"},
		{"case mismatch", "Monthly"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			err := ValidateTransitionType(tt.input)
			if err == nil {
				t.Errorf("ValidateTransitionType(%q) expected error, got nil", tt.input)
			}
		})
	}
}

