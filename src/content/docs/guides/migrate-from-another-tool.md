---
title: Move from another tool
description: Convert the migration files of another tool to the goose format, and record the old migrations as applied so that goose does not run them again.
---

This page moves a project with existing migrations to goose, and goose does not run them again.
First convert the files. Then record the old versions in the goose version table.

:::caution
Try each step on a copy of the database first. A wrong version table can make goose run an old
migration again, or reverse the wrong one.
:::

## Convert pairs of up and down files

Some tools, for example golang-migrate, keep the two directions of a migration in two files, such
as `000001_create_users.up.sql` and `000001_create_users.down.sql`. A goose migration is one file
with an Up part and a Down part. This script joins the pairs in the `old` directory:

```sh title="convert-pairs.sh"
#!/bin/sh
# Join each NAME.up.sql and NAME.down.sql pair into one goose file NAME.sql.
set -eu
src=$1
dst=$2
mkdir -p "$dst"
for up in "$src"/*.up.sql; do
    name=$(basename "$up" .up.sql)
    down="$src/$name.down.sql"
    {
        echo "-- +goose Up"
        cat "$up"
        echo
        echo "-- +goose Down"
        if [ -f "$down" ]; then cat "$down"; fi
    } > "$dst/$name.sql"
    echo "$dst/$name.sql"
done
```

```shell
sh convert-pairs.sh old migrations
```

```text frame="terminal" title="Output"
migrations/000001_create_users.sql
migrations/000002_create_posts.sql
migrations/000003_add_users_name.sql
```

```sql title="migrations/000002_create_posts.sql"
-- +goose Up
CREATE TABLE posts (
    id      bigserial PRIMARY KEY,
    user_id bigint NOT NULL REFERENCES users (id),
    title   text NOT NULL
);
CREATE INDEX posts_user_id_idx ON posts (user_id);

-- +goose Down
DROP TABLE posts;
```

goose reads the number before the first underscore as the version, so `000002` is version 2.

## Convert files with other markers

Other tools use one file with their own markers. dbmate, for example, starts the two parts with
`-- migrate:up` and `-- migrate:down`. Replace the marker lines with the goose annotations:

```shell
mkdir -p migrations
for f in old/*.sql; do
    sed -e 's/^-- migrate:up.*/-- +goose Up/' \
        -e 's/^-- migrate:down.*/-- +goose Down/' \
        "$f" > "migrations/$(basename "$f")"
done
```

```sql title="migrations/20240116101500_add_users_name.sql"
-- +goose Up
ALTER TABLE users ADD COLUMN name text;

-- +goose Down
ALTER TABLE users DROP COLUMN name;
```

`sed` replaces the full marker line. If a marker line has options, read them before you convert.

## Check the converted files

`goose validate` parses each file and needs no database. With `-v`, it also shows the number of
statements in each part:

```shell
goose -v -dir migrations validate
```

```text frame="terminal" title="Output"
Type   Txn   Up   Down   Name                        
────   ───   ──   ────   ────                        
sql    ✔     1    1      000001_create_users.sql     
sql    ✔     2    1      000002_create_posts.sql     
sql    ✔     1    1      000003_add_users_name.sql   
```

Look for two problems that `validate` does not report:

- **A statement with semicolons inside**, such as a function body. goose divides it at each
  semicolon at the end of a line, so the count is too high, and `goose up` fails later. Put
  `-- +goose StatementBegin` and `-- +goose StatementEnd` around the statement.
- **A statement that cannot run in a transaction**, such as `CREATE INDEX CONCURRENTLY`. goose runs
  each migration in a transaction, so add `-- +goose NO TRANSACTION` at the top of the file.

## Record the old migrations as applied

The database has the schema of migrations 1 to 3, but no goose version table. Set the connection:

```shell
export GOOSE_DRIVER=postgres
export GOOSE_DBSTRING="postgres://app:secret@localhost:5432/app?sslmode=disable"
export GOOSE_MIGRATION_DIR=migrations
```

Let goose create the table. `goose version` and `goose status` create it when it does not exist:

```shell
goose version
```

```text frame="terminal" title="Output"
2026/12/12 15:36:43 goose: version 0
```

goose created the table and added a row with version 0. Keep that row. It is the marker that
goose adds to each new version table:

```text frame="terminal" title="Output of SELECT * FROM goose_db_version"
 id | version_id | is_applied |           tstamp           
----+------------+------------+----------------------------
  1 |          0 | t          | 2026-12-12 14:36:43.325237
(1 row)
```

Add one row for each old version that is applied in this database. Set `is_applied` to true, and
add the rows from the lowest version to the highest:

```shell
psql "$GOOSE_DBSTRING" -c "INSERT INTO goose_db_version (version_id, is_applied) VALUES (1, true), (2, true), (3, true)"
```

The order is important. The `goose` command reads the current version from the applied row with
the highest `id`, not the highest `version_id`. In a test with the rows in the order 3, 1, 2,
`goose version` showed version 2, and `goose down` reversed `000002_create_posts.sql`.

Now `goose status` shows each old migration as applied:

```text frame="terminal" title="Output of goose status"
2026/12/12 15:36:43     Applied At                  Migration
2026/12/12 15:36:43     =======================================
2026/12/12 15:36:43     Sat Dec 12 14:36:43 2026 -- 000001_create_users.sql
2026/12/12 15:36:43     Sat Dec 12 14:36:43 2026 -- 000002_create_posts.sql
2026/12/12 15:36:43     Sat Dec 12 14:36:43 2026 -- 000003_add_users_name.sql
```

Add a new migration with `goose -s create add_users_bio sql`. `goose up` applies only that one:

```text frame="terminal" title="Output"
2026/12/12 15:36:43 OK   00004_add_users_bio.sql (3.06ms)
2026/12/12 15:36:43 goose: successfully migrated database to version: 4
```

Do these steps for each database: production, staging, and each developer database. Add only the
versions that the old tool applied in that database.

## Alternative: start from one baseline migration

If you do not need the old files, replace them with one migration that creates the current
schema. Write each statement so that it does nothing when the object exists:

```sql title="migrations/00001_baseline.sql"
-- +goose Up
CREATE TABLE IF NOT EXISTS users (
    id    bigserial PRIMARY KEY,
    email text NOT NULL UNIQUE,
    name  text
);

CREATE TABLE IF NOT EXISTS posts (
    id      bigserial PRIMARY KEY,
    user_id bigint NOT NULL REFERENCES users (id),
    title   text NOT NULL
);

CREATE INDEX IF NOT EXISTS posts_user_id_idx ON posts (user_id);

-- +goose Down
-- Nothing to reverse. Do not drop the tables of an existing database.
```

On the existing database, `goose up` changes no table and records version 1. On an empty
database, it creates the schema:

```text frame="terminal" title="Output"
2026/12/12 15:37:02 OK   00001_baseline.sql (2.39ms)
2026/12/12 15:37:02 goose: successfully migrated database to version: 1
```

This method has risks:

- `IF NOT EXISTS` checks only the name. If a table on one database has different columns, goose
  does not tell you. Compare the schema of each database with the baseline before you start.
- The Down part is empty on purpose. With `DROP TABLE` statements, a `goose down` or `goose reset`
  on production removes all your data.

## Related pages

- [How goose works](/goose/concepts/how-goose-works/#the-version-table) explains the version table.
- [SQL migrations](/goose/migrations/sql/) describes the file format.
- [Commands](/goose/reference/commands/) lists `validate`, `status`, and `version`.
