---
title: Environment variables in SQL
description: Put the values of environment variables into SQL migrations with ENVSUB ON, with the supported forms, unset variables, a literal $, the .env file, and the library.
---

goose can replace references such as `${GREETING}` in a SQL migration with the value of an
environment variable. Use this for values that change between environments, for example a role
name or a default setting. The annotations are in
[SQL file annotations](/goose/reference/annotations/#envsub-on-and-envsub-off), and a
short example is in [SQL migrations](/goose/migrations/sql/#use-environment-variables).

## Turn on substitution

Substitution is off by default. goose replaces references on each line after
`-- +goose ENVSUB ON`, until `-- +goose ENVSUB OFF` or the end of the file. This also includes
the lines of the Down part.

```sql title="migrations/00001_settings.sql" {2,4}
-- +goose Up
-- +goose ENVSUB ON
CREATE TABLE settings (name TEXT PRIMARY KEY, value TEXT NOT NULL);
INSERT INTO settings VALUES ('greeting', '${GREETING:-Hello}');

-- +goose Down
DROP TABLE settings;
```

## Supported forms

goose uses the [mfridman/interpolate](https://github.com/mfridman/interpolate) package for the
substitution. Each result in this table comes from a migration that inserts the form into a
table. The command was `NAME=mike EMPTY= goose up`, and `UNSET` was not set.

| Form | Meaning | Result |
| --- | --- | --- |
| `$NAME` | The value. | `mike` |
| `${NAME}` | The value. | `mike` |
| `${UNSET}` | An unset variable gives an empty string. | empty |
| `${UNSET:-guest}` | `guest` if the variable is unset or empty. | `guest` |
| `${EMPTY:-guest}` | | `guest` |
| `${UNSET-guest}` | `guest` only if the variable is unset. | `guest` |
| `${EMPTY-guest}` | | empty |
| `${NAME:+on}` | `on` if the variable is set and not empty. | `on` |
| `${EMPTY:+on}` | | empty |
| `${EMPTY+on}` | `on` if the variable is set, also when empty. | `on` |
| `${UNSET+on}` | | empty |
| `${NAME:?message}` | The value, or an error if the variable is unset or empty. | `mike` |
| `${NAME?message}` | The value, or an error if the variable is unset. | `mike` |
| `${#NAME}` | The length of the value. | `4` |
| `${NAME:1}` | The value from offset 1. | `ike` |
| `${NAME:0:2}` | Two characters from offset 0. | `mi` |
| `${NAME: -2}` | The last two characters. The space is necessary. | `ke` |
| `${UNSET:-${NAME}}` | A default can contain a reference. | `mike` |
| `$$NAME` or `\$NAME` | A literal `$`. | `$NAME` |
| `$${NAME}` | A literal `$`. | `${NAME}` |
| `$1 costs $5` | A `$` before a digit stays. | `$1 costs $5` |

Other forms stop the migration with an error. For example, `${NAME%x}` gives
`variable substitution failed: expected an operator, got '%'`.

## Unset variables and required values

An unset variable gives an empty string, with no error. To make a variable necessary, use
`${NAME:?message}`:

```sql title="migrations/00001_users.sql" {4}
-- +goose Up
-- +goose ENVSUB ON
CREATE TABLE users (id INTEGER PRIMARY KEY, name TEXT NOT NULL);
INSERT INTO users (name) VALUES ('${ADMIN_NAME:?set ADMIN_NAME to the name of the first user}');

-- +goose Down
DROP TABLE users;
```

```text frame="terminal" title="Output of ADMIN_NAME= goose up"
2026/12/12 15:25:01 goose run: ERROR 00001_users.sql: failed to parse SQL migration file: variable substitution failed: $ADMIN_NAME: set ADMIN_NAME to the name of the first user:
INSERT INTO users (name) VALUES ('${ADMIN_NAME:?set ADMIN_NAME to the name of the first user}');
```

goose found the error before it ran a statement, so it applied nothing. Three more points:

- goose replaces the references in the Up part and the Down part of the file on each run. A
  necessary variable in the Down part also stops `goose up`.
- `goose validate` also replaces the references. Set the necessary variables where you run
  `goose validate`, for example in CI.
- With `${NAME?message}`, an empty value is permitted. Use the `:?` form to also refuse an empty
  value.

## Keep a literal $

`$$` gives one `$`. A Postgres function body between `$$` marks is a problem when substitution is
on. This example runs on Postgres, with the file below but without its `ENVSUB OFF` line:

```text frame="terminal" title="Output of GREETING=Hi goose up"
2026/12/12 15:25:15 goose run: ERROR 00001_greet.sql: failed to run SQL migration: failed to execute SQL query "CREATE FUNCTION greet(who TEXT) RETURNS TEXT AS $\nBEGIN\n    RETURN (SELECT value FROM settings WHERE name = 'greeting') || ', ' || who;\nEND;\n$ LANGUAGE plpgsql;": ERROR: syntax error at or near "$" (SQLSTATE 42601)
```

The simplest fix is to turn substitution off before the function:

```sql title="migrations/00001_greet.sql" {5}
-- +goose Up
-- +goose ENVSUB ON
CREATE TABLE settings (name TEXT PRIMARY KEY, value TEXT NOT NULL);
INSERT INTO settings VALUES ('greeting', '${GREETING:-Hello}');
-- +goose ENVSUB OFF

-- +goose StatementBegin
CREATE FUNCTION greet(who TEXT) RETURNS TEXT AS $$
BEGIN
    RETURN (SELECT value FROM settings WHERE name = 'greeting') || ', ' || who;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

-- +goose Down
DROP FUNCTION greet(TEXT);
DROP TABLE settings;
```

```shell
GREETING=Hi goose up
psql -d app -c "SELECT greet('Ana')"
```

```text frame="terminal" title="Output"
2026/12/12 15:25:15 OK   00001_greet.sql (19.7ms)
2026/12/12 15:25:15 goose: successfully migrated database to version: 1
  greet  
---------
 Hi, Ana
(1 row)
```

If the function body must contain a variable, keep substitution on and write `$$$$` for each
`$$`. A positional parameter such as `$1` stays as it is. With `GREETING=Hi`, this function also
returns `Hi, Ana`:

```sql
-- +goose StatementBegin
CREATE FUNCTION greet(who TEXT) RETURNS TEXT AS $$$$
BEGIN
    RETURN '${GREETING:-Hello}, ' || $1;
END;
$$$$ LANGUAGE plpgsql;
-- +goose StatementEnd
```

## Use a .env file

The `goose` command loads the file `.env` from the current directory before it reads the
migrations. The variables in that file are available for substitution:

```text title=".env"
GOOSE_DRIVER=sqlite3
GOOSE_DBSTRING=app.db
GOOSE_MIGRATION_DIR=migrations
GREETING=Welcome
```

```shell
goose up
sqlite3 app.db "SELECT value FROM settings"
```

```text frame="terminal" title="Output"
2026/12/12 15:25:32 OK   00001_settings.sql (669.75µs)
2026/12/12 15:25:32 goose: successfully migrated database to version: 1
Welcome
```

A variable that is already set in your shell has priority over the `.env` file:

```shell
GREETING=Hi goose redo
sqlite3 app.db "SELECT value FROM settings"
```

```text frame="terminal" title="Output"
2026/12/12 15:25:32 OK   00001_settings.sql (719.75µs)
2026/12/12 15:25:32 OK   00001_settings.sql (622.63µs)
Hi
```

With `-env none`, goose loads no file, and the default `Hello` applies. See
[Environment variables](/goose/reference/environment-variables/#the-env-file).

## The library and Go migrations

The [Provider](/goose/reference/provider/) replaces references in SQL migrations in the same way.
It reads the environment of your program. It does not load a `.env` file.

goose does not change the SQL text in a [Go migration](/goose/migrations/go/). A Go migration
that runs ``INSERT INTO settings VALUES ('from_go', '${GREETING}')`` stores the text
`${GREETING}`. In Go, read the variable with `os.Getenv` and give the value as a query argument.

## Values are not escaped

goose puts the value into the SQL text as it is. A quote in the value changes the statement:

```shell
GREETING="It's here" goose up
```

```text frame="terminal" title="Output"
2026/12/12 15:25:35 goose run: ERROR 00001_settings.sql: failed to run SQL migration: failed to execute SQL query "INSERT INTO settings VALUES ('greeting', 'It's here');": SQL logic error: near "s": syntax error (1)
```

:::danger
A value can add SQL to your migration. Use only values that you control. Do not put user input or
values from an untrusted source into variables that a migration uses.
:::

## Related pages

- [SQL file annotations](/goose/reference/annotations/) lists all annotations.
- [Environment variables](/goose/reference/environment-variables/) lists the variables that the
  `goose` command reads.
