---
title: Introduction
description: Manage database migrations with the goose CLI or Go library.
tableOfContents: false
---

**goose** runs database migrations written in SQL or Go. Use the
[command line](/goose/reference/commands/) or the [Go library](/goose/reference/provider/).

[Install goose](/goose/installation/) and
[try your first migration](/goose/first-migration/) with SQLite.

## Example migration

`goose up` creates the `users` table and records version `1`. Run it again and goose skips this
migration. `goose down` drops the table and removes the version record.

```sql title="migrations/00001_create_users.sql"
-- +goose Up
CREATE TABLE users (
    id    INTEGER PRIMARY KEY,
    email TEXT NOT NULL
);

-- +goose Down
DROP TABLE users;
```

## Related pages

- [How goose works](/goose/concepts/how-goose-works/)
- [Supported databases and drivers](/goose/databases/more/)
- [Go package reference](https://pkg.go.dev/github.com/pressly/goose/v3)
- [Report a bug or request a feature](https://github.com/pressly/goose/issues)
