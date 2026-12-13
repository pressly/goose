---
title: SQLite
description: Use goose with SQLite. The connection string and pragmas, in-memory databases, statements that need no transaction, and table rebuilds with foreign keys.
---

The `goose` binary has a SQLite driver in pure Go, [modernc.org/sqlite](https://pkg.go.dev/modernc.org/sqlite),
so it needs no cgo. The Windows arm64 build of goose is an exception: it has no SQLite driver.
This page covers the parts that are specific to SQLite.

## Connect

The driver name is `sqlite3`. The connection string is the path of the database file. goose
creates the file if it does not exist:

```shell
goose -dir migrations sqlite3 app.db up
```

```text frame="terminal" title="Output"
2026/12/12 15:29:54 OK   00001_create_users.sql (564.71µs)
2026/12/12 15:29:54 goose: successfully migrated database to version: 1
```

## Set pragmas in the connection string

SQLite keeps some settings for each connection, for example `foreign_keys` and `busy_timeout`.
SQLite does not check foreign keys by default. To set a pragma on each connection, add a
`_pragma` parameter to the path:

```shell
goose -dir migrations sqlite3 "app.db?_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)" up
```

With `foreign_keys(1)`, a migration that adds a post for a user that does not exist fails:

```text frame="terminal" title="Output"
2026/12/12 15:29:54 OK   00001_create_users.sql (544.42µs)
2026/12/12 15:29:54 goose run: ERROR 00002_seed_posts.sql: failed to run SQL migration: failed to execute SQL query "INSERT INTO posts (id, user_id) VALUES (1, 42);": constraint failed: FOREIGN KEY constraint failed (787)
```

`busy_timeout` is the time in milliseconds that SQLite waits for a lock. If your application
writes to the file while goose runs, goose fails immediately without it:

```text frame="terminal" title="Output of goose status"
2026/12/12 15:29:55 goose run: failed to ensure DB version: database is locked (5) (SQLITE_BUSY); database is locked (5) (SQLITE_BUSY)
```

With `busy_timeout(5000)`, goose waits for the lock for a maximum of 5 seconds.

## In-memory databases

The connection string `:memory:` gives a new, empty database. The database exists only while its
connection is open. Thus, each `goose` command starts with an empty database:

```shell
goose -dir migrations sqlite3 :memory: up
goose -dir migrations sqlite3 :memory: status
```

```text frame="terminal" title="Output"
2026/12/12 15:30:01 OK   00001_create_users.sql (186µs)
2026/12/12 15:30:01 goose: successfully migrated database to version: 1
2026/12/12 15:30:01     Applied At                  Migration
2026/12/12 15:30:01     =======================================
2026/12/12 15:30:01     Pending                  -- 00001_create_users.sql
```

In a Go program, each connection in the `*sql.DB` pool gets its own in-memory database. A
different connection does not see the tables that goose made. Call `db.SetMaxOpenConns(1)` to use
one connection for the full program.

:::caution
With one connection, a [Go migration](/goose/migrations/go/) without a transaction blocks forever.
goose holds the connection, and the migration waits for a second connection.
:::

## Statements that cannot run in a transaction

SQLite can roll back schema changes, so a failed migration leaves no changes. See
[One transaction for each migration](/goose/concepts/how-goose-works/#one-transaction-for-each-migration).

Some statements fail in a transaction, for example `VACUUM`:

```text frame="terminal" title="Output of goose up"
2026/12/12 15:30:01 goose run: ERROR 00002_vacuum.sql: failed to run SQL migration: failed to execute SQL query "VACUUM;": SQL logic error: cannot VACUUM from within a transaction (1)
```

`PRAGMA journal_mode = WAL` also fails, with
`cannot change into wal mode from within a transaction`. Put `-- +goose NO TRANSACTION` at the top
of such a migration. See
[Run a migration without a transaction](/goose/migrations/sql/#run-a-migration-without-a-transaction).

## Change a table that ALTER TABLE cannot change

The SQLite in the `goose` binary is version 3.54. Its `ALTER TABLE` can add, drop, and rename
columns, rename a table, add and drop `CHECK` constraints, and set or drop `NOT NULL`. It cannot
change the type or the default of a column, and it cannot add a `UNIQUE` or `PRIMARY KEY`
constraint:

```text frame="terminal" title="Output of goose up"
2026/12/12 15:30:01 goose run: ERROR 00002_users_age_integer.sql: failed to run SQL migration: failed to execute SQL query "ALTER TABLE users ALTER COLUMN age TYPE INTEGER;": SQL logic error: near "TYPE": syntax error (1)
```

For these changes, make a new table, copy the rows, drop the old table, and rename the new table.
goose runs the four statements in one transaction:

```sql title="migrations/00002_users_age_integer.sql"
-- +goose Up
CREATE TABLE users_new (
    id   INTEGER PRIMARY KEY,
    name TEXT NOT NULL,
    age  INTEGER
);
INSERT INTO users_new (id, name, age)
SELECT id, name, CAST(age AS INTEGER) FROM users;
DROP TABLE users;
ALTER TABLE users_new RENAME TO users;

-- +goose Down
CREATE TABLE users_old (
    id   INTEGER PRIMARY KEY,
    name TEXT NOT NULL,
    age  TEXT
);
INSERT INTO users_old (id, name, age) SELECT id, name, age FROM users;
DROP TABLE users;
ALTER TABLE users_old RENAME TO users;
```

`DROP TABLE` also drops the indexes and triggers of the table. Create them again in the same
migration.

### Rebuild a table when foreign keys are on

In this example, the table `posts` refers to `users` with `ON DELETE CASCADE`. When you turn on `foreign_keys` in
the connection string, `DROP TABLE users` deletes the rows of `posts`.

`PRAGMA foreign_keys = OFF` does not help in a normal migration. SQLite ignores this pragma in a
transaction. With the pragma at the top of the migration above, goose applies it without an
error, but the posts are gone:

```shell
goose -dir migrations sqlite3 "app.db?_pragma=foreign_keys(1)" up
sqlite3 app.db "SELECT count(*) FROM posts"
```

```text frame="terminal" title="Output"
2026/12/12 15:30:01 OK   00002_users_age_integer.sql (775.96µs)
2026/12/12 15:30:01 goose: successfully migrated database to version: 2
0
```

Without `ON DELETE CASCADE`, the same migration fails at `DROP TABLE users` with
`FOREIGN KEY constraint failed`.

To turn off foreign keys for the rebuild, turn off the goose transaction and use your own:

```sql title="migrations/00002_users_age_integer.sql"
-- +goose NO TRANSACTION

-- +goose Up
PRAGMA foreign_keys = OFF;
BEGIN;
CREATE TABLE users_new (
    id   INTEGER PRIMARY KEY,
    name TEXT NOT NULL,
    age  INTEGER
);
INSERT INTO users_new (id, name, age)
SELECT id, name, CAST(age AS INTEGER) FROM users;
DROP TABLE users;
ALTER TABLE users_new RENAME TO users;
COMMIT;
PRAGMA foreign_keys = ON;
```

The Down part has the same form. Run the same two commands again. Now the posts stay:

```text frame="terminal" title="Output"
2026/12/12 15:30:01 OK   00002_users_age_integer.sql (1.04ms)
2026/12/12 15:30:01 goose: successfully migrated database to version: 2
1
```

:::caution
goose records the migration after your `COMMIT`, in a separate step. If a statement fails, your
transaction stays open on that connection, with foreign keys off. The `goose` command exits, and
SQLite rolls back. In your own program, close the `*sql.DB` after a failed migration.
:::

## Use the library

With modernc.org/sqlite, the driver name is `sqlite`. Give the provider the SQLite dialect:

```go
import (
	"database/sql"

	"github.com/pressly/goose/v3"
	_ "modernc.org/sqlite"
)

db, err := sql.Open("sqlite", "app.db?_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)")
if err != nil {
	log.Fatal(err)
}

provider, err := goose.NewProvider(goose.DialectSQLite3, db, migrations)
```

With [mattn/go-sqlite3](https://github.com/mattn/go-sqlite3), the driver name is `sqlite3`. It
has its own parameters, for example `app.db?_foreign_keys=on&_busy_timeout=5000`. Use the same
`goose.DialectSQLite3`. This driver needs cgo. A program built with `CGO_ENABLED=0` fails at its
first query.

See [Embedded in a Go binary](/goose/run/embed/) for the full program.

## Related pages

- [More databases](/goose/databases/more/) covers Turso and libSQL, which use the SQLite dialect.
- [SQL migrations](/goose/migrations/sql/) covers the annotations on this page.
