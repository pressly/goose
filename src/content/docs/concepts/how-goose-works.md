---
title: How goose works
description: The model behind goose. Migration files, version numbers, the version table, and how goose finds the migrations to run.
---

goose has a small model. You keep a directory of migration files. goose keeps one table in your
database that records which files it applied. Each command compares the two.

## Migration files

A migration is one file. The file name starts with a version number, then an underscore, then a
name:

```text
migrations/
  00001_create_users.sql
  00002_add_email.sql
  00003_create_posts.sql
```

The version number sets the order. goose reads the number as an integer, so `00002` and `2` are the
same version. Two files cannot have the same version.

A migration is a [SQL file](/goose/migrations/sql/) or a [Go function](/goose/migrations/go/). You
can use both types in one directory.

Each migration has two directions:

- **Up** makes the change, for example `CREATE TABLE users`.
- **Down** reverses the change, for example `DROP TABLE users`.

## The version table

The first time goose connects to a database, it creates a table with the name `goose_db_version`.
goose adds one row for each migration that it applies. This is the table after `goose up` applied
the three files above:

```shell
sqlite3 app.db "SELECT * FROM goose_db_version"
```

```text frame="terminal" title="Output"
id  version_id  is_applied        tstamp
--  ----------  ----------  -------------------
 1           0           1  2026-12-12 14:02:42
 2           1           1  2026-12-12 14:02:42
 3           2           1  2026-12-12 14:02:42
 4           3           1  2026-12-12 14:02:42
```

The row with version `0` is a marker that goose adds when it creates the table. The other rows are
your migrations.

The version table is the only state that goose keeps. goose does not read your schema, and it does
not compare your tables with the migration files.

## How goose finds the migrations to run

`goose up` does three things:

1. It reads the versions from the file names in the migrations directory.
2. It reads the applied versions from the version table.
3. It applies each file that is not in the table, from the lowest version to the highest.

`goose status` shows the result of the same comparison and changes nothing:

```shell
goose status
```

```text frame="terminal" title="Output"
2026/12/12 15:02:42     Applied At                  Migration
2026/12/12 15:02:42     =======================================
2026/12/12 15:02:42     Sat Dec 12 14:02:42 2026 -- 00001_create_users.sql
2026/12/12 15:02:42     Pending                  -- 00002_add_email.sql
2026/12/12 15:02:42     Pending                  -- 00003_create_posts.sql
```

The database version is the version of the migration that goose applied last. Here it is `1`.

## Up and down

**Up** runs the Up part of a pending migration, then adds the row to the version table.

**Down** runs the Down part of the last applied migration, then removes the row. `goose down`
reverses one migration for each run. After a down, the migration is pending again.

:::caution
`goose down` runs only the SQL in the Down part. If a migration has no Down part, goose removes
the row but your schema stays the same. Then the next `goose up` fails, because the table is
already there. Write a Down part for each migration that you want to reverse.
:::

## One transaction for each migration

goose runs each migration in its own transaction. The statements of the migration and the row in
the version table are committed together.

If a statement fails, goose rolls back the transaction and stops. This migration has an error in
its second statement:

```sql title="migrations/00001_two_steps.sql"
-- +goose Up
CREATE TABLE a (id INTEGER PRIMARY KEY);
CREATE TABLE a (id INTEGER PRIMARY KEY);

-- +goose Down
DROP TABLE a;
```

```shell
goose up
```

```text frame="terminal" title="Output"
2026/12/12 15:02:42 goose run: ERROR 00001_two_steps.sql: failed to run SQL migration: failed to execute SQL query "CREATE TABLE a (id INTEGER PRIMARY KEY);": SQL logic error: table a already exists (1)
```

The first statement did not stay. The database has no table `a`, and the migration is pending:

```text frame="terminal" title="Output of goose status"
2026/12/12 15:02:42     Applied At                  Migration
2026/12/12 15:02:42     =======================================
2026/12/12 15:02:42     Pending                  -- 00001_two_steps.sql
```

Correct the file, then run `goose up` again.

:::note
A full rollback needs a database that can roll back schema changes. Postgres and SQLite can. MySQL
commits each schema statement immediately, so a failed migration can leave a part of its changes.
:::

Some statements cannot run in a transaction. For those, turn the transaction off for one migration.
See [Transactions](/goose/concepts/transactions/).

## Applied migrations do not change

goose identifies a migration by its version number only. goose does not store the content of the
file. If you edit a file after goose applied it, goose does not run the file again.

When a migration is applied in a shared database, do not edit the file. Write a new migration that
makes the correction.

## Version numbers

goose can create two types of version number:

| Type | Example | Command |
| --- | --- | --- |
| Timestamp | `20261212140321_add_email.sql` | `goose create add_email sql` |
| Sequential | `00002_add_email.sql` | `goose -s create add_email sql` |

A timestamp is the UTC time when you create the file. Two people who work on different branches
almost never get the same timestamp, so their files do not conflict.

Sequential numbers are easy to read, and they make the order clear. But two branches can both
create version `00004`.

You can use the two types together. Use timestamps during development, then run `goose fix` before
a release. `goose fix` renames timestamp files to the next sequential numbers and keeps their
order:

```shell
goose fix
```

```text frame="terminal" title="Output"
2026/12/12 15:03:22 RENAMED 20261212140321_add_email.sql => 00002_add_email.sql
2026/12/12 15:03:22 RENAMED 20261212140322_backfill_email.go => 00003_backfill_email.go
```

Run `goose fix` only on files that are not applied in a shared database. A renamed file has a new
version, so goose sees it as a new migration. [Versioning](/goose/concepts/versioning/) has the
full rules.

## Migrations that arrive out of order

Sometimes a new file has a lower version than the database version. This occurs when a branch with
an older timestamp merges after a newer migration is applied. goose calls this a missing
migration.

In this example, versions 1 and 3 are applied, and then `00002_add_email.sql` arrives. By default,
goose stops:

```shell
goose up
```

```text frame="terminal" title="Output"
2026/12/12 15:03:21 goose run: error: found 1 missing migrations before current version 3:
	version 2: migrations/00002_add_email.sql
```

This default is strict on purpose. It tells you that the migration order in this database is
different from the order in the files.

To apply missing migrations, use the `-allow-missing` flag:

```shell
goose -allow-missing up
```

```text frame="terminal" title="Output"
2026/12/12 15:03:21 OK   00002_add_email.sql (576.33µs)
2026/12/12 15:03:21 goose: successfully migrated database to version: 2
```

goose applies the missing migrations first, then the new migrations. With the library, use the
`goose.WithAllowOutofOrder(true)` option. See
[Out-of-order migrations](/goose/concepts/out-of-order/) for when to allow this.

## The same model in the CLI and the library

The `goose` command and the Go library use the same files and the same version table. You can
create and test migrations with the CLI, then apply them from your application at startup.

- [Commands](/goose/reference/commands/) lists each CLI command.
- [Embedded in a Go binary](/goose/run/embed/) shows how to run migrations from your application.
