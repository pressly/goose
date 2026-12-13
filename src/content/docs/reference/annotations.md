---
title: SQL file annotations
description: Reference for the annotation comments in a goose SQL migration file. Each annotation, the parsing rules, and the error for each mistake.
---

An annotation is a SQL comment that starts with `-- +goose`. Annotations tell goose how to read a
SQL migration file. For a guide with examples, see [SQL migrations](/goose/migrations/sql/).

## The annotations

| Annotation | Function |
| --- | --- |
| `-- +goose Up` | The statements below it apply the migration. Necessary in each file. |
| `-- +goose Down` | The statements below it reverse the migration. Optional. |
| `-- +goose StatementBegin` | Start of a block that goose sends as one statement. |
| `-- +goose StatementEnd` | End of that block. |
| `-- +goose NO TRANSACTION` | Run this migration without a transaction. |
| `-- +goose ENVSUB ON` | Start to replace environment variables in the statements below it. |
| `-- +goose ENVSUB OFF` | Stop the replacement. |

## Rules for all annotations

- An annotation is on its own line and starts at the first column. Leading spaces are an error.
- The word after `+goose` can be in upper case, lower case, or a mixture: `Up`, `up`, and `UP`
  are the same.
- The prefix `+goose` must be in lower case. goose reads `-- +GOOSE Up` as a normal comment.
- Normal comments and empty lines are permitted before `-- +goose Up`. Statements are not.

## Up and Down

```sql
-- +goose Up
CREATE TABLE users (id INTEGER PRIMARY KEY);
CREATE INDEX users_id_idx ON users (id);

-- +goose Down
DROP TABLE users;
```

- Each file has exactly one `-- +goose Up`.
- `-- +goose Down` is optional. When it is there, it comes after the Up part, and there is only
  one.
- A part can be empty. goose then records the version and runs nothing.

### How goose finds the end of a statement

goose sends a statement to the database when a line ends with a semicolon. This has three
effects:

- Each statement must end with a semicolon.
- Two statements on one line, such as `SELECT 1; SELECT 2;`, go to the database as one statement.
- A line that ends with a semicolon inside a string or a function body ends the statement too
  early. Use a statement block for those.

## StatementBegin and StatementEnd

goose sends all lines between the two annotations to the database as one statement. Comments,
empty lines, and semicolons in the block stay as they are.

Use a block for a statement that has semicolons in it, such as a function, a trigger, or a
procedure:

```sql {2,9}
-- +goose Up
-- +goose StatementBegin
CREATE FUNCTION set_updated_at() RETURNS trigger AS $$
BEGIN
    NEW.updated_at = now();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd
```

### Send many statements in one round trip

A block can also hold many statements. goose then sends them in one call, if your database
driver accepts more than one statement in a call.

This matters for a migration with many small statements. These are two migrations on Postgres
with 10,000 `INSERT` statements each. The first sends the statements one at a time:

```text frame="terminal" title="Output"
2026/12/12 15:24:01 OK   00001_users.sql (1.19s)
```

The second has `-- +goose StatementBegin` before the first `INSERT` and `-- +goose StatementEnd`
after the last:

```text frame="terminal" title="Output"
2026/12/12 15:24:01 OK   00001_users.sql (74.16ms)
```

## NO TRANSACTION

By default, goose runs all statements of a migration in one transaction. With this annotation,
goose runs each statement of the file by itself. The annotation applies to the Up part and the
Down part.

```sql {1}
-- +goose NO TRANSACTION

-- +goose Up
CREATE INDEX CONCURRENTLY users_email_idx ON users (email);

-- +goose Down
DROP INDEX CONCURRENTLY users_email_idx;
```

Put the annotation at the top of the file. See [Transactions](/goose/concepts/transactions/) for
what this means when a statement fails.

## ENVSUB ON and ENVSUB OFF

Between `-- +goose ENVSUB ON` and `-- +goose ENVSUB OFF`, goose replaces `${NAME}` with the value
of the environment variable `NAME`. Without `ENVSUB OFF`, the replacement continues to the end of
the file. The replacement is off by default.

```sql {2,4}
-- +goose Up
-- +goose ENVSUB ON
INSERT INTO users (name) VALUES ('${ADMIN_NAME:-admin}');
-- +goose ENVSUB OFF
```

[Environment variables in SQL](/goose/migrations/environment-variables/) lists each form that
goose can replace, with examples.

## Errors

`goose validate` reports these mistakes and does not connect to a database. Each message starts
with `failed to parse file` and the file name.

| Mistake | Message |
| --- | --- |
| An annotation with leading spaces | `"  -- +goose Up" contains leading whitespace: invalid annotation` |
| An unknown annotation | `"Sideways" not supported: invalid annotation` |
| A statement before `-- +goose Up`, or no `-- +goose Up` | `unexpected state 0 on line "SELECT 0;"` |
| `-- +goose Down` before `-- +goose Up` | `must start with '-- +goose Up' annotation, stateMachine=0` |
| Two `-- +goose Up` annotations | `duplicate '-- +goose Up' annotations; stateMachine=1` |
| A statement with no semicolon at the end | `unexpected unfinished SQL query: "SELECT 1": missing semicolon?` |
| `StatementBegin` with no `StatementEnd` | `missing '-- +goose StatementEnd' annotation` |
| `StatementEnd` with no `StatementBegin` | `'-- +goose StatementEnd' must be defined after '-- +goose StatementBegin'` |

## Related pages

- [SQL migrations](/goose/migrations/sql/) is the guide for SQL migration files.
- [Environment variables in SQL](/goose/migrations/environment-variables/) covers `ENVSUB`.
- [Commands](/goose/reference/commands/#validate) describes `goose validate`.
