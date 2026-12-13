---
title: Test your migrations
description: Test goose migrations in a Go test with the provider. Apply all, reverse all, apply each migration one at a time, and run the same test on SQLite or Postgres.
---

A Go test can apply your migrations, reverse them, and check the schema. It finds a SQL error or a
Down part that does not reverse its Up part before the migration gets to a shared database. This
page gives one test file that runs on SQLite with no server, and on Postgres when you set an
environment variable.

## The layout

```text
myapp/
  go.mod
  migrations/
    00001_create_users.sql
    00002_add_email.sql
  migrations_test.go
```

The migration files are the same as in [Embedded in a Go binary](/goose/run/embed/#the-layout).
The module needs `github.com/pressly/goose/v3`, `github.com/jackc/pgx/v5`, and `modernc.org/sqlite`.
That SQLite driver is pure Go, so the test needs no C compiler.

## The test file

```go title="migrations_test.go"
package myapp

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"testing"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	_ "modernc.org/sqlite"
)

// newProvider returns a provider for an empty database. It uses Postgres if
// TEST_DATABASE_URL is set. If not, it uses a new SQLite file.
func newProvider(t *testing.T) (*goose.Provider, *sql.DB) {
	t.Helper()
	dialect, driver, dsn := goose.DialectSQLite3, "sqlite", filepath.Join(t.TempDir(), "test.db")
	if url := os.Getenv("TEST_DATABASE_URL"); url != "" {
		dialect, driver, dsn = goose.DialectPostgres, "pgx", url
	}
	db, err := sql.Open(driver, dsn)
	if err != nil {
		t.Fatal(err)
	}
	provider, err := goose.NewProvider(dialect, db, os.DirFS("migrations"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		// Reverse all migrations, so that the next test starts empty.
		// t.Context is canceled before cleanup functions run.
		if _, err := provider.DownTo(context.Background(), 0); err != nil {
			t.Errorf("clean up: %v", err)
		}
		db.Close()
	})
	return provider, db
}

// insertUser fails the test if the users table does not have all columns.
func insertUser(t *testing.T, db *sql.DB) {
	t.Helper()
	_, err := db.ExecContext(t.Context(),
		"INSERT INTO users (id, name, email) VALUES (1, 'alice', 'alice@example.com')")
	if err != nil {
		t.Fatalf("insert user: %v", err)
	}
}

func TestUpDownUp(t *testing.T) {
	ctx := t.Context()
	provider, db := newProvider(t)

	if _, err := provider.Up(ctx); err != nil {
		t.Fatalf("up: %v", err)
	}
	insertUser(t, db)

	if _, err := provider.DownTo(ctx, 0); err != nil {
		t.Fatalf("down to 0: %v", err)
	}
	if _, err := db.ExecContext(ctx, "SELECT 1 FROM users"); err == nil {
		t.Fatal("table users exists after DownTo(0)")
	}

	if _, err := provider.Up(ctx); err != nil {
		t.Fatalf("up again: %v", err)
	}
	insertUser(t, db)
}

func TestEachMigration(t *testing.T) {
	ctx := t.Context()
	provider, _ := newProvider(t)

	for {
		result, err := provider.UpByOne(ctx)
		if errors.Is(err, goose.ErrNoNextVersion) {
			break // All migrations are applied.
		}
		if err != nil {
			t.Fatalf("up: %v", err)
		}
		version := result.Source.Version
		// Reverse the migration, then apply it again.
		if _, err := provider.Down(ctx); err != nil {
			t.Fatalf("down %d: %v", version, err)
		}
		if _, err := provider.UpByOne(ctx); err != nil {
			t.Fatalf("up %d again: %v", version, err)
		}
		t.Logf("version %d: up, down, up", version)
	}
}
```

On SQLite, each test gets a new database file in a temporary directory. The file has two tests:

- **`TestUpDownUp`** applies all migrations, reverses all of them with `DownTo(0)`, and applies them
  again. After each step it checks the schema with a query.
- **`TestEachMigration`** applies the migrations one at a time with `UpByOne`. After each one, it
  reverses that migration with `Down` and applies it again. This checks each pair of Up and Down
  parts.

## Run the test on SQLite

```shell
go test -v ./...
```

```text frame="terminal" title="Output"
=== RUN   TestUpDownUp
--- PASS: TestUpDownUp (0.01s)
=== RUN   TestEachMigration
    migrations_test.go:95: version 1: up, down, up
    migrations_test.go:95: version 2: up, down, up
--- PASS: TestEachMigration (0.01s)
PASS
ok  	example.com/myapp	0.347s
```

## What a failure looks like

Remove the statement from the Down part of `00002_add_email.sql`, then run `go test -v ./...` again:

```text frame="terminal" title="Output"
=== RUN   TestUpDownUp
--- PASS: TestUpDownUp (0.01s)
=== RUN   TestEachMigration
    migrations_test.go:95: version 1: up, down, up
    migrations_test.go:93: up 2 again: partial migration error (type:sql,version:2): SQL logic error: duplicate column name: email (1)
--- FAIL: TestEachMigration (0.00s)
FAIL
FAIL	example.com/myapp	0.508s
FAIL
```

The empty Down part did not remove the column, so the second Up part failed. `TestUpDownUp` passes
with this error in the file, because `DROP TABLE users` in migration 1 also removes the column.
Keep both tests.

## Run the same test on Postgres

A test on SQLite does not prove that a migration works on Postgres. Use the database type and
version that you run in production. Start an empty Postgres, and give the test its connection
string:

```shell
docker run -d --name pg-test -e POSTGRES_PASSWORD=secret -p 5432:5432 postgres:17
export TEST_DATABASE_URL="postgres://postgres:secret@localhost:5432/postgres?sslmode=disable"
go test -count=1 -v ./...
```

```text frame="terminal" title="Output"
=== RUN   TestUpDownUp
--- PASS: TestUpDownUp (0.06s)
=== RUN   TestEachMigration
    migrations_test.go:95: version 1: up, down, up
    migrations_test.go:95: version 2: up, down, up
--- PASS: TestEachMigration (0.03s)
PASS
ok  	example.com/myapp	0.272s
```

Wait until Postgres accepts connections. The flag `-count=1` turns off the test cache.

:::caution
The cleanup function reverses all migrations. Give the test a database that has no other data. The
two tests use the same database, so do not call `t.Parallel()` in them.
:::

## Check one migration by hand

To check the last migration during development, use `goose redo`. It reverses the last migration
and applies it again:

```shell
goose -dir migrations sqlite3 app.db redo
```

```text frame="terminal" title="Output"
2026/12/12 15:27:20 OK   00002_add_email.sql (714.88µs)
2026/12/12 15:27:20 OK   00002_add_email.sql (509.5µs)
```

## Related pages

- [In CI](/goose/run/ci/) runs the same checks with the `goose` command in a CI job.
- [Provider](/goose/reference/provider/) lists the provider methods that the test uses.
