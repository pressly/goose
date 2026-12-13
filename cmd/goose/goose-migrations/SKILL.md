---
name: goose-migrations
description: Create, review, and troubleshoot SQL and Go database migrations in projects that use Pressly Goose.
---

# Goose migrations

Read the project instructions and inspect nearby migrations. Identify the database, migration directory, and version format.
Run `goose docs` to list offline topics for this binary.
Check the database guide before you use database-specific SQL, for example `goose docs databases/postgres`.

## Write a migration

- Keep applied or merged migrations intact. Add a new migration to change the schema.
- Run `goose -dir migrations create add_users sql`. Substitute the project directory and a descriptive name.
- Add `-s` for projects that create sequential versions. Some projects use timestamps and run `fix` only at release.
- Replace the sample statements. Start with `-- +goose Up` and end each SQL statement with a semicolon.
- Add `-- +goose Down` with the inverse change when possible. Report any data loss or irreversible change.
- Enclose a statement with internal semicolons between `-- +goose StatementBegin` and `-- +goose StatementEnd`.
- For SQL that cannot run in a transaction, put `-- +goose NO TRANSACTION` before Up.
  This affects both directions. Keep unrelated changes in a separate migration.

See `goose docs reference/annotations` for parsing rules.
For Go migrations, read `goose docs migrations/go`. Use the project binary that registers the Go functions.

## Check the result

Run `goose -dir migrations validate` with the project directory. This checks migration files without a database.
It cannot verify that the database accepts the SQL.
Test Up, Down, and Up again on a disposable database when available.

Check the target before you connect. Goose reads environment variables and loads `.env` by default.
Use `-env none` to skip the file. This flag does not clear exported variables.
Avoid printing connection strings. Even `status` can create the version table.
Only change a shared database when the user authorizes that change.
