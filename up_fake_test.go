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
