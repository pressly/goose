---
title: More databases
description: All databases that goose supports, with the driver name, the Go dialect, and the Go driver for each. Notes for Redshift, TiDB, StarRocks, YDB, Turso, Vertica, Spanner, and Aurora DSQL.
---

goose supports more databases than the ones with their own page. This page lists all of them and
gives the facts that goose has for each one.

## All dialects

A dialect tells goose the SQL for its version table. The `goose` command selects the dialect from
the driver name. In a Go program, you give the dialect to `goose.NewProvider`.

| Database | Driver name | Go dialect | Go driver in the `goose` binary | Integration tests |
| --- | --- | --- | --- | --- |
| [Postgres](/goose/databases/postgres/) | `postgres` | `DialectPostgres` | `github.com/jackc/pgx/v5/stdlib` | Yes |
| [MySQL, MariaDB](/goose/databases/mysql/) | `mysql` | `DialectMySQL` | `github.com/go-sql-driver/mysql` | Yes, MariaDB |
| [SQLite](/goose/databases/sqlite/) | `sqlite3` | `DialectSQLite3` | `modernc.org/sqlite` | No |
| [ClickHouse](/goose/databases/clickhouse/) | `clickhouse` | `DialectClickHouse` | `github.com/ClickHouse/clickhouse-go/v2` | Yes |
| [SQL Server](/goose/databases/sql-server/) | `mssql` | `DialectMSSQL` | `github.com/microsoft/go-mssqldb` | No |
| Azure SQL | `azuresql` | `DialectMSSQL` | `github.com/microsoft/go-mssqldb/azuread` | No |
| Redshift | `redshift` | `DialectRedshift` | `github.com/jackc/pgx/v5/stdlib` | No |
| TiDB | `tidb` | `DialectTiDB` | `github.com/go-sql-driver/mysql` | No |
| StarRocks | `starrocks` | `DialectStarrocks` | `github.com/go-sql-driver/mysql` | Yes |
| YDB | `ydb` | `DialectYdB` | `github.com/ydb-platform/ydb-go-sdk/v3` | Yes |
| Turso, libSQL | `turso` | `DialectTurso` | `github.com/tursodatabase/libsql-client-go/libsql` | Yes |
| Vertica | `vertica` | `DialectVertica` | `github.com/vertica/vertica-sql-go` | No |
| Spanner | None | `DialectSpanner` | None | Yes |
| Aurora DSQL | None | `DialectAuroraDSQL` | None | No |

The last column shows if the goose repository runs migrations against a real database of that
type in its integration tests. The tests for MySQL use MariaDB 11. The unit tests of goose use
SQLite.

## Redshift

The driver name `redshift` uses the pgx driver, so the connection string has the Postgres format.
The example from `goose -h`:

```shell
goose redshift "postgres://user:password@qwerty.us-east-1.redshift.amazonaws.com:5439/db" status
```

The version table uses `identity(1, 1)` for its `id` column and `sysdate` for the time.

## TiDB

The driver name `tidb` uses the MySQL driver and its connection string format. The example from
`goose -h`:

```shell
goose tidb "user:password@/dbname?parseTime=true" status
```

Keep `parseTime=true`. The `goose` command adds this parameter only for the driver name `mysql`.
The TLS flags `-certfile`, `-ssl-cert`, and `-ssl-key` also apply only to `mysql`.

## StarRocks

The driver name `starrocks` uses the MySQL driver. `goose -h` has no example. Use the MySQL
connection string format, and add `parseTime=true` yourself, as for TiDB.

The version table uses `PRIMARY KEY (id)`, `DISTRIBUTED BY HASH (id)`, and
`ORDER BY (id,version_id)`. The integration test for StarRocks uses the provider with
`goose.WithIsolateDDL(true)`. See [Aurora DSQL](#aurora-dsql) for this option.

## YDB

The driver name `ydb` uses the YDB Go SDK. The `goose` binary also includes
`github.com/ydb-platform/ydb-go-sdk-auth-environ`, which reads the credentials from environment
variables. The example from `goose -h`:

```shell
goose ydb "grpcs://localhost:2135/local?go_query_mode=scripting&go_fake_tx=scripting&go_query_bind=declare,numeric" status
```

The integration test sets the same options in Go: the scripting query mode, a fake transaction in
the scripting mode, automatic declarations, and numeric arguments.

## Turso

The driver name `turso` uses the libSQL client. The Turso dialect uses the same SQL as the SQLite
dialect. The example from `goose -h`:

```shell
goose turso "libsql://dbname.turso.io?authToken=token" status
```

The integration test runs against a `libsql-server` container with an `http://` URL.

## Vertica

Vertica support is deprecated, and a future release removes it. The `goose` command accepts the
driver name `vertica`, but `goose -h` does not list it and has no example. The connection string
has the format of [vertica-sql-go](https://github.com/vertica/vertica-sql-go).

## Spanner

goose has a Spanner dialect, but the `goose` binary has no Spanner driver. `goose -h` lists
`spanner`, but the command fails:

```shell
goose spanner "projects/project/instances/instance/databases/database" status
```

```text frame="terminal" title="Output"
2026/12/12 15:33:53 -dbstring="projects/project/instances/instance/databases/database": sql: unknown driver "spanner" (forgotten import?)
```

Use the library with a Spanner driver, for example `github.com/googleapis/go-sql-spanner`. Its
driver name is `spanner`. The integration test uses this driver and `goose.WithIsolateDDL(true)`:

```go
db, err := sql.Open("spanner", "projects/my-project/instances/my-instance/databases/my-db")
if err != nil {
	log.Fatal(err)
}

provider, err := goose.NewProvider(goose.DialectSpanner, db, migrations, goose.WithIsolateDDL(true))
```

[Issue 1204](https://github.com/pressly/goose/issues/1204) tracks a Spanner driver in the binary.

## Aurora DSQL

The Aurora DSQL dialect is available only in the library. The `goose` command does not know it.

The option `goose.WithIsolateDDL(true)` is for databases such as Aurora DSQL that do not permit
schema changes and data changes in one transaction. With this option:

- goose runs each migration without a transaction, also when the file does not have
  `-- +goose NO TRANSACTION`.
- goose records the migration in the version table in a separate statement.
- goose creates the version table and adds its first row in separate statements.

```go
provider, err := goose.NewProvider(goose.DialectAuroraDSQL, db, migrations, goose.WithIsolateDDL(true))
```

Without a transaction, a migration that fails at its second statement keeps the first statement.
Keep one statement in each migration.

The dialect uses Postgres SQL, for example `$1` placeholders and the `pg_tables` catalog. The
version table has no identity column. goose calculates the next `id` with `MAX(id) + 1`.

## Use a database that goose does not know

If your database is not in the table, write your own store for the version table. Give the
provider `goose.DialectCustom` and your store with `goose.WithStore`. See
[Custom store](/goose/reference/custom-store/).

## Related pages

- [Commands](/goose/reference/commands/) lists the flags of the `goose` command.
- [Provider](/goose/reference/provider/) lists the provider options.
