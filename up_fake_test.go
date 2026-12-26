package goose_test

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"testing"

	"github.com/pressly/goose/v3"
	"github.com/stretchr/testify/require"
	_ "modernc.org/sqlite"
)

func TestUpFake(t *testing.T) {
	require.NoError(t, goose.SetDialect("sqlite3"))
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "00001_create.sql"), []byte(`-- +goose Up
CREATE TABLE should_not_exist (id int);
-- +goose Down
DROP TABLE should_not_exist;
`), 0o600))

	ctx := context.Background()
	openDB := func(name string) *sql.DB {
		db, err := sql.Open("sqlite", filepath.Join(dir, name))
		require.NoError(t, err)
		t.Cleanup(func() { require.NoError(t, db.Close()) })
		return db
	}

	fakeDB := openDB("fake.db")
	require.NoError(t, goose.UpContext(ctx, fakeDB, dir, goose.WithFake()))
	version, err := goose.GetDBVersionContext(ctx, fakeDB)
	require.NoError(t, err)
	require.EqualValues(t, 1, version)
	var name string
	err = fakeDB.QueryRowContext(ctx, `SELECT name FROM sqlite_master WHERE type = 'table' AND name = 'should_not_exist'`).Scan(&name)
	require.ErrorIs(t, err, sql.ErrNoRows)

	realDB := openDB("real.db")
	require.NoError(t, goose.UpContext(ctx, realDB, dir))
	require.NoError(t, realDB.QueryRowContext(ctx, `SELECT name FROM sqlite_master WHERE type = 'table' AND name = 'should_not_exist'`).Scan(&name))
	require.Equal(t, "should_not_exist", name)

	err = goose.UpContext(ctx, openDB("invalid.db"), dir, goose.WithFake(), goose.WithNoVersioning())
	require.ErrorContains(t, err, "fake migrations cannot be used with no-versioning")
}

func TestWithFakeRejectsNonUpCommands(t *testing.T) {
	require.NoError(t, goose.SetDialect("sqlite3"))
	ctx := context.Background()
	tests := []struct {
		name string
		run  func(*sql.DB, string) error
	}{
		{"Down", func(db *sql.DB, dir string) error { return goose.DownContext(ctx, db, dir, goose.WithFake()) }},
		{"DownTo", func(db *sql.DB, dir string) error { return goose.DownToContext(ctx, db, dir, 0, goose.WithFake()) }},
		{"Redo", func(db *sql.DB, dir string) error { return goose.RedoContext(ctx, db, dir, goose.WithFake()) }},
		{"Reset", func(db *sql.DB, dir string) error { return goose.ResetContext(ctx, db, dir, goose.WithFake()) }},
		{"Status", func(db *sql.DB, dir string) error { return goose.StatusContext(ctx, db, dir, goose.WithFake()) }},
		{"Version", func(db *sql.DB, dir string) error { return goose.VersionContext(ctx, db, dir, goose.WithFake()) }},
	}
	for _, command := range []string{"down", "down-to", "redo", "reset", "status", "version", "create", "fix", "validate"} {
		args := []string(nil)
		switch command {
		case "down-to":
			args = []string{"0"}
		case "create":
			args = []string{"unexpected", "sql"}
		}
		tests = append(tests, struct {
			name string
			run  func(*sql.DB, string) error
		}{"Run/" + command, func(db *sql.DB, dir string) error {
			return goose.RunWithOptionsContext(ctx, command, db, dir, args, goose.WithFake())
		}})
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			require.NoError(t, os.WriteFile(filepath.Join(dir, "00001_create.sql"), []byte(`-- +goose Up
CREATE TABLE keep_me (id int);
-- +goose Down
DROP TABLE keep_me;
`), 0o600))
			db, err := sql.Open("sqlite", filepath.Join(dir, "test.db"))
			require.NoError(t, err)
			t.Cleanup(func() { require.NoError(t, db.Close()) })
			require.NoError(t, goose.UpContext(ctx, db, dir))
			_, err = db.ExecContext(ctx, "INSERT INTO keep_me VALUES (42)")
			require.NoError(t, err)

			require.ErrorContains(t, tt.run(db, dir), "fake migrations are only supported with up commands")
			var id int
			require.NoError(t, db.QueryRowContext(ctx, "SELECT id FROM keep_me").Scan(&id))
			require.Equal(t, 42, id)
			version, err := goose.GetDBVersionContext(ctx, db)
			require.NoError(t, err)
			require.EqualValues(t, 1, version)
		})
	}
}
