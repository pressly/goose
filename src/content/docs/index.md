---
title: Introduction
description: goose is a database migration tool for Go. Both a CLI and a library.
---

**goose** is a database migration tool. Use it as a command line program, or as a library inside
your Go application.

## A migration is a SQL file

The `Up` part makes a change. The `Down` part reverses it.

```sql title="migrations/00001_create_users.sql"
-- +goose Up
CREATE TABLE users (
    id    INTEGER PRIMARY KEY,
    email TEXT NOT NULL
);

-- +goose Down
DROP TABLE users;
```

## goose applies it

`goose up` applies each migration that the database does not have, in order of version. goose
records the versions in the database, so a second `goose up` does nothing.

```shell
goose -dir migrations sqlite3 app.db up
```

```text frame="terminal" title="Output"
2026/12/13 11:52:53 OK   00001_create_users.sql (789.38µs)
2026/12/13 11:52:53 goose: successfully migrated database to version: 1
```

`goose down` reverses the last migration:

```shell
goose -dir migrations sqlite3 app.db down
```

```text frame="terminal" title="Output"
2026/12/13 11:52:53 OK   00001_create_users.sql (1.37ms)
```

## What else goose does

- **Go migrations.** Write a migration as a Go function when SQL is not sufficient.
- **A library with the same model.** Apply the same files from your Go application.
- **Embedded migrations.** Put the migration files inside your Go binary and deploy one file.
- **Many databases.** Postgres, MySQL, MariaDB, SQLite, ClickHouse, SQL Server, and more.
- **Locks for more than one instance.** Only one instance of your application applies migrations
  at a time.
- **Tools for teams.** Timestamp versions for development, sequential versions for releases, and
  a strict check for migrations that arrive out of order.

## Start here

- [Install](/goose/installation/) the `goose` command.
- [Your first migration](/goose/first-migration/): create, apply, and reverse a migration in five
  minutes, with no database server.
- [How goose works](/goose/concepts/how-goose-works/): the files, the version table, and the
  order of migrations.

## Find your task

| Task | Page |
| --- | --- |
| Write a migration in SQL | [SQL migrations](/goose/migrations/sql/) |
| Write a migration in Go | [Go migrations](/goose/migrations/go/) |
| Apply migrations when my application starts | [Embedded in a Go binary](/goose/run/embed/) |
| Apply migrations in a deploy | [On deploy](/goose/run/deploy/) |
| Check migrations before a merge | [In CI](/goose/run/ci/) |
| Run more than one instance safely | [Locking](/goose/run/locking/) |
| Change a table that is in use | [Zero-downtime changes](/goose/guides/zero-downtime/) |
| Move from a different migration tool | [Move from another tool](/goose/guides/migrate-from-another-tool/) |
| Look up a command or a flag | [Commands](/goose/reference/commands/) |
| Give these docs to an AI agent | [AI agents and LLMs](/goose/guides/ai-agents/) |

## Get help

- [GitHub issues](https://github.com/pressly/goose/issues) for bugs and feature requests.
- [Go package reference](https://pkg.go.dev/github.com/pressly/goose/v3) for the full library API.
