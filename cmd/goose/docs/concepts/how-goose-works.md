# How goose works

> Learn how goose uses file names and the version table to find pending migrations.

goose compares the versions in your migration directory with the versions in your database.
The CLI and the Go library use the same files and version table.

## Migration files

Each file contains one SQL migration (`goose docs migrations/sql`) or
Go migration (`goose docs migrations/go`). You can keep both types in the same directory.

```text
migrations/
  00001_create_users.sql
  00002_add_email.sql
  00003_create_posts.sql
```

### Version numbers

The number before the first underscore sets the order. Each version must be unique.
For example, `00002` and `2` both mean version `2`.

`goose create` uses a UTC timestamp by default. Use `-s` for sequential numbers.
See Versioning (`goose docs concepts/versioning`) for when to use each format.

## The version table

By default, goose records each applied version in `goose_db_version`. It starts the table with
version `0`. After goose applies the first two files, the table contains versions `0`, `1`, and `2`.

### Applied migrations do not change

goose tracks version numbers. It does not compare file contents or inspect your schema.
If you edit `00002_add_email.sql`, goose still sees version `2` as applied.
To change the email column, add a new migration.

## How goose finds the migrations to run

`goose status` shows the state of each file. In this example, only
`00003_create_posts.sql` is pending.

### Up and down

- `goose up` applies pending migrations in version order and records each version.
  Here it creates the `posts` table and records version `3`.
- `goose down` reverses the last migration and removes its row.
  Here it drops `posts` and leaves version `3` pending again.

> **Caution:** If a SQL file has no `Down` section, `goose down` removes the row but leaves the schema unchanged.
> The next `goose up` can fail if the table already exists.

### Migrations that arrive out of order

Suppose you apply versions `1` and `3`, then merge a branch that adds version `2`.
By default, `goose up` stops and reports version `2` as missing.
Check the migration order (`goose docs concepts/out-of-order`) before you use `-allow-missing`.

### One transaction for each migration

By default, goose runs each migration in a separate transaction. If migration `3` fails,
versions `1` and `2` stay applied. Postgres and SQLite can roll back schema changes.
MySQL can keep some changes from a failed migration.

## Related pages

- Transactions and failed migrations (`goose docs concepts/transactions`)
- CLI commands (`goose docs reference/commands`)
- Run migrations at startup in Go (`goose docs run/embed`)
