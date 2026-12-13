---
title: Seed data
description: Load development and test data with migrations that goose does not record, with the -no-versioning flag or goose.WithDisableVersioning.
---

Seed data is data that you load into a development or test database, for example a few users and
posts. This page shows how to keep seed data in migration files that goose runs without the
version table.

## Keep seed files in a separate directory

Keep your schema migrations and your seed files in two directories:

```text
migrations/
  00001_create_users.sql
  00002_create_posts.sql
seed/
  00001_users.sql
  00002_posts.sql
```

A seed file has the same format as a [SQL migration](/goose/migrations/sql/). The version in the
file name sets the order in which goose runs the files. The Down part removes the data:

```sql title="seed/00001_users.sql"
-- +goose Up
INSERT INTO users (id, name) VALUES
    (1, 'alice'),
    (2, 'bob');

-- +goose Down
DELETE FROM users WHERE id IN (1, 2);
```

## Apply the seed data

Apply the schema migrations as usual. Then run the seed files with the `-no-versioning` flag:

```shell
export GOOSE_DRIVER=sqlite3
export GOOSE_DBSTRING=app.db

goose -dir migrations up
goose -dir seed -no-versioning up
```

```text frame="terminal" title="Output"
2026/12/12 15:23:53 OK   00001_create_users.sql (465.58µs)
2026/12/12 15:23:53 OK   00002_create_posts.sql (435.71µs)
2026/12/12 15:23:53 goose: successfully migrated database to version: 2
2026/12/12 15:23:53 OK   00001_users.sql (882.04µs)
2026/12/12 15:23:53 OK   00002_posts.sql (378.21µs)
2026/12/12 15:23:53 goose: up to current file version: 2
```

With `-no-versioning`, goose does not read or write the version table. The table keeps only the
rows of the schema migrations. goose also does not create the version table for a
`-no-versioning` run, so you can seed a database that goose did not make.

## Write a seed file that you can run again

goose does not record the seed files, so each `up` runs all of them again. The file above fails
on the second run:

```text frame="terminal" title="Output of goose -dir seed -no-versioning up"
2026/12/12 15:23:53 goose run: ERROR 00001_users.sql: failed to run SQL migration: failed to execute SQL query "INSERT INTO users (id, name) VALUES\n    (1, 'alice'),\n    (2, 'bob');": constraint failed: UNIQUE constraint failed: users.id (1555)
```

Give each row a fixed primary key, and update the row when it exists. In SQLite and Postgres, use
`ON CONFLICT`:

```sql title="seed/00001_users.sql" {5}
-- +goose Up
INSERT INTO users (id, name) VALUES
    (1, 'alice'),
    (2, 'bob')
ON CONFLICT (id) DO UPDATE SET name = excluded.name;

-- +goose Down
DELETE FROM users WHERE id IN (1, 2);
```

Change `seed/00002_posts.sql` in the same way. Now you can run the seed files many times. A
change in a seed file goes into the database on the next run:

```shell
goose -dir seed -no-versioning up
goose -dir seed -no-versioning up
```

```text frame="terminal" title="Output"
2026/12/12 15:24:06 OK   00001_users.sql (775.96µs)
2026/12/12 15:24:06 OK   00002_posts.sql (99.5µs)
2026/12/12 15:24:06 goose: up to current file version: 2
2026/12/12 15:24:06 OK   00001_users.sql (559.25µs)
2026/12/12 15:24:06 OK   00002_posts.sql (68.54µs)
2026/12/12 15:24:06 goose: up to current file version: 2
```

In the Down part, delete only the rows that the Up part adds. Then a down does not remove data
that a developer or a test added.

## Commands with -no-versioning

goose has no record of the seed files. Each command works on the files in the directory only:

| Command | What it does with `-no-versioning` |
| --- | --- |
| `up` | Runs the Up part of each file, from the lowest version to the highest. |
| `up-to VERSION` | Runs the Up part of each file up to and including `VERSION`. |
| `down` | Runs the Down part of the file with the highest version. |
| `down-to VERSION` | Runs the Down part of each file above `VERSION`, from the highest version to the lowest. |
| `redo` | Runs the Down part, then the Up part, of the file with the highest version. |
| `reset` | Runs the Down part of each file, from the highest version to the lowest. |
| `status` | Lists the files with the text `no versioning`. It does not connect to the database. |
| `version` | Prints the highest version in the directory. |

`down` always uses the last file. A second `down` runs the same Down part again:

```shell
goose -dir seed -no-versioning down
goose -dir seed -no-versioning down
```

```text frame="terminal" title="Output"
2026/12/12 15:24:06 OK   00002_posts.sql (1.05ms)
2026/12/12 15:24:06 goose: down to current file version: 1
2026/12/12 15:24:06 OK   00002_posts.sql (402.71µs)
2026/12/12 15:24:06 goose: down to current file version: 1
```

To remove all seed data, use `reset`:

```shell
goose -dir seed -no-versioning reset
```

```text frame="terminal" title="Output"
2026/12/12 15:24:06 OK   00002_posts.sql (919.21µs)
2026/12/12 15:24:06 OK   00001_users.sql (414.63µs)
2026/12/12 15:24:06 goose: down to current file version: 0
```

## Seed from Go

In the library, use the `goose.WithDisableVersioning(true)` option. This program runs the files
in the `seed` directory:

```go title="main.go"
package main

import (
	"context"
	"database/sql"
	"log"
	"os"

	"github.com/pressly/goose/v3"
	_ "modernc.org/sqlite"
)

func main() {
	ctx := context.Background()

	db, err := sql.Open("sqlite", "app.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	provider, err := goose.NewProvider(goose.DialectSQLite3, db, os.DirFS("seed"),
		goose.WithDisableVersioning(true),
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
go run .
```

```text frame="terminal" title="Output"
2026/12/12 15:27:18 OK    up 00001_users.sql (938.29µs)
2026/12/12 15:27:18 OK    up 00002_posts.sql (446.67µs)
```

`Up` runs all files on each call. `Down` runs the Down part of the last file. `DownTo` runs the
Down part of each file from the lowest version to the highest, and it ignores the version that
you give. `GetDBVersion` returns an error, because there is no version table.

## Use a versioned migration for data that each database needs

Seed files are for development and test databases. Some data must be in each database, also in
production. Examples are roles, countries, and feature flags. Put that data in a normal migration
in your `migrations` directory. goose then applies it once, records it, and applies it in the
correct order with your schema changes.

## Related pages

- [SQL migrations](/goose/migrations/sql/) explains the file format.
- [Commands](/goose/reference/commands/#run-migrations-without-versions) lists the
  `-no-versioning` flag.
- [Testing](/goose/run/testing/) shows how to prepare a database for tests.
