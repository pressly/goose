package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestValidateDirectoryWithGlobCharacters(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "migrations[local]")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	migration := filepath.Join(dir, "00001_init.sql")
	if err := os.WriteFile(migration, []byte("-- +goose Up\nSELECT 1\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := printValidate(dir, false); err == nil || !strings.Contains(err.Error(), "missing semicolon") {
		t.Fatalf("expected a missing semicolon error for %s, got %v", migration, err)
	}
}

func TestFirstNonEmpty(t *testing.T) {
	tests := []struct {
		name     string
		input    []string
		expected string
	}{
		{
			name:     "no values",
			input:    []string{},
			expected: "",
		},
		{
			name:     "all empty values",
			input:    []string{"", "", ""},
			expected: "",
		},
		{
			name:     "single non-empty value at start",
			input:    []string{"value", "", ""},
			expected: "value",
		},
		{
			name:     "single non-empty value in middle",
			input:    []string{"", "value", ""},
			expected: "value",
		},
		{
			name:     "single non-empty value at end",
			input:    []string{"", "", "value"},
			expected: "value",
		},
		{
			name:     "multiple non-empty values",
			input:    []string{"first", "second", "third"},
			expected: "first",
		},
		{
			name:     "mixed empty and non-empty values",
			input:    []string{"", "value1", "", "value2"},
			expected: "value1",
		},
		{
			name:     "only one value, empty",
			input:    []string{""},
			expected: "",
		},
		{
			name:     "only one value, non-empty",
			input:    []string{"value"},
			expected: "value",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := firstNonEmpty(tt.input...)
			if result != tt.expected {
				t.Errorf("expected %q, got %q", tt.expected, result)
			}
		})
	}
}
