---
title: Provider
description: Reference for the goose library. goose.NewProvider, each Provider method with real results, the error values, and all provider options.
---

The [`Provider`](https://pkg.go.dev/github.com/pressly/goose/v3#Provider) type is the entry point
of the goose library. A provider holds a database, a set of migrations, and its options. It has
no global state, so one program can have more than one provider.

For a complete program, see [Embedded in a Go binary](/goose/run/embed/).

## Create a provider

```go
func NewProvider(
    dialect Dialect,
    db *sql.DB,
    fsys fs.FS,
    opts ...ProviderOption,
) (*Provider, error)
```

| Argument | Function |
| --- | --- |
| `dialect` | The SQL dialect of the database, for example `goose.DialectPostgres`. See [Dialects](#dialects). |
| `db` | The database. You open it with the driver that you prefer. The driver must agree with the dialect. |
| `fsys` | The file system that has the migration files at its root. Use `os.DirFS("migrations")`, or an `embed.FS` with `fs.Sub`. Use `nil` when all migrations are Go functions. |
| `opts` | Zero or more [options](#options). |

```go
provider, err := goose.NewProvider(goose.DialectSQLite3, db, os.DirFS("migrations"))
```

`NewProvider` finds the migration files and reads their versions. It returns
`goose.ErrNoMigrations` when it finds no migrations.

The examples on this page use a provider with three SQL migrations and a new SQLite database.

## Methods

| Method | Function |
| --- | --- |
| [`Up`](#up) | Apply all pending migrations. |
| [`UpByOne`](#upbyone) | Apply the next pending migration. |
| [`UpTo`](#upto) | Apply pending migrations up to a version. |
| [`ApplyVersion`](#applyversion) | Apply or reverse exactly one version. |
| [`Down`](#down) | Reverse the last applied migration. |
| [`DownTo`](#downto) | Reverse migrations down to a version. |
| [`Status`](#status) | Return the state of each migration. |
| [`HasPending`](#haspending) | Report if there are pending migrations. |
| [`GetVersions`](#getversions) | Return the database version and the highest file version. |
| [`GetDBVersion`](#getdbversion) | Return the database version. |
| [`ListSources`](#listsources) | Return the migrations that the provider found. |
| [`Ping`](#ping-and-close) and [`Close`](#ping-and-close) | Check and close the database connection. |

Each method that touches the database takes a `context.Context` as its first argument.

### Up

```go
func (p *Provider) Up(ctx context.Context) ([]*MigrationResult, error)
```

Apply all pending migrations. The method returns one result for each migration that it applied.
When there are no pending migrations, it returns an empty list and no error.

```go
results, err := provider.Up(ctx)
for _, r := range results {
	fmt.Println(r)
}
```

```text frame="terminal" title="Output"
OK    up 00003_create_posts.sql (491.5µs)
```

### UpByOne

```go
func (p *Provider) UpByOne(ctx context.Context) (*MigrationResult, error)
```

Apply the next pending migration. When there is no pending migration, the method returns
`goose.ErrNoNextVersion`.

```text frame="terminal" title="Output"
OK    up 00001_create_users.sql (554.21µs)
```

### UpTo

```go
func (p *Provider) UpTo(ctx context.Context, version int64) ([]*MigrationResult, error)
```

Apply pending migrations up to and including `version`.

### ApplyVersion

```go
func (p *Provider) ApplyVersion(ctx context.Context, version int64, direction bool) (*MigrationResult, error)
```

Apply (`direction` is `true`) or reverse (`direction` is `false`) exactly one migration. The
method does not look at the other migrations.

| Condition | Error |
| --- | --- |
| No migration has this version. | `goose.ErrVersionNotFound` |
| `direction` is `true` and the migration is applied. | `goose.ErrAlreadyApplied` |
| `direction` is `false` and the migration is not applied. | `goose.ErrNotApplied` |

### Down

```go
func (p *Provider) Down(ctx context.Context) (*MigrationResult, error)
```

Reverse the migration that goose applied last. When no migration is applied, the method returns
`goose.ErrNoNextVersion`.

```text frame="terminal" title="Output"
OK    down 00003_create_posts.sql (388.21µs)
```

### DownTo

```go
func (p *Provider) DownTo(ctx context.Context, version int64) ([]*MigrationResult, error)
```

Reverse migrations until the database is at `version`. The migration with that version stays
applied. `DownTo(ctx, 0)` reverses all migrations.

```text frame="terminal" title="Output of DownTo(ctx, 0)"
OK    down 00002_add_email.sql (484.63µs)
OK    down 00001_create_users.sql (685.58µs)
```

`Down` and `DownTo` reverse migrations in the opposite order of their application. This is
different from the version order only after an
[out-of-order](/goose/concepts/out-of-order/) apply.

### Status

```go
func (p *Provider) Status(ctx context.Context) ([]*MigrationStatus, error)
```

Return one item for each migration, in version order. The `State` of an item is
`goose.StateApplied` or `goose.StatePending`.

```go
statuses, err := provider.Status(ctx)
for _, s := range statuses {
	fmt.Println(s.Source.Version, s.State, s.Source.Path)
}
```

```text frame="terminal" title="Output"
1 applied 00001_create_users.sql
2 applied 00002_add_email.sql
3 pending 00003_create_posts.sql
```

### HasPending

```go
func (p *Provider) HasPending(ctx context.Context) (bool, error)
```

Return `true` when there is a minimum of one pending migration. Use it in a health check or to
decide if a deploy needs a migration step. The method does not use the lock, so it never waits.

### GetVersions

```go
func (p *Provider) GetVersions(ctx context.Context) (current, target int64, err error)
```

Return the database version (`current`) and the highest version in the migrations (`target`).
For a new database with three migrations, the result is `0` and `3`. The method does not use the
lock.

### GetDBVersion

```go
func (p *Provider) GetDBVersion(ctx context.Context) (int64, error)
```

Return the highest applied version. The result is `0` when no migration is applied. After an
[out-of-order](/goose/concepts/out-of-order/) apply, `goose version` of the CLI can print a lower
version, because it prints the version that goose applied last.

### ListSources

```go
func (p *Provider) ListSources() []*Source
```

Return the migrations that the provider found, in version order. This method does not use the
database.

```go
for _, s := range provider.ListSources() {
	fmt.Println(s.Version, s.Type, s.Path)
}
```

```text frame="terminal" title="Output"
1 sql 00001_create_users.sql
2 sql 00002_add_email.sql
3 sql 00003_create_posts.sql
```

### Ping and Close

```go
func (p *Provider) Ping(ctx context.Context) error
func (p *Provider) Close() error
```

`Ping` checks the connection. `Close` closes the `*sql.DB` that you gave to `NewProvider`.

## Results

`Up`, `UpTo`, `Down`, and the other methods that run migrations return
[`MigrationResult`](https://pkg.go.dev/github.com/pressly/goose/v3#MigrationResult) values:

```go
type MigrationResult struct {
	Source    *Source       // Type, Path, and Version of the migration.
	Duration  time.Duration
	Direction string        // "up" or "down".
	Empty     bool          // The migration had nothing to run.
	Error     error         // Set only when the migration failed.
}
```

A result prints as one line, for example `OK    up 00001_create_users.sql (554.21µs)`. The first
word is `EMPTY` when the migration had no statements for that direction.

## Errors

Compare errors with `errors.Is`:

| Error | Message | Returned by |
| --- | --- | --- |
| `goose.ErrNoMigrations` | `no migrations found` | `NewProvider` |
| `goose.ErrNoNextVersion` | `no next version found` | `UpByOne`, `Down` |
| `goose.ErrVersionNotFound` | `version not found` | `ApplyVersion` |
| `goose.ErrAlreadyApplied` | `migration already applied` | `ApplyVersion` |
| `goose.ErrNotApplied` | `migration not applied` | `ApplyVersion` |

When a migration fails during `Up`, the error is a
[`*goose.PartialError`](https://pkg.go.dev/github.com/pressly/goose/v3#PartialError). It tells
you which migrations goose applied before the failure, and which migration failed:

```go
_, err := provider.Up(ctx)

var partial *goose.PartialError
if errors.As(err, &partial) {
	fmt.Println("applied:", len(partial.Applied))
	for _, r := range partial.Applied {
		fmt.Println(" ", r)
	}
	fmt.Println("failed:", partial.Failed.Source.Path)
	fmt.Println("cause:", partial.Err)
}
fmt.Println("error:", err)
```

```text frame="terminal" title="Output"
applied: 1
  OK    up 00001_create_users.sql (352.25µs)
failed: 00002_bad.sql
cause: SQL logic error: no such table: missing (1)
error: partial migration error (type:sql,version:2): SQL logic error: no such table: missing (1)
```

The migrations in `Applied` stay applied. See [Transactions](/goose/concepts/transactions/).

## Options

Give options as the last arguments of `NewProvider`.

| Option | Function |
| --- | --- |
| `WithTableName(name string)` | The name of the version table. The default is `goose_db_version`. |
| `WithAllowOutofOrder(b bool)` | Apply [migrations that arrive out of order](/goose/concepts/out-of-order/). The default is an error. |
| `WithDisableVersioning(b bool)` | Run migrations and do not use the version table. See [Seed data](/goose/migrations/seed-data/). |
| `WithSessionLocker(locker lock.SessionLocker)` | Use a session lock, so that one instance applies migrations at a time. See [Locking](/goose/run/locking/). |
| `WithLocker(locker lock.Locker)` | Use a table lock. You cannot use it together with `WithSessionLocker`. |
| `WithGoMigrations(migrations ...*Migration)` | Add Go migrations that you made with `goose.NewGoMigration`. See [Go migrations](/goose/migrations/go/). |
| `WithDisableGlobalRegistry(b bool)` | Do not read the Go migrations that `init` functions registered with `goose.AddMigrationContext`. |
| `WithExcludeNames(excludes []string)` | Ignore the migration files with these file names. |
| `WithExcludeVersions(versions []int64)` | Ignore the migrations with these versions. |
| `WithVerbose(b bool)` | Log each statement and each result. |
| `WithLogger(l Logger)` | Send the log to your logger. You cannot use it together with `WithSlog`. |
| `WithSlog(logger *slog.Logger)` | Send a structured log to a `*slog.Logger`. |
| `WithStore(store database.Store)` | Use your own store. The dialect must be `goose.DialectCustom`. See [Custom store](/goose/reference/custom-store/). |
| `WithIsolateDDL(b bool)` | Run no migration in a transaction, for databases such as Aurora DSQL that cannot mix schema statements and data statements in one transaction. See [Transactions](/goose/concepts/transactions/#databases-that-cannot-mix-schema-and-data-statements). |

### Logs

A provider logs nothing by default. With `goose.WithVerbose(true)`, it logs each statement and
each result:

```text frame="terminal" title="Output"
2026/12/12 15:21:31 goose: Executing statement: ALTER TABLE users ADD COLUMN email TEXT;
2026/12/12 15:21:31 goose: OK    up 00002_add_email.sql (367.42µs)
```

Add `goose.WithSlog` to get the same log with attributes:

```go
logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

provider, err := goose.NewProvider(goose.DialectSQLite3, db, os.DirFS("migrations"),
	goose.WithVerbose(true),
	goose.WithSlog(logger),
)
```

```text frame="terminal" title="Output"
time=2026-12-12T15:21:31.389+01:00 level=INFO msg="executing statement" logger=goose direction=down source=00002_add_email.sql statement="ALTER TABLE users DROP COLUMN email;" type=sql version=2
time=2026-12-12T15:21:31.389+01:00 level=INFO msg="migration completed" logger=goose direction=down duration_seconds=0.000490042 source=00002_add_email.sql state=applied type=sql version=2
```

## Dialects

| Constant | Database |
| --- | --- |
| `goose.DialectPostgres` | PostgreSQL |
| `goose.DialectMySQL` | MySQL and MariaDB |
| `goose.DialectSQLite3` | SQLite |
| `goose.DialectClickHouse` | ClickHouse |
| `goose.DialectMSSQL` | Microsoft SQL Server |
| `goose.DialectRedshift` | Amazon Redshift |
| `goose.DialectTiDB` | TiDB |
| `goose.DialectStarrocks` | StarRocks |
| `goose.DialectTurso` | Turso |
| `goose.DialectYdB` | YDB |
| `goose.DialectSpanner` | Google Cloud Spanner |
| `goose.DialectAuroraDSQL` | Amazon Aurora DSQL |
| `goose.DialectVertica` | Vertica. Deprecated. |
| `goose.DialectCustom` | Your own store, with `WithStore`. |

See [More databases](/goose/databases/more/) for notes on each database.

## Related pages

- [Embedded in a Go binary](/goose/run/embed/) builds a program with a provider.
- [Go migrations](/goose/migrations/go/) shows how to register Go functions.
- [Go package reference](https://pkg.go.dev/github.com/pressly/goose/v3) has the full API.
