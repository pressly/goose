---
title: Embedded in a Go binary
description: Embed SQL migration files in your Go program with go:embed and apply them at startup with the goose provider.
---

You can put your migration files inside your Go binary. The program then applies its own
migrations when it starts. You deploy one file, and the schema always agrees with the code.

This page builds a small program that does this. It uses SQLite, so you can run it with no
database server.

## The layout

```text
myapp/
  go.mod
  main.go
  migrations/
    00001_create_users.sql
    00002_add_email.sql
```

```sql title="migrations/00001_create_users.sql"
-- +goose Up
CREATE TABLE users (
    id   INTEGER PRIMARY KEY,
    name TEXT NOT NULL
);

-- +goose Down
DROP TABLE users;
```

```sql title="migrations/00002_add_email.sql"
-- +goose Up
ALTER TABLE users ADD COLUMN email TEXT;

-- +goose Down
ALTER TABLE users DROP COLUMN email;
```

## The program

```go title="main.go"
package main

import (
	"context"
	"database/sql"
	"embed"
	"io/fs"
	"log"

	"github.com/pressly/goose/v3"
	_ "modernc.org/sqlite"
)

//go:embed migrations/*.sql
var embedded embed.FS

func main() {
	ctx := context.Background()

	db, err := sql.Open("sqlite", "app.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	// The provider expects the migration files at the root of the file system.
	migrations, err := fs.Sub(embedded, "migrations")
	if err != nil {
		log.Fatal(err)
	}

	provider, err := goose.NewProvider(goose.DialectSQLite3, db, migrations)
	if err != nil {
		log.Fatal(err)
	}

	results, err := provider.Up(ctx)
	if err != nil {
		log.Fatal(err)
	}
	for _, r := range results {
		log.Println(r)
	}

	version, err := provider.GetDBVersion(ctx)
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("database version: %d", version)
}
```

The program has four parts:

1. **Embed the files.** The `//go:embed migrations/*.sql` line tells the Go compiler to copy the
   SQL files into the binary. The `embedded` variable gives access to them.
2. **Select the directory.** The embedded file system has a `migrations` directory at its root.
   `fs.Sub` returns a file system that starts inside that directory.
3. **Create the provider.** `goose.NewProvider` takes the dialect, the database, and the file
   system. It finds the migration files and reads their version numbers.
4. **Apply the migrations.** `provider.Up` applies each pending migration and returns one result
   for each.

You open the database with the driver that you prefer. goose uses the `*sql.DB` that you give it.
Make sure that the dialect agrees with the driver.

## Run it

```shell
go build -o myapp .
./myapp
```

```text frame="terminal" title="Output"
2026/12/12 15:05:04 OK    up 00001_create_users.sql (472.46µs)
2026/12/12 15:05:04 OK    up 00002_add_email.sql (442.58µs)
2026/12/12 15:05:04 database version: 2
```

Run it again. There are no pending migrations, so `Up` returns no results:

```text frame="terminal" title="Output"
2026/12/12 15:05:04 database version: 2
```

The binary does not need the `migrations` directory when it runs. You can copy `myapp` to an
empty directory on a different computer, and it applies the same migrations.

## Use the CLI on the same migrations

The embedded files are also normal files in your repository. Use the `goose` command on them
during development:

```shell
goose -dir migrations sqlite3 app.db status
```

```text frame="terminal" title="Output of goose status"
2026/12/12 15:05:04     Applied At                  Migration
2026/12/12 15:05:04     =======================================
2026/12/12 15:05:04     Sat Dec 12 14:05:04 2026 -- 00001_create_users.sql
2026/12/12 15:05:04     Sat Dec 12 14:05:04 2026 -- 00002_add_email.sql
```

The CLI and the library use the same version table, so they always agree.

## More than one instance

If two instances of your program start at the same time, the two can try to apply the same
migration. Give the provider a lock, and only one instance applies migrations at a time. The
others wait.

For Postgres, use a session lock:

```go
locker, err := lock.NewPostgresSessionLocker()
if err != nil {
	log.Fatal(err)
}

provider, err := goose.NewProvider(
	goose.DialectPostgres,
	db,
	migrations,
	goose.WithSessionLocker(locker),
)
```

The `lock` package is `github.com/pressly/goose/v3/lock`. See [Locking](/goose/run/locking/) for
the lock types and their options.

## When not to migrate at startup

Migration at startup is simple, and it is a good default for one service with one database. Use a
separate step in these conditions:

- **The migration takes a long time.** A slow migration delays the start of each instance, and a
  health check can stop the instance before the migration completes.
- **The application must not change the schema.** In some systems, the application user has no
  permission to create or change tables.
- **You want a review step.** A separate job lets you see and approve the result before the new
  code starts.

For a separate step, see [On deploy](/goose/run/deploy/).

## Related pages

- [Provider](/goose/reference/provider/) lists all methods, such as `Status`, `UpTo`, and `Down`.
- [Go migrations](/goose/migrations/go/) shows how to add Go functions to the same program.
