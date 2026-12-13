---
title: Your first migration
description: Create a migration, apply it, and roll it back with goose and SQLite.
steps: true
---

[Install goose](/goose/installation/), then start in an empty directory.
You will create a SQLite database, add a table, and remove it again.

## Create a migration

```shell
mkdir migrations
goose -dir migrations create add_users_table sql
```

goose creates a file in `migrations`. Its name starts with a timestamp that sets the version.
Your timestamp will differ from the example.

## Write the SQL

Replace the contents of the new file with this SQL. The `Up` section creates the table.
The `Down` section drops it.

```sql title="migrations/20261213111846_add_users_table.sql"
-- +goose Up
CREATE TABLE users (
    id    INTEGER PRIMARY KEY,
    email TEXT NOT NULL UNIQUE
);

-- +goose Down
DROP TABLE users;
```

## Apply the migration

The first command creates `app.db` and applies the migration. The second shows its status.

```shell
goose -dir migrations sqlite3 app.db up
goose -dir migrations sqlite3 app.db status
```

```text frame="terminal" title="Output"
2026/12/13 12:18:47 OK   20261213111846_add_users_table.sql (543.79µs)
2026/12/13 12:18:47 goose: successfully migrated database to version: 20261213111846
2026/12/13 12:18:47     Applied At                  Migration
2026/12/13 12:18:47     =======================================
2026/12/13 12:18:47     Sun Dec 13 11:18:47 2026 -- 20261213111846_add_users_table.sql
```

goose records the version in `goose_db_version`. The **Applied At** column shows when goose applied it.

## Roll it back

Run `down` to drop the `users` table. Check that the migration now shows `Pending`.

```shell
goose -dir migrations sqlite3 app.db down
goose -dir migrations sqlite3 app.db status
```

## Related pages

- [SQL migrations](/goose/migrations/sql/)
- [How goose works](/goose/concepts/how-goose-works/)
