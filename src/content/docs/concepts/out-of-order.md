---
title: Out-of-order migrations
description: Why a migration can have a lower version than the database version, how goose handles it by default, and how to apply it with -allow-missing.
---

A migration is out of order when its version is lower than the database version and it is not
applied. goose calls it a missing migration. This page shows why it occurs, what goose does by
default, and what changes when you allow it.

The examples use SQLite and these environment variables:

```shell
export GOOSE_DRIVER=sqlite3
export GOOSE_DBSTRING=app.db
export GOOSE_MIGRATION_DIR=migrations
```

## How a migration arrives out of order

Timestamp versions record when a developer created the file, not when the file was merged. Two
branches can merge in a different order:

1. On December 2, Ana creates `20261202090000_add_email.sql` on her branch.
2. On December 3, Ben creates `20261203090000_create_posts.sql` on his branch.
3. Ben merges first, and the deploy applies his migration.
4. Ana merges later. Her migration now has a lower version than the database version.

The database has applied versions `20261201090000` and `20261203090000`. Now the files
`20261202090000_add_email.sql` and `20261204090000_add_post_title.sql` arrive:

```shell
goose status
```

```text frame="terminal" title="Output"
2026/12/12 15:26:58     Applied At                  Migration
2026/12/12 15:26:58     =======================================
2026/12/12 15:26:58     Sat Dec 12 14:26:56 2026 -- 20261201090000_create_users.sql
2026/12/12 15:26:58     Pending                  -- 20261202090000_add_email.sql
2026/12/12 15:26:58     Sat Dec 12 14:26:56 2026 -- 20261203090000_create_posts.sql
2026/12/12 15:26:58     Pending                  -- 20261204090000_add_post_title.sql
```

## The default: goose stops

By default, `goose up` stops when it finds a missing migration. It applies nothing. It does not
apply the new migration `20261204090000` either:

```shell
goose up
```

```text frame="terminal" title="Output"
2026/12/12 15:26:58 goose run: error: found 1 missing migrations before current version 20261203090000:
	version 20261202090000: migrations/20261202090000_add_email.sql
```

The error tells you that this database applies the migrations in an order that is different from
the order of the files. The migration on Ana's branch was written and tested before the posts
table existed. Look at the two migrations before you continue.

## Apply missing migrations

Add the `-allow-missing` flag to apply the missing migrations:

```shell
goose -allow-missing up
```

```text frame="terminal" title="Output"
2026/12/12 15:26:58 OK   20261202090000_add_email.sql (623.17µs)
2026/12/12 15:26:58 OK   20261204090000_add_post_title.sql (462.83µs)
2026/12/12 15:26:58 goose: successfully migrated database to version: 20261204090000
```

goose applies the missing migrations first, from the lowest version to the highest. Then it
applies the new migrations, also from the lowest version to the highest.

The version table records the order in which goose applied the migrations. The `id` column shows
this order:

```shell
sqlite3 -header -column app.db "SELECT id, version_id FROM goose_db_version"
```

```text frame="terminal" title="Output"
id    version_id
--  --------------
 1               0
 2  20261201090000
 3  20261203090000
 4  20261202090000
 5  20261204090000
```

### From the library

With the [Provider](/goose/reference/provider/), use the `goose.WithAllowOutofOrder` option. This
program turns the option on only when an environment variable asks for it:

```go title="main.go"
package main

import (
	"context"
	"database/sql"
	"log"
	"os"

	"github.com/pressly/goose/v3"
	_ "modernc.org/sqlite"
)

func main() {
	ctx := context.Background()

	db, err := sql.Open("sqlite", "app.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	provider, err := goose.NewProvider(goose.DialectSQLite3, db, os.DirFS("migrations"),
		goose.WithAllowOutofOrder(os.Getenv("ALLOW_OUT_OF_ORDER") == "true"),
	)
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
}
```

```shell
go run .
ALLOW_OUT_OF_ORDER=true go run .
```

```text frame="terminal" title="Output"
2026/12/12 15:26:59 detected 1 missing (out-of-order) migration lower than database version (20261203090000): version 20261202090000
exit status 1
2026/12/12 15:26:59 OK    up 20261202090000_add_email.sql (545.92µs)
2026/12/12 15:26:59 OK    up 20261204090000_add_post_title.sql (470.29µs)
```

The provider applies the migrations in the same order as the `goose` command.

## Status, version, and down after an out-of-order apply

`goose status` lists the files in version order. It does not show the order of apply:

```text frame="terminal" title="Output of goose status"
2026/12/12 15:26:58     Applied At                  Migration
2026/12/12 15:26:58     =======================================
2026/12/12 15:26:58     Sat Dec 12 14:26:56 2026 -- 20261201090000_create_users.sql
2026/12/12 15:26:58     Sat Dec 12 14:26:58 2026 -- 20261202090000_add_email.sql
2026/12/12 15:26:58     Sat Dec 12 14:26:56 2026 -- 20261203090000_create_posts.sql
2026/12/12 15:26:58     Sat Dec 12 14:26:58 2026 -- 20261204090000_add_post_title.sql
```

`goose down` reverses the migration that goose applied last, not the migration with the highest
version. Each run of `goose down` goes back one row in the version table. This sequence runs
`goose down` and then `goose version`, three times:

```text frame="terminal" title="Output"
2026/12/12 15:26:59 OK   20261204090000_add_post_title.sql (753.42µs)
2026/12/12 15:26:59 goose: version 20261202090000
2026/12/12 15:26:59 OK   20261202090000_add_email.sql (2.41ms)
2026/12/12 15:26:59 goose: version 20261203090000
2026/12/12 15:26:59 OK   20261203090000_create_posts.sql (667.29µs)
2026/12/12 15:26:59 goose: version 20261201090000
```

The second `goose down` reversed `20261202090000_add_email.sql`, although
`20261203090000_create_posts.sql` has a higher version. The Provider methods `Down` and `DownTo`
use the same order.

`goose version` prints the version of the migration that goose applied last. After an
out-of-order apply, this is not always the highest applied version. In the output above, it
printed `20261202090000` while `20261203090000` was still applied. The Provider method
`GetDBVersion` returns the highest applied version.

## Prevent out-of-order migrations

Use the hybrid workflow from [Versioning](/goose/concepts/versioning/#timestamps-in-development-sequential-versions-in-a-release):

- Create migrations with timestamp versions on your branch.
- Run `goose fix` after the merge, before the release. Each merged migration then gets the next
  sequential number, in the order of the merges.
- Before you merge, update your branch from the main branch. Run your migrations on a database
  that has the migrations of the main branch.

## When to allow out-of-order migrations

Allow them when the missing migration does not depend on the migrations that were applied after
its version. For example, a migration that adds a column to `users` does not depend on a
migration that creates `posts`.

Do not allow them when the order changes the result. For example, one migration renames a column
and the missing migration writes to the old column name.

Keep the flag off in your default deploy. When `goose up` stops, look at the missing migration.
Then apply it once with `-allow-missing`, or give it a new version that is higher than the
database version.

## Related pages

- [Versioning](/goose/concepts/versioning/) explains timestamp versions and `goose fix`.
- [In CI](/goose/run/ci/) shows how to apply migrations in a deploy job.
- [Commands](/goose/reference/commands/) lists the `-allow-missing` flag.
