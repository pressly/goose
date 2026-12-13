---
title: Locking
description: Use a lock so that only one instance of your application applies migrations at a time, with the Postgres session lock, the Postgres table lock, or the MySQL table lock.
---

When your application applies its migrations at startup, two instances that start together can
apply the same migration. A lock makes one instance apply the migrations while the others wait.
This page shows the three locks of goose and how to choose one.

## Why two instances need a lock

Each instance reads the version table, finds the pending migrations, and applies them. Without a
lock, two instances can find the same pending migration. This is the output of the program on this
page without a lock. Both instances started at the same time, and instance 1 tried to apply
migration 2 a second time:

```text frame="terminal" title="Output"
15:35:11 instance-2: apply migrations
15:35:11 instance-1: apply migrations
15:35:16 instance-2: OK    up 00001_create_users.sql (2.96ms)
15:35:16 instance-2: OK    up 00002_slow_backfill.sql (5.03s)
15:35:16 instance-2: done, applied 2 migrations
15:35:17 instance-1: partial migration error (type:sql,version:2): ERROR: column "email" of relation "users" already exists (SQLSTATE 42701)
```

## The goose command has no lock

The `goose` command does not use a lock. If you run it from a deploy pipeline, run one deploy at a
time. See [On deploy](/goose/run/deploy/).

Locks are a feature of the library. The package is `github.com/pressly/goose/v3/lock`:

| Lock | Constructor | Provider option | Database |
| --- | --- | --- | --- |
| Session lock | `lock.NewPostgresSessionLocker` | `goose.WithSessionLocker` | Postgres |
| Table lock | `lock.NewPostgresTableLocker` | `goose.WithLocker` | Postgres |
| Table lock | `lock.NewMySQLTableLocker` | `goose.WithLocker` | MySQL |

Give a provider one lock only. `WithSessionLocker` and `WithLocker` together give an error. The
provider takes the lock in `Up`, `UpByOne`, `UpTo`, `Down`, `DownTo`, `ApplyVersion`, `Status`,
and `GetDBVersion`. `HasPending` and `GetVersions` do not take the lock, so they do not wait.

## Example: two instances with a session lock

This program applies the migrations in the `migrations` directory with a Postgres session lock:

```go title="main.go"
package main

import (
	"context"
	"database/sql"
	"log"
	"os"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	"github.com/pressly/goose/v3/lock"
)

func main() {
	ctx := context.Background()
	// The first argument names the instance in the log.
	log.SetFlags(log.Ltime | log.Lmsgprefix)
	log.SetPrefix(os.Args[1] + ": ")

	db, err := sql.Open("pgx", os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	locker, err := lock.NewPostgresSessionLocker()
	if err != nil {
		log.Fatal(err)
	}

	provider, err := goose.NewProvider(
		goose.DialectPostgres,
		db,
		os.DirFS("migrations"),
		goose.WithSessionLocker(locker),
	)
	if err != nil {
		log.Fatal(err)
	}

	log.Println("apply migrations")
	results, err := provider.Up(ctx)
	if err != nil {
		log.Fatal(err)
	}
	for _, r := range results {
		log.Println(r)
	}
	log.Printf("done, applied %d migrations", len(results))
}
```

The first migration creates the `users` table. The second migration is slow on purpose:

```sql title="migrations/00002_slow_backfill.sql"
-- +goose Up
SELECT pg_sleep(5);
ALTER TABLE users ADD COLUMN email text;

-- +goose Down
ALTER TABLE users DROP COLUMN email;
```

Start two instances at the same time:

```shell
export DATABASE_URL="postgres://app:secret@localhost:5432/app?sslmode=disable"
go build -o myapp .
./myapp instance-1 & ./myapp instance-2 & wait
```

```text frame="terminal" title="Output"
15:35:04 instance-1: apply migrations
15:35:04 instance-2: apply migrations
15:35:09 instance-2: OK    up 00001_create_users.sql (2.35ms)
15:35:09 instance-2: OK    up 00002_slow_backfill.sql (5.01s)
15:35:09 instance-2: done, applied 2 migrations
15:35:10 instance-1: done, applied 0 migrations
```

Instance 2 got the lock and applied both migrations. Instance 1 waited for the lock, then found no
pending migrations. The version table has versions 1 and 2 one time each.

## Session lock

The session lock calls `pg_try_advisory_lock` on one database connection. The provider keeps that
connection for the full run and releases the lock at the end. The lock needs no table.

If the process stops, Postgres ends its session and releases the lock. In a test, the second
instance got the lock 5 seconds after the first instance was killed.

| Setting | Default | Option |
| --- | --- | --- |
| Lock ID | `4097083626` | `lock.WithLockID(id)` |
| Lock attempts | Each 5 seconds, 60 retries (5 minutes) | `lock.WithLockTimeout(seconds, retries)` |
| Unlock attempts | Each 2 seconds, 30 retries (1 minute) | `lock.WithUnlockTimeout(seconds, retries)` |

If your migrations take longer than 5 minutes, increase the retries. When the retries are used up,
`Up` returns an error. To see the holder of the lock, look in `pg_locks` for `locktype = 'advisory'`.

## Table lock

The table lock keeps one row in the table `goose_lock`. goose creates the table if it does not
exist. To use it, change two lines of the program:

```go
locker, err := lock.NewPostgresTableLocker()
// ...
goose.WithLocker(locker),
```

With the table lock, the test gives the same result: one instance applies both migrations, and
the other instance waits and applies none.

The instance that holds the lock sets a lease on the row and renews it at each heartbeat. If the
instance stops, the row stays locked until the lease expires. In a test with the default values,
the second instance started to apply the migrations 34 seconds after the first instance was killed.

| Setting | Default | Option |
| --- | --- | --- |
| Table name | `goose_lock` | `lock.WithTableName(name)` |
| Lock ID | `4097083626` | `lock.WithTableLockID(id)` |
| Lease | 30 seconds | `lock.WithTableLeaseDuration(d)` |
| Heartbeat | 5 seconds | `lock.WithTableHeartbeatInterval(d)` |
| Lock attempts | Each 5 seconds (plus or minus 25%), 60 retries | `lock.WithTableLockTimeout(d, retries)` |
| Unlock attempts | Each 2 seconds (plus or minus 25%), 30 retries | `lock.WithTableUnlockTimeout(d, retries)` |

`lock.WithTableLogger` sets a `*slog.Logger`. The default logger writes only errors to standard
error. `lock.WithTableRetryPolicy` sets a function that decides which database errors to retry.

## MySQL table lock

The MySQL lock works like the Postgres table lock and has the same options. Use
`lock.NewMySQLTableLocker()` with `goose.DialectMySQL`. With the same test against MySQL 8.4, one
instance applied both migrations, and the other instance waited and applied none.

:::caution
Add `parseTime=true` to the MySQL connection string, for example
`app:secret@tcp(localhost:3306)/app?parseTime=true`. Without it, no instance gets the lock. Each
instance retries until the lock timeout, which is 5 minutes by default, and then fails:

```text
failed to initialize: acquire lock 4097083626 after retries: acquire retryable lock: acquire lock 4097083626: sql: Scan error on column index 1, name "lease_expires_at": unsupported Scan, storing driver.Value type []uint8 into type *time.Time
```
:::

## Choose a lock

- **Use the session lock** on Postgres when each instance has its own connection to the database.
  A stopped instance releases the lock quickly.
- **Use the table lock** when a connection pooler in transaction mode, such as PgBouncer, is between
  the application and Postgres. The session lock needs one connection for the full run, and such a
  pooler can give each transaction a different server connection.
- **Use the MySQL table lock** on MySQL.

## Connection pool limits

Do not set the maximum number of open connections to 1 when you use a lock. With the session lock,
the lock holds one connection. A Go migration without a transaction needs a
second connection. goose finds this before it applies a migration and returns an error:

```text frame="terminal" title="Output"
15:25:53 failed to prepare migration (type:go,version:3): potential deadlock detected: cannot run Go migration without a transaction when max open connections set to 1
```

With the table lock, the provider holds one connection while the lock uses a different one. With a
limit of 1, `Up` waits until its context is canceled. goose gives no error for this case.

## Related pages

- [Embedded in a Go binary](/goose/run/embed/) shows how to apply migrations at startup.
- [On deploy](/goose/run/deploy/) compares the places where migrations can run.
- [Postgres](/goose/databases/postgres/) covers other Postgres topics.
