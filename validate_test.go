package goose_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"

	"github.com/pressly/goose/v3"
	"github.com/stretchr/testify/require"
)

func TestValidate(t *testing.T) {
	goose.ResetGlobalMigrations()
	t.Cleanup(goose.ResetGlobalMigrations)

	t.Run("valid_migrations", func(t *testing.T) {
		goose.SetBaseFS(os.DirFS("testdata"))
		t.Cleanup(func() { goose.SetBaseFS(nil) })
		require.NoError(t, goose.RunContext(context.Background(), "validate", nil, "migrations"))
	})
	t.Run("run_command", func(t *testing.T) {
		// The validate command must be available to custom binaries calling the
		// goose.Run family of functions.
		goose.AddNamedMigrationContext("00099_registered.go", nil, nil)
		t.Cleanup(goose.ResetGlobalMigrations)
		require.NoError(t, goose.RunContext(context.Background(), "validate", nil, "testdata/migrations"))
	})
	t.Run("invalid_sql_migration", func(t *testing.T) {
		dir := t.TempDir()
		// Missing the required '-- +goose Up' annotation.
		writeFile(t, dir, "00001_no_annotation.sql", "SELECT 1;\n")
		err := goose.RunContext(context.Background(), "validate", nil, dir)
		require.Error(t, err)
		require.Contains(t, err.Error(), "failed to parse")
	})
	t.Run("unregistered_go_migration", func(t *testing.T) {
		dir := t.TempDir()
		writeFile(t, dir, "00001_users.go", "package migrations\n")
		err := goose.RunContext(context.Background(), "validate", nil, dir)
		require.Error(t, err)
		require.Contains(t, err.Error(), "must be registered")
	})
	t.Run("invalid_down_migration", func(t *testing.T) {
		dir := t.TempDir()
		// The Up part is valid, and the Down part has a statement that does not end.
		writeFile(t, dir, "00001_bad_down.sql", "-- +goose Up\nSELECT 1;\n-- +goose Down\n-- +goose StatementBegin\nSELECT 1;\n")
		err := goose.RunContext(context.Background(), "validate", nil, dir)
		require.Error(t, err)
		require.Contains(t, err.Error(), "00001_bad_down.sql")
		require.Contains(t, err.Error(), "missing '-- +goose StatementEnd'")
	})
	t.Run("registered_go_migration_with_sql_name", func(t *testing.T) {
		t.Cleanup(goose.ResetGlobalMigrations)
		goose.AddNamedMigrationContext("00099_b.sql", nil, nil)
		err := goose.RunContext(context.Background(), "validate", nil, "testdata/migrations")
		require.EqualError(t, err, `registered go migration "00099_b.sql" must have a .go file extension`)
	})
	t.Run("registered_go_migration_with_file", func(t *testing.T) {
		t.Cleanup(goose.ResetGlobalMigrations)
		dir := t.TempDir()
		writeFile(t, dir, "00001_users.go", "package migrations\n")
		goose.AddNamedMigrationContext("00001_users.go", nil, nil)
		require.NoError(t, goose.RunContext(context.Background(), "validate", nil, dir))
	})
	t.Run("embedded_filesystem", func(t *testing.T) {
		// Embedded migrations usually have only SQL files. A registered Go migration needs no file.
		t.Cleanup(goose.ResetGlobalMigrations)
		goose.SetBaseFS(fstest.MapFS{
			"migrations/00001_a.sql": {Data: []byte("-- +goose Up\nSELECT 1;\n")},
		})
		t.Cleanup(func() { goose.SetBaseFS(nil) })
		goose.AddNamedMigrationContext("00002_b.go", nil, nil)
		require.NoError(t, goose.RunContext(context.Background(), "validate", nil, "migrations"))
	})
	t.Run("duplicate_versions", func(t *testing.T) {
		dir := t.TempDir()
		writeFile(t, dir, "00001_a.sql", "-- +goose Up\nSELECT 1;\n")
		writeFile(t, dir, "00001_b.sql", "-- +goose Up\nSELECT 1;\n")
		err := goose.RunContext(context.Background(), "validate", nil, dir)
		require.ErrorContains(t, err, "found duplicate migration version 1")
	})
	t.Run("empty_dir", func(t *testing.T) {
		// Same as the other commands, such as up and status.
		err := goose.RunContext(context.Background(), "validate", nil, t.TempDir())
		require.ErrorIs(t, err, goose.ErrNoMigrationFiles)
	})
	t.Run("dir_does_not_exist", func(t *testing.T) {
		err := goose.RunContext(context.Background(), "validate", nil, filepath.Join(t.TempDir(), "does-not-exist"))
		require.Error(t, err)
		require.Contains(t, err.Error(), "directory does not exist")
	})
}

func writeFile(t *testing.T, dir, name, content string) {
	t.Helper()
	err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0644)
	require.NoError(t, err)
}
