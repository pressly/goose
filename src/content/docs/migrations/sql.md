---
title: SQL migrations
description: Write a SQL migration file for goose. The Up and Down parts, statements that contain semicolons, migrations without a transaction, and environment variables.
---

A SQL migration is a plain `.sql` file. Comments that start with `-- +goose` tell goose how to
read the file. These comments are called annotations.

## Create the file

```shell
goose -dir migrations create create_users sql
```

```text frame="terminal" title="Output"
2026/12/12 15:04:33 Created new file: migrations/20261212140433_create_users.sql
```

goose writes a template into the new file:

```sql title="migrations/20261212140433_create_users.sql"
-- +goose Up
SELECT 'up SQL query';

-- +goose Down
SELECT 'down SQL query';
```

The `create` command does not connect to the database. Add the `-s` flag to get a sequential
number such as `00001` in place of the timestamp. See
[Version numbers](/goose/concepts/how-goose-works/#version-numbers).

## The Up and Down parts

Replace the template with your statements:

```sql title="migrations/00001_create_users.sql"
-- +goose Up
CREATE TABLE users (
    id         INTEGER PRIMARY KEY,
    name       TEXT NOT NULL,
    updated_at TEXT
);

-- +goose Down
DROP TABLE users;
```

- goose runs the statements below `-- +goose Up` when it applies the migration.
- goose runs the statements below `-- +goose Down` when it reverses the migration.

Each part can have more than one statement. End each statement with a semicolon. goose sends the
statements to the database one at a time, in the order of the file.

The Up part is necessary. A file without `-- +goose Up` is not a valid migration:

```text frame="terminal" title="Output of goose validate"
2026/12/12 15:02:44 goose validate: failed to parse file "migrations/00002_b.sql": failed to parse migration: unexpected state 0 on line "CREATE TABLE b (id INTEGER);", see https://github.com/pressly/goose#sql-migrations
```

The Down part is optional, but write it. Without a Down part, `goose down` marks the migration as
pending and does not change your schema. The output shows `EMPTY` in place of `OK`:

```text frame="terminal" title="Output of goose down"
2026/12/12 15:02:43 EMPTY 00001_a.sql (485.29µs)
```

In the Down part, reverse the statements of the Up part in the opposite order. Drop the last
object first.

## Statements that contain semicolons

goose uses the semicolon at the end of a line to find the end of a statement. Functions, triggers,
and procedures have semicolons in their body, so goose divides them at the wrong position:

```text frame="terminal" title="Output of goose up"
2026/12/12 15:02:42 goose run: ERROR 00001_trigger.sql: failed to run SQL migration: failed to execute SQL query "CREATE TRIGGER t_n AFTER UPDATE ON t\nBEGIN\n    UPDATE t SET n = 1 WHERE id = NEW.id;": SQL logic error: incomplete input (1)
```

Put `-- +goose StatementBegin` and `-- +goose StatementEnd` around such a statement. goose then
sends all lines between the two annotations as one statement:

```sql title="migrations/00002_users_updated_at.sql" {2,8}
-- +goose Up
-- +goose StatementBegin
CREATE TRIGGER users_updated_at
AFTER UPDATE ON users
BEGIN
    UPDATE users SET updated_at = datetime('now') WHERE id = NEW.id;
END;
-- +goose StatementEnd

-- +goose Down
DROP TRIGGER users_updated_at;
```

This example uses SQLite syntax. The rule is the same for a Postgres function with a `$$` body and
for a MySQL stored procedure.

## Run a migration without a transaction

goose runs each migration in a transaction. Some statements cannot run in a transaction, for
example `CREATE INDEX CONCURRENTLY` in Postgres and `VACUUM` in SQLite.

Put `-- +goose NO TRANSACTION` at the top of the file to turn the transaction off for that
migration:

```sql title="migrations/00003_vacuum.sql" {1}
-- +goose NO TRANSACTION

-- +goose Up
VACUUM;

-- +goose Down
SELECT 1;
```

:::caution
Without a transaction, there is no rollback. If the second statement fails, the first statement
stays, and the migration is still pending. Keep such a migration to one statement, so that it
either runs fully or not at all.
:::

## Use environment variables

goose can replace `${NAME}` in a SQL file with the value of an environment variable. The
replacement is off by default. Turn it on with `-- +goose ENVSUB ON`:

```sql title="migrations/00004_seed_admin.sql" {2,4}
-- +goose Up
-- +goose ENVSUB ON
INSERT INTO users (name) VALUES ('${ADMIN_NAME:-admin}');
-- +goose ENVSUB OFF

-- +goose Down
DELETE FROM users;
```

`${ADMIN_NAME:-admin}` uses the value of `ADMIN_NAME`. If the variable is not set, it uses
`admin`.

```shell
ADMIN_NAME=mike goose up
sqlite3 app.db "SELECT id, name FROM users"
```

```text frame="terminal" title="Output"
2026/12/12 15:02:42 OK   00001_create_users.sql (403.58µs)
2026/12/12 15:02:42 OK   00002_users_updated_at.sql (402.54µs)
2026/12/12 15:02:42 OK   00003_vacuum.sql (890.63µs)
2026/12/12 15:02:42 OK   00004_seed_admin.sql (386.17µs)
2026/12/12 15:02:42 goose: successfully migrated database to version: 4
1|mike
```

The replacement applies from `ENVSUB ON` to `ENVSUB OFF`, or to the end of the file. Turn it off
before a statement that must keep a literal `$`, such as a Postgres function body.

:::caution
goose puts the value into the SQL text as it is, with no escaping. Use only values that you
control.
:::

## Check the files

`goose validate` reads each file in the directory and reports the files that goose cannot parse.
It does not connect to a database, so it is quick to run before a commit and in CI:

```shell
goose -dir migrations validate
```

When all files are correct, the command prints nothing and its exit code is `0`.

## Rules for a good migration

- **Make one change in each migration.** A small migration is easy to review and easy to reverse.
- **Do not edit an applied migration.** goose does not run it again. Write a new migration.
- **Test the Down part.** `goose redo` reverses the last migration and applies it again.
- **Keep data changes small.** A large `UPDATE` in a transaction can lock a table for a long time.

## Related pages

- [Annotations](/goose/reference/annotations/) is the full reference for each annotation.
- [Go migrations](/goose/migrations/go/) are for changes that SQL cannot express.
