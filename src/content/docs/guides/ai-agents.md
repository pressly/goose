---
title: AI agents and LLMs
description: Give a coding agent or an LLM the goose docs as Markdown, and the rules it needs to write correct migrations.
---

These docs are written for people and for machines. This page shows how to give the docs to a coding
agent or an LLM, and which rules help an agent write correct migrations.

## Docs as Markdown

Each page has a Markdown version. Add `.md` to the page path:

```text
Page:      https://pressly.github.io/goose/first-migration/
Markdown:  https://pressly.github.io/goose/first-migration.md
```

The **Copy page** button at the top of each page copies that Markdown, so you can paste it into a
chat.

There are also two files that follow the [llms.txt](https://llmstxt.org) convention:

| File | Contents |
| --- | --- |
| [`llms.txt`](https://pressly.github.io/goose/llms.txt) | An index: each page with a one-line description and a link to its Markdown version. |
| [`llms-full.txt`](https://pressly.github.io/goose/llms-full.txt) | All docs pages in one file. |

An agent that can read URLs needs only the first file. Use the second file when you want to put the
full docs into the context of a model.

## Rules for a coding agent

Coding agents read a rules file in your repository, such as `AGENTS.md` or `CLAUDE.md`. Add this
section to that file. Change `migrations` if your migrations are in a different directory.

```markdown title="AGENTS.md"
## Database migrations

This project uses goose for database migrations.
Docs: https://pressly.github.io/goose/llms.txt

- To make a migration, run `goose -dir migrations create <name> sql`.
  Do not write the version in the file name by hand.
- Do not edit or delete a migration that is merged or applied. goose records
  the version of each applied migration and does not run a changed file again.
  Add a new migration.
- Start each SQL migration with `-- +goose Up`. Add a `-- +goose Down` section
  that reverses the change.
- Put a statement that contains semicolons, such as a function body, between
  `-- +goose StatementBegin` and `-- +goose StatementEnd`.
- goose runs each migration in a transaction. For statements that cannot run in
  a transaction, add `-- +goose NO TRANSACTION` at the top of the file.
- After you add or change a migration, run `goose -dir migrations validate`.
  It checks the files and needs no database.
- Do not run `up`, `down`, `redo`, or `reset` against a shared or production
  database unless you are asked to.
```

## Let the agent check its work

`validate` reads the migration files and reports the first problem. It does not connect to a
database, so an agent can run it at any time.

```shell
goose -dir migrations validate
```

When all files are correct, the command prints nothing and exits with code 0. When a file is wrong,
it prints the cause and exits with code 1:

```text frame="terminal" title="Output"
2026/12/12 14:47:30 goose validate: failed to parse file "bad/00001_no_annotation.sql": failed to parse migration: unexpected state 0 on line "CREATE TABLE x (id INT);", see https://github.com/pressly/goose#sql-migrations
```

That file had SQL with no `-- +goose Up` annotation before it.

## Run goose without flags

An agent makes fewer mistakes when the connection settings are not on the command line. Set them
once in the environment:

```shell
export GOOSE_DRIVER=sqlite3
export GOOSE_DBSTRING=app.db
export GOOSE_MIGRATION_DIR=migrations
```

Then the commands are short:

```shell
goose status
```

```text frame="terminal" title="Output"
2026/12/12 14:47:30     Applied At                  Migration
2026/12/12 14:47:30     =======================================
2026/12/12 14:47:30     Pending                  -- 20261212133314_add_users_table.sql
```

See [Environment variables](/goose/reference/environment-variables/) for the full list.
