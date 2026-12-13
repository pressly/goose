---
title: Zero-downtime changes
description: Change a Postgres schema while the old version of your application still runs, with small goose migrations in the expand and contract pattern.
---

During a deploy, the old and the new version of your application run at the same time. Each
migration must work with the two versions and must not lock a busy table for long. This page
continues from [Postgres](/goose/databases/postgres/), which covers the basics.

## Expand, then contract

1. **Expand.** Add the new parts: a column, an index, or a constraint. The old code ignores them.
2. **Migrate.** Copy the data, and change the code to use the new parts.
3. **Contract.** In a later release, remove the old parts that no running code uses.

goose applies the migrations of a release before its code starts. So each migration must also work
with the code of the previous release.

The examples run in order on Postgres 17. At the start, `users` has `id`, `name`, and `email`, and
`orders` has `id` and `user_id`. Each table has 50,000 rows. `goose` reads the connection from
[environment variables](/goose/reference/environment-variables/).

## Add a NOT NULL column

The new code finds users by `lower(email)`, so it needs a column `email_lower` that is never
`NULL`. The old code does not write the column, so the change needs two releases.

### Release 1: add the column

Add the column without a constraint. The code of release 1 writes `email_lower` in each row.

```sql title="migrations/00002_add_users_email_lower.sql"
-- +goose Up
SET LOCAL lock_timeout = '5s';
ALTER TABLE users ADD COLUMN email_lower text;

-- +goose Down
SET LOCAL lock_timeout = '5s';
ALTER TABLE users DROP COLUMN email_lower;
```

The `ALTER TABLE` waits for each open transaction on `users`, and new queries wait behind it. The
lock timeout limits this wait. In this run of `goose up`, a long transaction read from `users`:

```text frame="terminal" title="Output"
2026/12/12 15:33:00 goose run: ERROR 00002_add_users_email_lower.sql: failed to run SQL migration: failed to execute SQL query "ALTER TABLE users ADD COLUMN email_lower text;": ERROR: canceling statement due to lock timeout (SQLSTATE 55P03)
```

goose rolled back the migration, so it is still pending. Run `goose up` again later.

### Release 2: fill the column and make it NOT NULL

When no code of release 0 runs, each new row gets a value. Add a `CHECK` constraint as
`NOT VALID`. Postgres then checks new and changed rows, but not the existing rows:

```sql title="migrations/00003_users_email_lower_check.sql"
-- +goose Up
SET LOCAL lock_timeout = '5s';
ALTER TABLE users ADD CONSTRAINT users_email_lower_not_null
    CHECK (email_lower IS NOT NULL) NOT VALID;

-- +goose Down
ALTER TABLE users DROP CONSTRAINT IF EXISTS users_email_lower_not_null;
```

Fill the existing rows in batches. One `UPDATE` of all rows is one long transaction that holds a
lock on each row until it ends. This migration has no transaction, so the `DO` block can commit
after each batch of 10,000 rows:

```sql title="migrations/00004_backfill_users_email_lower.sql"
-- +goose NO TRANSACTION

-- +goose Up
-- +goose StatementBegin
DO $$
DECLARE
    last_id bigint := 0;
    max_id  bigint;
BEGIN
    SELECT max(id) INTO max_id FROM users;
    WHILE last_id < max_id LOOP
        UPDATE users SET email_lower = lower(email)
        WHERE id > last_id AND id <= last_id + 10000
          AND email_lower IS DISTINCT FROM lower(email);
        last_id := last_id + 10000;
        COMMIT;
    END LOOP;
END
$$;
-- +goose StatementEnd

-- +goose Down
-- Nothing to reverse. The column keeps its values.
```

Each batch finds its rows with the primary key. If the migration stops, the committed batches stay
and the next run skips the correct rows. In this run, the 50,000 rows had five batches.

`00005_validate_users_email_lower.sql` runs `VALIDATE CONSTRAINT` in its own transaction. It reads
all rows, but it does not block normal reads and writes. Then `00006` runs `SET NOT NULL` and drops
the `CHECK` constraint. Postgres uses the valid constraint, so it does not read the table again.
With the index from the next section, `goose up` applies five migrations:

```text frame="terminal" title="Output"
2026/12/12 15:33:05 OK   00003_users_email_lower_check.sql (4.46ms)
2026/12/12 15:33:05 OK   00004_backfill_users_email_lower.sql (173.9ms)
2026/12/12 15:33:05 OK   00005_validate_users_email_lower.sql (9.02ms)
2026/12/12 15:33:05 OK   00006_users_email_lower_not_null.sql (2.68ms)
2026/12/12 15:33:05 OK   00007_users_email_lower_index.sql (97.25ms)
2026/12/12 15:33:05 goose: successfully migrated database to version: 7
```

## Add an index

`CREATE INDEX` without `CONCURRENTLY` blocks writes to the table until the index is complete. So
`00007_users_email_lower_index.sql` runs `CREATE INDEX CONCURRENTLY` in a migration with
`-- +goose NO TRANSACTION`, as in [Postgres](/goose/databases/postgres/#create-an-index-without-a-table-lock).

If the build fails, the migration stays pending, and Postgres keeps an index that is not valid.
`SELECT indexrelid::regclass FROM pg_index WHERE NOT indisvalid` finds such indexes. Drop the
index, correct the cause, and run `goose up` again. Do not add `IF NOT EXISTS` to the
statement. Postgres then skips the build because the index exists, and goose records the
migration as applied with an index that is not valid.

## Rename a column

The new code calls the column `full_name` in place of `name`. A rename in one step breaks the old
code. Add a new column, and keep the two columns equal with a trigger.

### Release 3: add the new column

The old code writes `name`, and the new code writes only `full_name`. The trigger copies each
change to the other column:

```sql title="migrations/00008_add_users_full_name.sql"
-- +goose Up
SET LOCAL lock_timeout = '5s';
ALTER TABLE users ADD COLUMN full_name text;

-- +goose StatementBegin
CREATE FUNCTION users_sync_full_name() RETURNS trigger AS $$
BEGIN
    IF TG_OP = 'INSERT' THEN
        NEW.full_name := coalesce(NEW.full_name, NEW.name);
        NEW.name := coalesce(NEW.name, NEW.full_name);
    ELSIF NEW.name IS DISTINCT FROM OLD.name THEN
        NEW.full_name := NEW.name;
    ELSIF NEW.full_name IS DISTINCT FROM OLD.full_name THEN
        NEW.name := NEW.full_name;
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

CREATE TRIGGER users_sync_full_name
BEFORE INSERT OR UPDATE ON users
FOR EACH ROW EXECUTE FUNCTION users_sync_full_name();

-- +goose Down
DROP TRIGGER IF EXISTS users_sync_full_name ON users;
DROP FUNCTION IF EXISTS users_sync_full_name();
ALTER TABLE users DROP COLUMN full_name;
```

Then `00009_backfill_users_full_name.sql` copies `name` to `full_name` in batches, as `00004` does:

```text frame="terminal" title="Output"
2026/12/12 15:33:05 OK   00008_add_users_full_name.sql (4.18ms)
2026/12/12 15:33:06 OK   00009_backfill_users_full_name.sql (438.46ms)
2026/12/12 15:33:06 goose: successfully migrated database to version: 9
```

### Release 4: remove the old column

When no code of release 2 runs, nothing uses `name`. Remove the trigger and the column:

```sql title="migrations/00010_drop_users_name.sql"
-- +goose Up
SET LOCAL lock_timeout = '5s';
DROP TRIGGER users_sync_full_name ON users;
DROP FUNCTION users_sync_full_name();
ALTER TABLE users DROP COLUMN name;

-- +goose Down
SET LOCAL lock_timeout = '5s';
ALTER TABLE users ADD COLUMN name text;
UPDATE users SET name = full_name;
```

## Add a foreign key

A new foreign key checks each existing row. Add it as `NOT VALID` first. The code does not
change, so the two migrations can be in any release:

```sql title="migrations/00011_orders_user_fk.sql"
-- +goose Up
SET LOCAL lock_timeout = '5s';
ALTER TABLE orders ADD CONSTRAINT orders_user_id_fkey
    FOREIGN KEY (user_id) REFERENCES users (id) NOT VALID;

-- +goose Down
ALTER TABLE orders DROP CONSTRAINT orders_user_id_fkey;
```

Then `00012_validate_orders_user_fk.sql` runs `VALIDATE CONSTRAINT`. In this run, one order had no
user, so the validation failed:

```text frame="terminal" title="Output"
2026/12/12 15:33:06 OK   00011_orders_user_fk.sql (3.39ms)
2026/12/12 15:33:06 goose run: ERROR 00012_validate_orders_user_fk.sql: failed to run SQL migration: failed to execute SQL query "ALTER TABLE orders VALIDATE CONSTRAINT orders_user_id_fkey;": ERROR: insert or update on table "orders" violates foreign key constraint "orders_user_id_fkey" (SQLSTATE 23503)
```

`00011` stays applied, so Postgres checks new orders. Correct the old rows and run `goose up` again.

## Related pages

- [Postgres](/goose/databases/postgres/) explains lock timeouts and concurrent indexes.
- [SQL migrations](/goose/migrations/sql/) describes `NO TRANSACTION` and `StatementBegin`.
