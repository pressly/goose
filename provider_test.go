package goose_test

import (
	"context"
	"database/sql"
	"io/fs"
	"path/filepath"
	"sync"
	"testing"
	"testing/fstest"

	"github.com/pressly/goose/v3"
	"github.com/stretchr/testify/require"
	_ "modernc.org/sqlite"
)

func TestProvider(t *testing.T) {
	dir := t.TempDir()
	db, err := sql.Open("sqlite", filepath.Join(dir, "sql_embed.db"))
	require.NoError(t, err)
	t.Run("empty", func(t *testing.T) {
		_, err := goose.NewProvider(goose.DialectSQLite3, db, fstest.MapFS{})
		require.Error(t, err)
		require.ErrorIs(t, err, goose.ErrNoMigrations)
	})

	mapFS := fstest.MapFS{
		"migrations/001_foo.sql": {Data: []byte(`-- +goose Up`)},
		"migrations/002_bar.sql": {Data: []byte(`-- +goose Up`)},
	}
	fsys, err := fs.Sub(mapFS, "migrations")
	require.NoError(t, err)
	p, err := goose.NewProvider(goose.DialectSQLite3, db, fsys)
	require.NoError(t, err)
	sources := p.ListSources()
	require.Len(t, sources, 2)
	require.Equal(t, sources[0], newSource(goose.TypeSQL, "001_foo.sql", 1))
	require.Equal(t, sources[1], newSource(goose.TypeSQL, "002_bar.sql", 2))
}

func TestProviderSQLMigrationOrder(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		name      string
		filenames [3]string
	}{
		{"unpadded", [3]string{"1_create.sql", "2_alter.sql", "10_insert.sql"}},
		{"padded", [3]string{"001_create.sql", "002_alter.sql", "010_insert.sql"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			db := newDB(t)
			p, err := goose.NewProvider(goose.DialectSQLite3, db, fstest.MapFS{
				tt.filenames[0]: {Data: []byte(migration1)},
				tt.filenames[1]: {Data: []byte(migration2)},
				tt.filenames[2]: {Data: []byte("-- +goose Up\nINSERT INTO foo (id, name) VALUES (1, 'goose');")},
			}, goose.WithDisableGlobalRegistry(true))
			require.NoError(t, err)
			ctx := context.Background()
			t.Run("sources", func(t *testing.T) {
				sources := p.ListSources()
				require.Len(t, sources, 3)
				for i, version := range []int64{1, 2, 10} {
					require.Equal(t, newSource(goose.TypeSQL, tt.filenames[i], version), sources[i])
				}
			})
			t.Run("versions", func(t *testing.T) {
				current, target, err := p.GetVersions(ctx)
				require.NoError(t, err)
				require.Zero(t, current)
				require.EqualValues(t, 10, target)
			})
			t.Run("up", func(t *testing.T) {
				results, err := p.Up(ctx)
				require.NoError(t, err)
				require.Len(t, results, 3)
				var name string
				err = db.QueryRowContext(ctx, "SELECT name FROM foo WHERE id = 1").Scan(&name)
				require.NoError(t, err)
				require.Equal(t, "goose", name)
			})
		})
	}
}

var (
	migration1 = `
-- +goose Up
CREATE TABLE foo (id INTEGER PRIMARY KEY);
-- +goose Down
DROP TABLE foo;
`
	migration2 = `
-- +goose Up
ALTER TABLE foo ADD COLUMN name TEXT;
-- +goose Down
ALTER TABLE foo DROP COLUMN name;
`
	migration3 = `
-- +goose Up
CREATE TABLE bar (
    id INTEGER PRIMARY KEY,
    description TEXT
);
-- +goose Down
DROP TABLE bar;
`
	migration4 = `
-- +goose Up
-- Rename the 'foo' table to 'my_foo'
ALTER TABLE foo RENAME TO my_foo;

-- Add a new column 'timestamp' to 'my_foo'
ALTER TABLE my_foo ADD COLUMN timestamp TIMESTAMP DEFAULT CURRENT_TIMESTAMP;

-- +goose Down
-- Remove the 'timestamp' column from 'my_foo'
ALTER TABLE my_foo DROP COLUMN timestamp;

-- Rename the 'my_foo' table back to 'foo'
ALTER TABLE my_foo RENAME TO foo;
`
)

func TestPartialErrorUnwrap(t *testing.T) {
	err := &goose.PartialError{Err: goose.ErrNoCurrentVersion}
	require.ErrorIs(t, err, goose.ErrNoCurrentVersion)
}

func TestProviderSharedGoMigrationIsolation(t *testing.T) {
	t.Parallel()

	t.Run("no_cross_provider_source_leak", func(t *testing.T) {
		t.Parallel()
		shared := goose.NewGoMigration(
			2,
			&goose.GoFunc{
				RunTx: func(ctx context.Context, tx *sql.Tx) error {
					_, err := tx.ExecContext(ctx, "CREATE TABLE go_items (id INTEGER PRIMARY KEY)")
					return err
				},
			},
			&goose.GoFunc{
				RunTx: func(ctx context.Context, tx *sql.Tx) error {
					_, err := tx.ExecContext(ctx, "DROP TABLE go_items")
					return err
				},
			},
		)

		pWithFile, err := goose.NewProvider(
			goose.DialectSQLite3,
			newDB(t),
			fstest.MapFS{
				"00002_bar.go": {Data: []byte("package migrations")},
			},
			goose.WithDisableGlobalRegistry(true),
			goose.WithGoMigrations(shared),
		)
		require.NoError(t, err)
		require.Equal(t, []*goose.Source{newSource(goose.TypeGo, "00002_bar.go", 2)}, pWithFile.ListSources())
		require.Empty(t, shared.Source)

		pWithoutFile, err := goose.NewProvider(
			goose.DialectSQLite3,
			newDB(t),
			nil,
			goose.WithDisableGlobalRegistry(true),
			goose.WithGoMigrations(shared),
		)
		require.NoError(t, err)
		require.Equal(t, []*goose.Source{newSource(goose.TypeGo, "", 2)}, pWithoutFile.ListSources())

		pAltFile, err := goose.NewProvider(
			goose.DialectSQLite3,
			newDB(t),
			fstest.MapFS{
				"00002_alt.go": {Data: []byte("package migrations")},
			},
			goose.WithDisableGlobalRegistry(true),
			goose.WithGoMigrations(shared),
		)
		require.NoError(t, err)
		require.Equal(t, []*goose.Source{newSource(goose.TypeGo, "00002_alt.go", 2)}, pAltFile.ListSources())
		// Previous providers must retain their own source paths.
		require.Equal(t, []*goose.Source{newSource(goose.TypeGo, "00002_bar.go", 2)}, pWithFile.ListSources())

		ctx := context.Background()
		results, err := pWithoutFile.Up(ctx)
		require.NoError(t, err)
		require.Len(t, results, 1)
		require.Equal(t, newSource(goose.TypeGo, "", 2), results[0].Source)
	})

	t.Run("concurrent_new_provider", func(t *testing.T) {
		t.Parallel()
		shared := goose.NewGoMigration(2, nil, nil)

		const workers = 9
		dbs := make([]*sql.DB, workers)
		for i := range workers {
			dbs[i] = newDB(t)
		}

		var wg sync.WaitGroup
		errs := make(chan error, workers)
		for i := range workers {
			wg.Add(1)
			go func(idx int, db *sql.DB) {
				defer wg.Done()
				var fsys fs.FS
				wantPath := ""
				switch idx % 3 {
				case 0:
					wantPath = "00002_bar.go"
					fsys = fstest.MapFS{
						wantPath: {Data: []byte("package migrations")},
					}
				case 1:
					wantPath = "00002_alt.go"
					fsys = fstest.MapFS{
						wantPath: {Data: []byte("package migrations")},
					}
				}
				p, err := goose.NewProvider(
					goose.DialectSQLite3,
					db,
					fsys,
					goose.WithDisableGlobalRegistry(true),
					goose.WithGoMigrations(shared),
				)
				if err != nil {
					errs <- err
					return
				}
				sources := p.ListSources()
				if len(sources) != 1 || sources[0].Path != wantPath {
					errs <- fs.ErrInvalid
				}
			}(i, dbs[i])
		}
		wg.Wait()
		close(errs)
		for err := range errs {
			require.NoError(t, err)
		}
		require.Empty(t, shared.Source)
	})
}
