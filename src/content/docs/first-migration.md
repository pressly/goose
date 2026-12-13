---
title: Your first migration
description: Create a migration, apply it, and roll it back with goose and SQLite.
steps: true
---

Create a migration, apply it, and roll it back. This page uses SQLite, so you need no database
server. The same commands work with every supported database.

## Install goose

```shell
go install github.com/pressly/goose/v3/cmd/goose@latest
```

On macOS you can also run `brew install goose`. See [Install](/goose/installation/) for binaries,
Docker, and smaller builds.

## Create a migration

A migration is one file with a version number in its name. Make a directory for your migrations,
then let goose create the file:

```shell
mkdir migrations
goose -dir migrations create add_users_table sql
```

```text frame="terminal" title="Output"
2026/12/12 14:33:14 Created new file: migrations/20261212133314_add_users_table.sql
```

The version is the timestamp at the start of the file name. Your file has a different one.

## Write the SQL

Open the new file. Put the change in the `Up` section and the reverse of the change in the `Down`
section.

```sql title="migrations/20261212133314_add_users_table.sql"
-- +goose Up
CREATE TABLE users (
    id    INTEGER PRIMARY KEY,
    email TEXT NOT NULL UNIQUE
);

-- +goose Down
DROP TABLE users;
```

:::note
goose runs each migration in a transaction. Add `-- +goose NO TRANSACTION` for statements that
cannot run in one, such as `CREATE INDEX CONCURRENTLY` in Postgres.
:::

## Apply it

```shell
goose -dir migrations sqlite3 app.db up
```

```text frame="terminal" title="Output"
2026/12/12 14:33:14 OK   20261212133314_add_users_table.sql (419.79µs)
2026/12/12 14:33:14 goose: successfully migrated database to version: 20261212133314
```

goose records each applied version in a table named `goose_db_version`. That table is how goose
knows what to run next.

## Check the status

```shell
goose -dir migrations sqlite3 app.db status
```

```text frame="terminal" title="Output"
2026/12/12 14:33:14     Applied At                  Migration
2026/12/12 14:33:14     =======================================
2026/12/12 14:33:14     Sat Dec 12 13:33:14 2026 -- 20261212133314_add_users_table.sql
```

## Roll it back

`down` reverts the most recent migration. It runs the `Down` section of the file.

```shell
goose -dir migrations sqlite3 app.db down
```

```text frame="terminal" title="Output"
2026/12/12 14:33:14 OK   20261212133314_add_users_table.sql (577.67µs)
```

Run `status` again. The migration is back to pending:

```text frame="terminal" title="Output"
2026/12/12 14:33:14     Applied At                  Migration
2026/12/12 14:33:14     =======================================
2026/12/12 14:33:14     Pending                  -- 20261212133314_add_users_table.sql
```
