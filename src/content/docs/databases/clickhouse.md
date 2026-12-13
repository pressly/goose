---
title: ClickHouse
description: Use goose with ClickHouse. Connection strings, the version table, failed migrations without a rollback, Down migrations, and clusters.
---

goose works with ClickHouse through the
[clickhouse-go](https://github.com/ClickHouse/clickhouse-go) v2 driver. This page covers the parts
that are specific to ClickHouse.

## Connect

The driver name is `clickhouse`. Give the native protocol port, which is 9000 by default:

```shell
goose -dir migrations clickhouse "clickhouse://app:secret@localhost:9000/app" status
```

```text frame="terminal" title="Output"
2026/12/12 15:31:41     Applied At                  Migration
2026/12/12 15:31:41     =======================================
2026/12/12 15:31:41     Pending                  -- 00001_create_events.sql
2026/12/12 15:31:41     Pending                  -- 00002_add_columns.sql
```

The driver also accepts these forms:

- `tcp://localhost:9000?username=app&password=secret&database=app` uses the native protocol, with
  the user and the database as parameters.
- `http://app:secret@localhost:8123/app` uses the HTTP interface, which is on port 8123 by
  default.

For ClickHouse Cloud, `goose -h` shows a connection string with TLS:

```shell
goose clickhouse "clickhouse://user:password@qwerty.clickhouse.cloud:9440/dbname?secure=true&skip_verify=false" status
```

## The version table

goose creates this table on the first run:

```sql
CREATE TABLE IF NOT EXISTS goose_db_version (
    version_id Int64,
    is_applied UInt8,
    date Date default now(),
    tstamp DateTime default now()
)
ENGINE = MergeTree()
ORDER BY (version_id)
```

The table has no `id` column and no unique key. goose adds one row when it applies a migration.

To reverse a migration, goose removes its row with
`ALTER TABLE ... DELETE ... SETTINGS mutations_sync = 2`. In ClickHouse, this is a mutation, not a
normal delete. goose waits until the mutation is complete.

## A failed migration keeps its changes

goose starts a transaction for each migration, as for other databases. But ClickHouse has no
transactions of this type, and the driver runs each statement immediately. If a statement fails,
the statements before it stay.

This migration has an error in its second statement. The correct type name is `UInt64`:

```sql title="migrations/00002_add_columns.sql"
-- +goose Up
ALTER TABLE events ADD COLUMN source String;
ALTER TABLE events ADD COLUMN amount Uint64;

-- +goose Down
ALTER TABLE events DROP COLUMN amount;
ALTER TABLE events DROP COLUMN source;
```

```shell
goose -dir migrations clickhouse "clickhouse://app:secret@localhost:9000/app" up
```

```text frame="terminal" title="Output"
2026/12/12 15:31:41 OK   00001_create_events.sql (5.95ms)
2026/12/12 15:31:41 goose run: ERROR 00002_add_columns.sql: failed to run SQL migration: failed to execute SQL query "ALTER TABLE events ADD COLUMN amount Uint64;": code: 50, message: Unknown data type family: Uint64. Maybe you meant: ['UInt64','Int64']
```

goose did not record the migration, so it is pending. But the column `source` stays. After you
correct the type name, the next `goose up` fails at the first statement:

```text frame="terminal" title="Output"
2026/12/12 15:32:16 goose run: ERROR 00002_add_columns.sql: failed to run SQL migration: failed to execute SQL query "ALTER TABLE events ADD COLUMN source String;": code: 15, message: Cannot add column `source`: column with this name already exists
```

Rows from an `INSERT` also stay when a later statement fails. The annotation
`-- +goose NO TRANSACTION` gives the same result.

To recover, write each statement so that it can run again. `IF NOT EXISTS` and `IF EXISTS` do
this for columns and tables:

```sql title="migrations/00002_add_columns.sql"
-- +goose Up
ALTER TABLE events ADD COLUMN IF NOT EXISTS source String;
ALTER TABLE events ADD COLUMN IF NOT EXISTS amount UInt64;

-- +goose Down
ALTER TABLE events DROP COLUMN IF EXISTS amount;
ALTER TABLE events DROP COLUMN IF EXISTS source;
```

```text frame="terminal" title="Output of goose up"
2026/12/12 15:31:41 OK   00002_add_columns.sql (6.38ms)
2026/12/12 15:31:41 goose: successfully migrated database to version: 2
```

## Down migrations

`goose down` runs the Down part, then removes the row from the version table:

```shell
goose -dir migrations clickhouse "clickhouse://app:secret@localhost:9000/app" down
```

```text frame="terminal" title="Output"
2026/12/12 15:31:41 OK   00002_add_columns.sql (16.86ms)
```

The same rule applies to the Down part. If its second statement fails, the first statement stays,
and the migration stays applied. Use `IF EXISTS`, so that you can run the Down part again.

## Clusters

goose has no option for a ClickHouse cluster. It does not add `ON CLUSTER` to its statements, and
it creates the version table with the `MergeTree` engine on the server that you connect to.
Whether the rows of the version table replicate to other servers depends on your deployment.

The goose repository has a
[document about ClickHouse](https://github.com/pressly/goose/blob/main/doc/dialect-clickhouse.md)
with the limits on clusters and ClickHouse Cloud, and with workarounds. To create the version
table with a different engine, write a [custom store](/goose/reference/custom-store/).

## Rules for ClickHouse migrations

- **Make each statement safe to run again.** Use `IF NOT EXISTS` and `IF EXISTS`. A failed
  migration then needs no manual cleanup.
- **Keep one schema change in each migration.** If it fails, nothing else changed.
- **Do not mix schema changes and data changes in one migration.** goose cannot roll back the
  rows that an `INSERT` added.
- **Write the Down part with the same care.** goose runs it without a rollback too.

## Use the library

Open the database with the clickhouse-go driver, and give the provider the ClickHouse dialect:

```go
import (
	"database/sql"

	_ "github.com/ClickHouse/clickhouse-go/v2"
	"github.com/pressly/goose/v3"
)

db, err := sql.Open("clickhouse", "clickhouse://app:secret@localhost:9000/app")
if err != nil {
	log.Fatal(err)
}

provider, err := goose.NewProvider(goose.DialectClickHouse, db, migrations)
```

See [Embedded in a Go binary](/goose/run/embed/) for the full program.

## Related pages

- [How goose works](/goose/concepts/how-goose-works/#one-transaction-for-each-migration) explains
  the transaction that other databases give.
- [SQL migrations](/goose/migrations/sql/) covers the annotations.
