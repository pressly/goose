package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/pressly/goose/v3/internal/sqlparser"
	"github.com/stretchr/testify/require"
)

func TestInitMigrationParses(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "migrations")
	require.NoError(t, gooseInit(dir))
	files, err := filepath.Glob(filepath.Join(dir, "*_initial.sql"))
	require.NoError(t, err)
	require.Len(t, files, 1)
	data, err := os.ReadFile(files[0])
	require.NoError(t, err)
	require.Contains(t, string(data), `"-- +goose Up"`)
	require.Contains(t, string(data), `"-- +goose Down"`)

	for direction, want := range map[sqlparser.Direction]string{
		sqlparser.DirectionUp:   "SELECT 'up SQL query';",
		sqlparser.DirectionDown: "SELECT 'down SQL query';",
	} {
		stmts, useTx, err := sqlparser.ParseSQLMigration(bytes.NewReader(data), direction, false)
		require.NoError(t, err, direction.String())
		require.True(t, useTx)
		require.Equal(t, []string{want}, stmts)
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
