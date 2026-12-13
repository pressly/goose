---
title: Environment variables
description: Environment variables that goose reads in place of command line arguments and flags, and the .env file.
---

The `goose` command reads these environment variables. A command line argument or flag has
priority over the variable.

| Variable | Replaces | Function |
| --- | --- | --- |
| `GOOSE_DRIVER` | The `DRIVER` argument | The database driver, for example `postgres`. |
| `GOOSE_DBSTRING` | The `DBSTRING` argument | The connection string. |
| `GOOSE_MIGRATION_DIR` | The `-dir` flag | The directory with the migration files. The default is the current directory. |
| `GOOSE_TABLE` | The `-table` flag | The name of the version table. The default is `goose_db_version`. |
| `NO_COLOR` | The `-no-color` flag | Print without color. |

With the first three variables set, you give only the command:

```shell
export GOOSE_DRIVER=sqlite3
export GOOSE_DBSTRING=app.db
export GOOSE_MIGRATION_DIR=migrations

goose status
```

## Print the values

`goose env` prints the value that goose uses for each variable:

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

## Variables in SQL files

goose can also put the value of an environment variable into a SQL migration. See
[Environment variables in SQL](/goose/migrations/environment-variables/).
