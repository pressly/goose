---
title: Custom store
description: Implement the database.Store interface to control how goose records applied migrations, or to use a database that goose does not support.
---

goose keeps the applied versions in a version table. The code that reads and writes this table is
a store. goose has a store for each supported database.

Write your own store when you need a different table, or a database that goose does not support.
Examples:

- A version table with more columns, such as the user that applied the migration.
- A ClickHouse version table with a different engine.
- A database that has no goose dialect.

A custom store works only with the library. The `goose` command cannot use it.

## The Store interface

A store implements
[`database.Store`](https://pkg.go.dev/github.com/pressly/goose/v3/database#Store):

```go
type Store interface {
	// Tablename is the name of the version table.
	Tablename() string

	// CreateVersionTable creates the version table.
	CreateVersionTable(ctx context.Context, db DBTxConn) error

	// Insert adds a version to the version table.
	Insert(ctx context.Context, db DBTxConn, req InsertRequest) error

	// Delete removes a version from the version table.
	Delete(ctx context.Context, db DBTxConn, version int64) error

	// GetMigration returns one version. It must return ErrVersionNotFound
	// when the version is not in the table.
	GetMigration(ctx context.Context, db DBTxConn, version int64) (*GetMigrationResult, error)

	// GetLatestVersion returns the highest applied version. It must return
	// ErrVersionNotFound when the table has no rows.
	GetLatestVersion(ctx context.Context, db DBTxConn) (int64, error)

	// ListMigrations returns all versions, the newest first.
	ListMigrations(ctx context.Context, db DBTxConn) ([]*ListMigrationsResult, error)
}
```

`DBTxConn` is an interface with `ExecContext`, `QueryContext`, and `QueryRowContext`. goose gives
your store a `*sql.DB`, a `*sql.Tx`, or a `*sql.Conn`. Always use the value that you get, so that
your statements run in the transaction of the migration.

Rules for a store:

- goose calls `Insert` with version `0` after `CreateVersionTable`. Keep that row.
- Return `database.ErrVersionNotFound` where the interface says so. goose depends on that error
  to know that a version is not applied.
- `ListMigrations` returns the rows in the opposite order of their insertion.

## Example: record who applied each migration

This store is for SQLite. Its table has an `applied_by` column, which the store fills from an
environment variable.

```go title="historystore/store.go"
// Package historystore is a goose store for SQLite that records who applied each migration.
package historystore

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/pressly/goose/v3/database"
)

// Store keeps the applied versions in a table with an extra applied_by column.
type Store struct {
	table string
}

var _ database.Store = (*Store)(nil)

// New returns a store that uses the given table name.
func New(table string) *Store {
	return &Store{table: table}
}

func (s *Store) Tablename() string { return s.table }

func (s *Store) CreateVersionTable(ctx context.Context, db database.DBTxConn) error {
	q := fmt.Sprintf(`CREATE TABLE %s (
		id         INTEGER PRIMARY KEY AUTOINCREMENT,
		version    INTEGER NOT NULL UNIQUE,
		applied_at TEXT NOT NULL DEFAULT (datetime('now')),
		applied_by TEXT NOT NULL
	)`, s.table)
	_, err := db.ExecContext(ctx, q)
	return err
}

func (s *Store) Insert(ctx context.Context, db database.DBTxConn, req database.InsertRequest) error {
	q := fmt.Sprintf(`INSERT INTO %s (version, applied_by) VALUES (?, ?)`, s.table)
	_, err := db.ExecContext(ctx, q, req.Version, os.Getenv("USER_LABEL"))
	return err
}

func (s *Store) Delete(ctx context.Context, db database.DBTxConn, version int64) error {
	q := fmt.Sprintf(`DELETE FROM %s WHERE version = ?`, s.table)
	_, err := db.ExecContext(ctx, q, version)
	return err
}

func (s *Store) GetMigration(ctx context.Context, db database.DBTxConn, version int64) (*database.GetMigrationResult, error) {
	q := fmt.Sprintf(`SELECT applied_at FROM %s WHERE version = ?`, s.table)
	var appliedAt string
	if err := db.QueryRowContext(ctx, q, version).Scan(&appliedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("%w: %d", database.ErrVersionNotFound, version)
		}
		return nil, err
	}
	ts, err := time.Parse(time.DateTime, appliedAt)
	if err != nil {
		return nil, err
	}
	return &database.GetMigrationResult{Timestamp: ts, IsApplied: true}, nil
}

func (s *Store) GetLatestVersion(ctx context.Context, db database.DBTxConn) (int64, error) {
	q := fmt.Sprintf(`SELECT max(version) FROM %s`, s.table)
	var version sql.NullInt64
	if err := db.QueryRowContext(ctx, q).Scan(&version); err != nil {
		return -1, err
	}
	if !version.Valid {
		return -1, database.ErrVersionNotFound
	}
	return version.Int64, nil
}

func (s *Store) ListMigrations(ctx context.Context, db database.DBTxConn) ([]*database.ListMigrationsResult, error) {
	q := fmt.Sprintf(`SELECT version FROM %s ORDER BY id DESC`, s.table)
	rows, err := db.QueryContext(ctx, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*database.ListMigrationsResult
	for rows.Next() {
		var r database.ListMigrationsResult
		if err := rows.Scan(&r.Version); err != nil {
			return nil, err
		}
		r.IsApplied = true
		out = append(out, &r)
	}
	return out, rows.Err()
}
```

## Use the store

Give the store to the provider with `goose.WithStore`. The dialect must be
`goose.DialectCustom`:

```go title="main.go" {25,28}
package main

import (
	"context"
	"database/sql"
	"log"
	"os"

	"github.com/pressly/goose/v3"
	_ "modernc.org/sqlite"

	"example.com/store/historystore"
)

func main() {
	ctx := context.Background()

	db, err := sql.Open("sqlite", "app.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	provider, err := goose.NewProvider(
		goose.DialectCustom,
		db,
		os.DirFS("migrations"),
		goose.WithStore(historystore.New("schema_history")),
	)
	if err != nil {
		log.Fatal(err)
	}

	results, err := provider.Up(ctx)
	if err != nil {
		log.Fatal(err)
	}
	for _, r := range results {
		log.Println(r)
	}
}
```

```shell
go build -o myapp .
USER_LABEL=deploy-bot ./myapp
sqlite3 -header -column app.db "SELECT * FROM schema_history"
```

```text frame="terminal" title="Output"
2026/12/12 15:22:58 OK    up 00001_create_users.sql (501µs)
2026/12/12 15:22:58 OK    up 00002_add_email.sql (520.42µs)
id  version      applied_at       applied_by
--  -------  -------------------  ----------
 1        0  2026-12-12 14:22:58  deploy-bot
 2        1  2026-12-12 14:22:58  deploy-bot
 3        2  2026-12-12 14:22:58  deploy-bot
```

All provider methods work with the store: `Status`, `Down`, `UpTo`, and the others.

## Errors from wrong combinations

`NewProvider` checks the combination of dialect and store:

| Combination | Error |
| --- | --- |
| A store with a dialect that is not `DialectCustom` | `custom store must not be specified when using one of the default dialects, use DialectCustom instead` |
| `DialectCustom` with no store | `custom store must be supplied when using a custom dialect, make sure to pass WithStore option` |
| A store together with `WithTableName` | `WithTableName cannot be used with WithStore; set the table name directly on your custom store` |

## Check if the table exists

By default, goose finds out if the version table exists with a call to `GetMigration` for
version `0`. If your database has a quicker way, also implement
[`database.StoreExtender`](https://pkg.go.dev/github.com/pressly/goose/v3/database#StoreExtender):

```go
TableExists(ctx context.Context, db DBTxConn) (bool, error)
```

This interface can get more methods in future versions of goose.

## Related pages

- [Provider](/goose/reference/provider/) lists the provider methods and options.
- [More databases](/goose/databases/more/) lists the databases that goose supports.
