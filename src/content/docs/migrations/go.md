---
title: Go migrations
description: Write a goose migration as a Go function, register it, and run it from your own binary.
---

A Go migration is a Go function that goose calls with a database transaction. Use one when plain
SQL is not sufficient, for example to change data with application logic.

Use [SQL migrations](/goose/migrations/sql/) for schema changes. SQL files are easier to review,
and the `goose` command can run them directly.

## What is different from SQL migrations

A Go migration is compiled code. The `goose` command that you install cannot run it, because the
function is not in that binary:

```text frame="terminal" title="Output of goose up"
2026/12/12 14:59:02 OK   00001_create_users.sql (476.08µs)
2026/12/12 14:59:02 OK   00002_add_email.sql (524.17µs)
2026/12/12 14:59:02 goose run: ERROR migrations/00003_backfill_email.go: failed to run Go migration: Go functions must be registered and built into a custom binary (see https://github.com/pressly/goose/tree/master/examples/go-migrations)
```

To run Go migrations, compile them into your own program and call the goose library. This page
shows how.

## Create the file

```shell
goose -dir migrations create backfill_email go
```

```text frame="terminal" title="Output"
2026/12/12 15:04:33 Created new file: migrations/20261212140433_backfill_email.go
```

The file name has the same form as a SQL migration: a version number, an underscore, and a name.
goose writes this template:

```go title="migrations/20261212140433_backfill_email.go"
package migrations

import (
	"context"
	"database/sql"
	"github.com/pressly/goose/v3"
)

func init() {
	goose.AddMigrationContext(upBackfillEmail, downBackfillEmail)
}

func upBackfillEmail(ctx context.Context, tx *sql.Tx) error {
	// This code is executed when the migration is applied.
	return nil
}

func downBackfillEmail(ctx context.Context, tx *sql.Tx) error {
	// This code is executed when the migration is rolled back.
	return nil
}
```

The `init` function registers the two functions with goose. goose reads the version number from
the name of the file that calls `AddMigrationContext`, so keep the version in the file name.

## Write the functions

This migration gives each user without an email a placeholder address. The schema comes from two
SQL migrations in the same directory.

```go title="migrations/00003_backfill_email.go"
package migrations

import (
	"context"
	"database/sql"
	"strings"

	"github.com/pressly/goose/v3"
)

func init() {
	goose.AddMigrationContext(upBackfillEmail, downBackfillEmail)
}

// upBackfillEmail gives each user without an email a placeholder address.
func upBackfillEmail(ctx context.Context, tx *sql.Tx) error {
	rows, err := tx.QueryContext(ctx, `SELECT id, name FROM users WHERE email IS NULL`)
	if err != nil {
		return err
	}
	type user struct {
		id   int64
		name string
	}
	var users []user
	for rows.Next() {
		var u user
		if err := rows.Scan(&u.id, &u.name); err != nil {
			return err
		}
		users = append(users, u)
	}
	if err := rows.Close(); err != nil {
		return err
	}
	for _, u := range users {
		email := strings.ToLower(u.name) + "@example.com"
		if _, err := tx.ExecContext(ctx, `UPDATE users SET email = ? WHERE id = ?`, email, u.id); err != nil {
			return err
		}
	}
	return nil
}

func downBackfillEmail(ctx context.Context, tx *sql.Tx) error {
	_, err := tx.ExecContext(ctx, `UPDATE users SET email = NULL WHERE email LIKE '%@example.com'`)
	return err
}
```

Rules for the functions:

- Use the `tx` argument for all database work. goose commits the transaction when the function
  returns `nil`, and rolls it back when the function returns an error.
- Do not call `tx.Commit` or `tx.Rollback`. goose does that.
- Close the rows of a query before you run the next statement on the same transaction.

## Run the migrations from your program

Import the package that contains the migrations. A blank import is sufficient, because the `init`
functions do the registration:

```go title="main.go" {13-14}
package main

import (
	"context"
	"database/sql"
	"embed"
	"io/fs"
	"log"

	"github.com/pressly/goose/v3"
	_ "modernc.org/sqlite"

	// Register the Go migrations.
	_ "example.com/myapp/migrations"
)

//go:embed migrations/*.sql
var embedded embed.FS

func main() {
	ctx := context.Background()

	db, err := sql.Open("sqlite", "app.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	// The provider expects the migration files at the root of the file system.
	migrations, err := fs.Sub(embedded, "migrations")
	if err != nil {
		log.Fatal(err)
	}

	provider, err := goose.NewProvider(goose.DialectSQLite3, db, migrations)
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

	version, err := provider.GetDBVersion(ctx)
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("database version: %d", version)
}
```

```shell
go build -o myapp . && ./myapp
```

```text frame="terminal" title="Output"
2026/12/12 14:59:20 OK    up 00001_create_users.sql (1.51ms)
2026/12/12 14:59:20 OK    up 00002_add_email.sql (1.34ms)
2026/12/12 14:59:20 OK    up 00003_backfill_email.go (1ms)
2026/12/12 14:59:20 database version: 3
```

goose puts the SQL migrations and the Go migrations into one list and applies them in version
order. [Embedded in a Go binary](/goose/run/embed/) explains the rest of this program.

## Run a Go migration without a transaction

Some work cannot run in one transaction. Register such a migration with
`AddMigrationNoTxContext`. The functions then get the `*sql.DB` in place of a transaction:

```go title="migrations/00004_reindex.go"
package migrations

import (
	"context"
	"database/sql"

	"github.com/pressly/goose/v3"
)

func init() {
	goose.AddMigrationNoTxContext(upReindex, downReindex)
}

func upReindex(ctx context.Context, db *sql.DB) error {
	_, err := db.ExecContext(ctx, `VACUUM`)
	return err
}

func downReindex(ctx context.Context, db *sql.DB) error {
	return nil
}
```

Without a transaction, there is no rollback. Write the function so that a second run after a
failure is safe.

## Register without init functions

`AddMigrationContext` puts the migration into a global list. Each provider in the program reads
that list.

If you want no global state, give the migrations to the provider directly. Use
[`goose.NewGoMigration`](https://pkg.go.dev/github.com/pressly/goose/v3#NewGoMigration) with the
[`goose.WithGoMigrations`](https://pkg.go.dev/github.com/pressly/goose/v3#WithGoMigrations) option,
and turn the global list off with `goose.WithDisableGlobalRegistry(true)`. This is useful when one
program has two databases with different migrations.

## Related pages

- [Provider](/goose/reference/provider/) lists the provider methods and options.
- [SQL migrations](/goose/migrations/sql/) covers the SQL file format.
