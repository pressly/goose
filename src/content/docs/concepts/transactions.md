---
title: Transactions
description: How goose uses one transaction for each migration, what a failed migration leaves on Postgres and on MySQL, and how to run a migration without a transaction.
---

goose runs each migration in its own transaction. This page shows what that means when a
migration fails, on a database that can roll back schema changes and on one that cannot. It also
shows when to turn the transaction off.

## One transaction for each migration

For each migration, goose does these steps:

1. It starts a transaction.
2. It runs the statements of the migration, one at a time.
3. It adds the row to the version table (or removes it, for a down).
4. It commits the transaction.

If a statement fails, goose rolls back the transaction and stops. The row in the version table is
part of the same transaction, so a failed migration is still pending.

goose does not put a full `goose up` run in one transaction. Each migration commits on its own.
When the third of five migrations fails, the first two stay applied.

## A failed migration on Postgres

These examples use three migration files. The second file has an error in its last statement:
the column `customer_id` does not exist.

```sql title="migrations/00002_create_orders.sql" {7}
-- +goose Up
CREATE TABLE orders (
    id      BIGINT PRIMARY KEY,
    user_id BIGINT NOT NULL
);
CREATE INDEX orders_user_id ON orders (user_id);
ALTER TABLE orders ADD CONSTRAINT orders_user_fk FOREIGN KEY (customer_id) REFERENCES users (id);

-- +goose Down
DROP TABLE orders;
```

```shell
export GOOSE_DRIVER=postgres
export GOOSE_DBSTRING="postgres://app:secret@localhost:5432/app?sslmode=disable"
export GOOSE_MIGRATION_DIR=migrations

goose up
goose status
```

```text frame="terminal" title="Output"
2026/12/12 15:23:05 OK   00001_create_users.sql (2.56ms)
2026/12/12 15:23:05 goose run: ERROR 00002_create_orders.sql: failed to run SQL migration: failed to execute SQL query "ALTER TABLE orders ADD CONSTRAINT orders_user_fk FOREIGN KEY (customer_id) REFERENCES users (id);": ERROR: column "customer_id" referenced in foreign key constraint does not exist (SQLSTATE 42703)
2026/12/12 15:23:05     Applied At                  Migration
2026/12/12 15:23:05     =======================================
2026/12/12 15:23:05     Sat Dec 12 14:23:05 2026 -- 00001_create_users.sql
2026/12/12 15:23:05     Pending                  -- 00002_create_orders.sql
2026/12/12 15:23:05     Pending                  -- 00003_add_email.sql
```

The first migration stays applied. goose did not run the third migration. Postgres rolled back
the `CREATE TABLE` and the `CREATE INDEX` of the second migration, so the table `orders` does not
exist:

```shell
psql -d app -c "SELECT tablename FROM pg_tables WHERE schemaname = 'public' ORDER BY tablename"
```

```text frame="terminal" title="Output"
    tablename     
------------------
 goose_db_version
 users
(2 rows)
```

Correct the file and run `goose up` again. There is nothing to clean up.

## A failed migration on MySQL

MySQL commits each schema statement immediately, also in a transaction. A rollback cannot remove
a table that a statement already made. The same files on MySQL 8.4 give this result:

```shell
export GOOSE_DRIVER=mysql
export GOOSE_DBSTRING="app:secret@tcp(localhost:3306)/app?parseTime=true"

goose up
```

```text frame="terminal" title="Output"
2026/12/12 15:23:10 OK   00001_create_users.sql (21.7ms)
2026/12/12 15:23:10 goose run: ERROR 00002_create_orders.sql: failed to run SQL migration: failed to execute SQL query "ALTER TABLE orders ADD CONSTRAINT orders_user_fk FOREIGN KEY (customer_id) REFERENCES users (id);": Error 1072 (42000): Key column 'customer_id' doesn't exist in table
```

goose shows the second migration as pending, but its first two statements stayed:

```shell
mysql -t -D app -e "SELECT table_name FROM information_schema.tables WHERE table_schema = DATABASE() ORDER BY table_name"
```

```text frame="terminal" title="Output"
+------------------+
| TABLE_NAME       |
+------------------+
| goose_db_version |
| orders           |
| users            |
+------------------+
```

The table `orders` and its index exist. When you correct the file and run `goose up` again, the
first statement fails:

```text frame="terminal" title="Output of goose up"
2026/12/12 15:23:11 goose run: ERROR 00002_create_orders.sql: failed to run SQL migration: failed to execute SQL query "CREATE TABLE orders (\n    id      BIGINT PRIMARY KEY,\n    user_id BIGINT NOT NULL\n);": Error 1050 (42S01): Table 'orders' already exists
```

To recover, remove the partial changes by hand. Then correct the file and apply it again:

```shell
mysql -D app -e "DROP TABLE orders"
goose up
```

```text frame="terminal" title="Output"
2026/12/12 15:23:16 OK   00002_create_orders.sql (100.29ms)
2026/12/12 15:23:16 OK   00003_add_email.sql (32ms)
2026/12/12 15:23:16 goose: successfully migrated database to version: 3
```

MariaDB 11 leaves the same partial state. On MySQL and MariaDB, put one schema statement in each
migration. Then a failed migration has no partial changes. A migration that has only data
statements, such as `INSERT` and `UPDATE`, still rolls back fully.

## Run a migration without a transaction

Some statements cannot run in a transaction. On Postgres, `CREATE INDEX CONCURRENTLY` is one of
them:

```text frame="terminal" title="Output of goose up"
2026/12/12 15:23:22 goose run: ERROR 00004_users_email_index.sql: failed to run SQL migration: failed to execute SQL query "CREATE INDEX CONCURRENTLY users_email ON users (email);": ERROR: CREATE INDEX CONCURRENTLY cannot run inside a transaction block (SQLSTATE 25001)
```

Add `-- +goose NO TRANSACTION` to the file. goose then runs the statements of the file without a
transaction, in both directions:

```sql title="migrations/00004_users_email_index.sql" {1}
-- +goose NO TRANSACTION

-- +goose Up
CREATE INDEX CONCURRENTLY users_email ON users (email);

-- +goose Down
DROP INDEX CONCURRENTLY users_email;
```

```shell
goose up
```

```text frame="terminal" title="Output"
2026/12/12 15:23:22 OK   00004_users_email_index.sql (7.06ms)
2026/12/12 15:23:22 goose: successfully migrated database to version: 4
```

Without a transaction, each statement commits when it runs. goose adds the row to the version
table after the last statement. If a statement fails, the earlier statements stay and the
migration is pending. Use this annotation only when the database refuses the statement in a
transaction, and keep such a migration to one statement. See
[SQL migrations](/goose/migrations/sql/#run-a-migration-without-a-transaction).

## Go migrations

The registration function sets the transaction mode of a [Go migration](/goose/migrations/go/):

| Function | Your function gets | Version table row |
| --- | --- | --- |
| `goose.AddMigrationContext` | A `*sql.Tx` | In the same transaction. An error rolls back your changes and the row. |
| `goose.AddMigrationNoTxContext` | The `*sql.DB` | Added after your function returns. Changes before an error stay. |

Do not call `Commit` or `Rollback` on the transaction. goose does that.

## Databases that cannot mix schema and data statements

Some databases, such as Aurora DSQL, do not accept schema statements and data statements in one
transaction. For them, the [Provider](/goose/reference/provider/) has the option
`goose.WithIsolateDDL(true)`. With this option, goose runs no migration in a transaction. It runs
each statement on its own and adds the version table row separately. It also creates the version
table without a transaction.

:::caution
With `WithIsolateDDL(true)`, goose does not call a Go migration that you registered with
`AddMigrationContext`. It adds the row to the version table, but your function does not run.
Register Go migrations with `AddMigrationNoTxContext` when you use this option.
:::

## Related pages

- [How goose works](/goose/concepts/how-goose-works/#one-transaction-for-each-migration) has a
  short example on SQLite.
- [Postgres](/goose/databases/postgres/) covers transactional schema changes and concurrent
  indexes.
- [Provider](/goose/reference/provider/) explains the `*goose.PartialError` of a failed `Up`.
