---
title: Commands
description: Look up goose CLI commands, flags, and database drivers.
---

```text
goose [flags] DRIVER DBSTRING COMMAND
```

- `DRIVER` is the database type, for example `postgres` or `sqlite3`. See [Drivers](#drivers).
- `DBSTRING` is the connection string for that database.
- The examples put [flags](#flags) before the driver or command.

The database examples use three migration files and these
[environment variables](/goose/reference/environment-variables/).

```shell
export GOOSE_DRIVER=sqlite3
export GOOSE_DBSTRING=app.db
export GOOSE_MIGRATION_DIR=migrations

goose status
```

## Summary

| Command | Function |
| --- | --- |
| [`up`](#up) | Apply all pending migrations. |
| [`up-by-one`](#up-by-one) | Apply the next pending migration. |
| [`up-to VERSION`](#up-to) | Apply pending migrations up to a version. |
| [`down`](#down) | Reverse the last applied migration. |
| [`down-to VERSION`](#down-to) | Reverse migrations down to a version. |
| [`redo`](#redo) | Reverse the last migration, then apply it again. |
| [`reset`](#reset) | Reverse all migrations. |
| [`status`](#status) | Show which migrations are applied and which are pending. |
| [`version`](#version) | Print the database version. |
| [`init`](#init) | Create a directory and a starter SQL migration. |
| [`create NAME [sql\|go]`](#create) | Create a migration file. |
| [`fix`](#fix) | Rename timestamp versions to sequential versions. |
| [`validate`](#validate) | Check the migration files without a database. |
| [`env`](#env) | Print the goose environment variables. |
| [`docs`](#docs) | List, read, or search the offline documentation. |
| [`skill`](#skill) | Print or install the migration skill for coding agents. |

The exit code is `0` when a command succeeds and `1` when it fails.

## Apply migrations

### up

Apply all pending migrations, from the lowest version to the highest.

```shell
goose up
```

```text frame="terminal" title="Output"
2026/12/12 15:02:42 OK   00002_add_email.sql (709.67µs)
2026/12/12 15:02:42 OK   00003_create_posts.sql (513.67µs)
2026/12/12 15:02:42 goose: successfully migrated database to version: 3
```

When there are no pending migrations, the command changes nothing and succeeds:

```text frame="terminal" title="Output"
2026/12/12 15:02:42 goose: no migrations to run. current version: 3
```

If a migration fails, goose stops. The migrations that it applied before the failure stay
applied.

### up-by-one

Apply only the next pending migration.

```shell
goose up-by-one
```

```text frame="terminal" title="Output"
2026/12/12 15:02:42 OK   00001_create_users.sql (624.75µs)
```

### up-to

Apply pending migrations up to and including `VERSION`.

```shell
goose up-to 2
```

```text frame="terminal" title="Output"
2026/12/12 15:02:42 OK   00002_add_email.sql (577.25µs)
2026/12/12 15:02:42 goose: successfully migrated database to version: 2
```

## Reverse migrations

### down

Reverse the last applied migration. One run reverses one migration.

```shell
goose down
```

```text frame="terminal" title="Output"
2026/12/12 15:02:42 OK   00003_create_posts.sql (799.33µs)
```

### down-to

Reverse migrations until the database is at `VERSION`. The migration with that version stays
applied. `goose down-to 0` reverses all migrations.

```shell
goose down-to 1
```

```text frame="terminal" title="Output"
2026/12/12 15:02:42 OK   00002_add_email.sql (701.38µs)
2026/12/12 15:02:42 goose: no migrations to run. current version: 1
```

### redo

Reverse the last applied migration, then apply it again. Use this command to test the Down part of
a new migration.

```shell
goose redo
```

```text frame="terminal" title="Output"
2026/12/12 15:02:42 OK   00002_add_email.sql (622.33µs)
2026/12/12 15:02:42 OK   00002_add_email.sql (497.75µs)
```

### reset

Reverse all applied migrations, from the highest version to the lowest.

```shell
goose reset
```

```text frame="terminal" title="Output"
2026/12/12 15:02:42 OK   00003_create_posts.sql (560.75µs)
2026/12/12 15:02:42 OK   00002_add_email.sql (533.25µs)
2026/12/12 15:02:42 OK   00001_create_users.sql (380.13µs)
```

:::danger
`down`, `down-to`, `redo`, and `reset` run the Down part of your migrations. A Down part usually
drops tables and columns, and the data in them is lost. goose does not ask for confirmation.
:::

## Inspect

### status

Show each migration file and the time when goose applied it. `Pending` means that the migration
is not applied.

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

### version

Print the database version. This is the version of the migration that goose applied last. The
version of a new database is `0`.

```shell
goose version
```

```text frame="terminal" title="Output"
2026/12/12 15:02:42 goose: version 3
```

To print the version of the goose program itself, use `goose -version`.

## Work with migration files

These commands do not connect to the database. They need no driver and no connection string.

### init

Run `goose init` in a new project. It creates `migrations` and a timestamped SQL file.
Use `-dir` to specify another directory. The directory must not already exist.

### create

Create a migration file from a template. The type is `sql` or `go`.

```shell
goose -dir migrations create add_email sql
```

```text frame="terminal" title="Output"
2026/12/12 15:03:21 Created new file: migrations/20261212140321_add_email.sql
```

The version is the current UTC time. With the `-s` flag, the version is the next sequential
number:

```shell
goose -dir migrations -s create add_email sql
```

```text frame="terminal" title="Output"
2026/12/12 15:02:42 Created new file: migrations/00002_add_email.sql
```

The directory must exist. goose does not create it.

### fix

Rename the files that have a timestamp version. Each file gets the next sequential number, and
the order stays the same.

```shell
goose -dir migrations fix
```

```text frame="terminal" title="Output"
2026/12/12 15:03:22 RENAMED 20261212140321_add_email.sql => 00002_add_email.sql
2026/12/12 15:03:22 RENAMED 20261212140322_backfill_email.go => 00003_backfill_email.go
```

See [Versioning](/goose/concepts/versioning/) for when to use this command.

### validate

Read each migration file and report the files that goose cannot parse.

```shell
goose -dir migrations validate
```

When all files are correct, the command prints nothing. When a file has an error, the command
prints the error and the exit code is `1`:

```text frame="terminal" title="Output"
2026/12/12 15:02:44 goose validate: failed to parse file "migrations/00002_b.sql": failed to parse migration: unexpected state 0 on line "CREATE TABLE b (id INTEGER);", see https://github.com/pressly/goose#sql-migrations
```

### env

Print the goose environment variables and their values.

```shell
goose env
```

```text frame="terminal" title="Output"
GOOSE_DRIVER="sqlite3"
GOOSE_DBSTRING="app.db"
GOOSE_MIGRATION_DIR="migrations"
GOOSE_TABLE=""
NO_COLOR="false"
```

## Offline help

These commands use the files in the installed binary. They skip the environment file and need no network or database connection.
Run `goose -h` to check whether your binary includes them.

### docs

Run `goose docs` to list topics. Use the topic name from the first column to read a page in Markdown.

```shell
goose docs
goose docs migrations/sql
```

Search for a phrase across all pages. The search ignores case and prints the first matching line from each page.

```shell
goose docs search "concurrent index"
```

Use `goose docs -all` to print every page. An unknown topic or a search with no matches returns exit code `1`.

### skill

Run `goose skill` to print the migration skill in Markdown. This command writes no files.

To install the skill, run this command from the project root.

```shell
goose skill install
```

Goose creates `.agents/skills/goose-migrations/SKILL.md` under the current directory.
If the file exists, the command exits with code `1` and leaves the file unchanged.
See [AI agents and LLMs](/goose/guides/ai-agents/) for setup and updates.

## Flags

The CLI accepts flags before or after the command.

| Flag | Function |
| --- | --- |
| `-dir string` | The migration directory. The default is `migrations` for `init` and the current directory for other commands. |
| `-table string` | The name of the version table. The default is `goose_db_version`. |
| `-s` | `init` and `create` use sequential numbers. |
| `-allow-missing` | Apply [migrations that arrive out of order](/goose/concepts/out-of-order/). |
| `-no-versioning` | Run the migrations in file order and do not use the version table. |
| `-timeout duration` | The maximum time for the queries to run, for example `1h13m`. |
| `-env string` | Load environment variables from this file. The default is `.env`. Use `-env none` to load no file. |
| `-v` | Print each statement and the steps of the parser. |
| `-no-color` | Print without color. |
| `-certfile string` | The path to the root CA certificates in PEM format. MySQL only. |
| `-ssl-cert string` | The path to the SSL certificate in PEM format. MySQL only. |
| `-ssl-key string` | The path to the SSL key in PEM format. MySQL only. |
| `-version` | Print the version of goose. |
| `-h` | Print the help text. |
| `-all` | Print all offline pages with `goose docs`. |

### Run migrations without versions

With `-no-versioning`, goose does not read or write the version table. `up` runs each file in the
directory on each run, and `reset` runs each Down part. Use it for
[seed data](/goose/migrations/seed-data/) that you keep in a separate directory:

```shell
goose -no-versioning -dir seed up
```

```text frame="terminal" title="Output"
2026/12/12 15:02:44 OK   00001_seed.sql (870.75µs)
2026/12/12 15:02:44 goose: up to current file version: 1
```

## Drivers

| Driver | Database | Go package in the goose binary |
| --- | --- | --- |
| `postgres` | PostgreSQL | `github.com/jackc/pgx/v5/stdlib` |
| `redshift` | Amazon Redshift | `github.com/jackc/pgx/v5/stdlib` |
| `mysql` | MySQL and MariaDB | `github.com/go-sql-driver/mysql` |
| `tidb` | TiDB | `github.com/go-sql-driver/mysql` |
| `starrocks` | StarRocks | `github.com/go-sql-driver/mysql` |
| `sqlite3` | SQLite | `modernc.org/sqlite` |
| `mssql` | Microsoft SQL Server | `github.com/microsoft/go-mssqldb` |
| `azuresql` | Azure SQL | `github.com/microsoft/go-mssqldb/azuread` |
| `clickhouse` | ClickHouse | `github.com/ClickHouse/clickhouse-go/v2` |
| `turso` | Turso | `github.com/tursodatabase/libsql-client-go/libsql` |
| `ydb` | YDB | `github.com/ydb-platform/ydb-go-sdk/v3` |
| `vertica` | Vertica. Deprecated. | `github.com/vertica/vertica-sql-go` |
| `spanner` | Google Cloud Spanner | Not in the binary. |

Run `goose -h` for example connection strings.
See [All databases and drivers](/goose/databases/more/) for Go dialects.

For the `mysql` driver, goose adds `parseTime=true` to the connection string. For `tidb` and
`starrocks`, add `parseTime=true` yourself.

:::note
goose has a Spanner dialect, but the `goose` binary has no Spanner driver. For Spanner, use the
[library](/goose/reference/provider/) with `goose.DialectSpanner` and your own driver.
:::

## Related pages

- [Build a smaller binary](/goose/installation/#build-a-smaller-binary)
- [CLI environment variables](/goose/reference/environment-variables/)
- [SQL file annotations](/goose/reference/annotations/)
