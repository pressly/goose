---
title: Environment variables
description: Set CLI defaults with environment variables or a .env file.
---

Use environment variables to set connection details and CLI options. If you set `GOOSE_DRIVER`
or `GOOSE_DBSTRING`, omit the corresponding argument. goose inserts each value into the argument
list, so duplicate arguments can cause a command error.

| Variable | Replaces | Function |
| --- | --- | --- |
| `GOOSE_DRIVER` | The `DRIVER` argument | The database driver, for example `postgres`. |
| `GOOSE_DBSTRING` | The `DBSTRING` argument | The connection string. |
| `GOOSE_MIGRATION_DIR` | The `-dir` flag | The migration directory. See [directory defaults](/goose/reference/commands/#flags). |
| `GOOSE_TABLE` | The `-table` flag | The name of the version table. The default is `goose_db_version`. |
| `NO_COLOR` | The `-no-color` flag | Set to `true` to disable color. |

Set the first three variables to run `goose status` without arguments.

```shell
export GOOSE_DRIVER=sqlite3
export GOOSE_DBSTRING=app.db
export GOOSE_MIGRATION_DIR=migrations

goose status
```

## Print the values

`goose env` prints the environment settings, including the connection string. Keep passwords out of shared logs.

```shell
goose env
```

```text frame="terminal" title="Output"
GOOSE_DRIVER="sqlite3"
GOOSE_DBSTRING="app.db"
GOOSE_MIGRATION_DIR="migrations"
GOOSE_TABLE=""
NO_COLOR="false"
```

## The .env file

If the current directory has a file with the name `.env`, goose loads it. Each line sets one
variable:

```text title=".env"
GOOSE_DRIVER=sqlite3
GOOSE_DBSTRING=app.db
GOOSE_MIGRATION_DIR=migrations
```

```shell
goose status
```

```text frame="terminal" title="Output"
2026/12/12 15:05:32     Applied At                  Migration
2026/12/12 15:05:32     =======================================
2026/12/12 15:05:32     Pending                  -- 00001_create_users.sql
```

- To load a different file, use `goose -env FILE`.
- To load no file, use `goose -env none`.

Do not commit a `.env` file that contains a password.

## Related pages

- [CLI commands and flags](/goose/reference/commands/)
- [Environment variables in SQL](/goose/migrations/environment-variables/)
