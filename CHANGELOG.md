# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/), and this project
adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Changed

- Update dependencies. `modernc.org/libc` now matches the version `modernc.org/sqlite` requires
  (#1150)
- **Breaking:** Goose rejects misplaced markers such as `-- Down +goose` and
  `-- ENVSUB ON +goose`. The error shows the correct annotation. Extra pairs of dashes
  still leave annotations such as `-- -- +goose Down` active (#1210).

### Fixed

- `goose init` now quotes annotation examples so that the generated migration passes
  `validate` and `up`. In older files, remove the explanatory comments or put double quotes
  around each example, as in `-- See "+goose Up" below.` (#1137, #1209, #1210)

### Fixed

- `goose validate` works with more project layouts:
  - Custom binaries can run it with `goose.Run` and `goose.RunContext`. Each Go migration file
    must be registered. `goose DRIVER DBSTRING validate` ignores the driver and connection string,
    and no longer fails with "no such command" (#807)
  - It accepts Go migration files that call `goose.NewGoMigration`, for the Provider with
    `goose.WithGoMigrations`. Before, it failed with "no init function". `goose.NewProvider`
    checks the arguments of the call when the application starts.
  - In a directory, it skips `*_test.go` files and Go files without a version prefix, such as
    `helpers.go`. A file such as `0002-users.go` that calls `goose.AddMigrationContext` (or another
    function that takes the version from the filename) in `init` is still an error.
- The Provider returns an error for a Go migration registered from a file without a valid version
  prefix, such as `0002-users.go`. Before, it listed the migration as version 0, and `Up` did not
  apply it unless versioning was disabled. The legacy API already returns this error.
- Duplicate migration versions return an error instead of a panic, and `goose validate` reports
  them (#1203)

### Removed

- **Breaking:** remove `pkg/dockermanage`. Use
  [`github.com/pressly/dockermanage`](https://github.com/pressly/dockermanage) instead (#1188)

## [v3.30.2] - 2026-11-25

### Changed

- Remove the `github.com/sethvargo/go-retry` dependency

## [v3.30.1] - 2026-11-12

### Changed

- `+goose ENVSUB ON`: support more shell expansions, such as `${VAR:?message}`, `${VAR:+word}`,
  and `${#VAR}`. A `$` that does not start a variable name, such as `$1`, is now kept as-is
  instead of an error (#1174)

### Fixed

- Build failure when `github.com/mfridman/interpolate` is upgraded to v0.2.0, for example with
  `go get -u` (#1176)
- Lock: fix an edge case where a long-lived locker could stop waiting for a held lock and fail
  immediately. Programs that migrate once at startup were not affected (#1173)

## [v3.30.0] - 2026-11-10

### Added

- Container image at `ghcr.io/pressly/goose` for `linux/amd64` and `linux/arm64`, published on
  each release. The image is based on distroless static, runs as a nonroot user, and supports
  `.sql` migrations only (#1093)

### Changed

- Various dependency upgrades
- SQL parser: reduce memory use when parsing migration files, and make parsing much faster when
  the race detector is on (#1155, #1156)

### Fixed

- CLI: `goose validate` failed on Go migrations that register an inlined function (#1110)
- Provider: SQL-only migrations with unpadded versions (`1_`, `2_`, `10_`) were sorted by
  filename instead of version. This affected `ListSources` and `GetVersions`, as well as `Up`
  when versioning was disabled (#1124)

## [v3.29.0] - 2026-10-11

### Added

- Support [environ credentials](https://github.com/ydb-platform/ydb-go-sdk-auth-environ#auth-environment-variables)
  for YDB using connection string parameter `use_env_credentials`.

### Changed

- Various dependency upgrades

## [v3.28.0] - 2026-09-02

### Added

- CLI: `azuresql` driver for Azure SQL with Microsoft Entra ID (Azure AD) authentication via
  `fedauth` connection string parameters, e.g.
  `goose azuresql "sqlserver://host?database=mydb&fedauth=ActiveDirectoryDefault" status`.
  Excluded when building with the `no_mssql` or `no_azuresql` tags (#1109)
- MySQL/MariaDB table-based `Locker` via `lock.NewMySQLTableLocker`, the MySQL counterpart to the
  Postgres table locker from #993, accepting the same `TableLockerOption` set (#1075)

### Changed

- **Minimum Go version is now 1.26**
- ClickHouse: new `goose_db_version` tables are created with `ORDER BY (version_id)` instead of
  `ORDER BY (date)`. Existing tables are unchanged (#1085)
- MySQL/TiDB: the `tstamp` column is now `DATETIME` instead of `TIMESTAMP`, which is capped at
  2038-01-19 (#1053). Only newly created tables are affected; existing tables can be updated with:

  ```sql
  ALTER TABLE goose_db_version MODIFY tstamp datetime NULL DEFAULT CURRENT_TIMESTAMP;
  ```

- Various dependency upgrades

### Fixed

- `goose create` returns a clear "file exists" error, including the path, instead of `%!w(<nil>)`
  when the migration file already exists (#1104)

## [v3.27.3] - 2026-07-22

### Changed

- Various dependency upgrades

## [v3.27.2] - 2026-06-30

### Changed

- Upgrade `golang.org/x/crypto` and `golang.org/x/net` to address security advisories (CVE fixes)
- Various dependency upgrades

## [v3.27.1] - 2026-04-24

### Changed

- Bump minimum Go version to 1.25.7
- Various dependency upgrades

## [v3.27.0] - 2026-02-22

### Added

- Preliminary Spanner dialect support (#966)

### Changed

- **Minimum Go version is now 1.25**
- SQL migration templates no longer include `StatementBegin` and `StatementEnd` annotations. These
  are only needed for complex statements containing semicolons (e.g., stored procedures). See
  [docs](https://pressly.github.io/goose/documentation/annotations/#complex-statements) for details.
- Various dependency upgrades

## [v3.26.0] - 2025-10-03

- Add `*slog.Logger` support to goose provider via option `WithSlog` (#989)
- Add convenience `WithTableName` provider option (#985)
- Minor bug fixes and dependency upgrades
- Add general purpose `Locker` interface to support DB locking with a table-based Postgres
  implementation via `lock.NewPostgresTableLocker` (#993 for more details)
  - Unlike `SessionLocker`, this uses the `*sql.DB` connection pool
  - Add `WithLocker` option to goose provider

## [v3.25.0] - 2025-08-24

- Upgrade go deps (#976)
- Remove references/tests for vertica and add deprecation warnings (#978)
- Add Aurora DSQL as a new database dialect to goose `Provider` (#971)
- Add DDL isolation support for Aurora DSQL compatibility (#970)
- Update Apply to respect no versioning option (#950)
- Expose dialect `Querier` (#939)

## [v3.24.3]

- Add `GOOSE_TABLE` environment variable -- lower priority than `-table` flag, but higher than the
  default table name. (#932)
- Dependency updates

## [v3.24.2]

- Add `TableExists` table existence check for the mysql dialect (#895)
- Upgrade **minimum Go version to 1.23**
- Various dependency updates

## [v3.24.1]

- Fix regression (`v3.23.1` and `v3.24.0`) in postgres migration table existence check for
  non-default schema. (#882, #883, #884).

## [v3.24.0]

- Add support for loading environment variables from `.env` files, enabled by default.
  - The default file name is `.env`, but can be changed with the `-env=<filename>` flag.
  - To disable this feature, set `-env=none`.

## [v3.23.1]

- Store implementations can **optionally** implement the `TableExists` method to provide optimized
  table existence checks (#860)
  - Default postgres Store implementation updated to use `pg_tables` system catalog, more to follow
  - Backward compatible change - existing implementations will continue to work without modification

```go
TableExists(ctx context.Context, db database.DBTxConn) (bool, error)
```

## [v3.23.0]

- Add `WithLogger` to `NewProvider` to allow custom loggers (#833)
- Update Provider `WithVerbose` behavior to log all SQL statements (#851)
- Upgrade dependencies and rebuild binaries with latest Go version (`go1.23.3`)

## [v3.22.1]

- Upgrade dependencies and rebuild binaries with latest Go version (`go1.23.1`)

## [v3.22.0]

- Minimum Go version is now 1.21
- Add Unwrap to PartialError (#815)
- Allow flags anywhere on the CLI (#814)

`goose` uses the default Go `flag` parsing library, which means flags **must** be defined before the
first positional argument. We've updated this behavior to allow flags to be defined anywhere. For
more details, see [blog post](https://mfridman.com/blog/2024/allowing-flags-anywhere-on-the-cli/).

- Update `WithDisableGlobalRegistry` behavior (#783). When set, this will ignore globally-registered
  migrationse entirely instead of the previous behavior of raising an error. Specifically, the
  following check is removed:

```go
if len(global) > 0 {
	return nil, errors.New("global registry disabled, but provider has registered go migrations")
}
```

This enables creating isolated goose provider(s) in legacy environments where global migrations may
be registered. Without updating this behavior, it would be impossible to use
`WithDisableGlobalRegistry` in combination with provider-scoped `WithGoMigrations`.

- Postgres, updated schema to use identity instead of serial and make `tstamp` not nullable (#556)

```diff
- id serial NOT NULL,
+ id integer PRIMARY KEY GENERATED BY DEFAULT AS IDENTITY,

- tstamp timestamp NULL default now(),
+ tstamp timestamp NOT NULL DEFAULT now()
```

- MySQL, updated schema to not use SERIAL alias (#816)

```diff
- id serial NOT NULL,
+ id bigint(20) unsigned NOT NULL AUTO_INCREMENT,
```

## [v3.21.1]

- Add `GetVersions` method to `goose.Provider`, returns the current (max db) version and the latest
  (max filesystem) version. (#756)
- Clarify `GetLatestVersion` method MUST return `ErrVersionNotFound` if no latest migration is
  found. Previously it was returning a -1 and nil error, which was inconsistent with the rest of the
  API surface.

- Add `GetLatestVersion` implementations to all existing dialects. This is an optimization to avoid
  loading all migrations when only the latest version is needed. This uses the `max` function in SQL
  to get the latest version_id irrespective of the order of applied migrations.
  - Refactor existing portions of the code to use the new `GetLatestVersion` method.

## [v3.21.0]

- Retracted. Broken release, please use v3.21.1 instead.

## [v3.20.0]

- Expand the `Store` interface by adding a `GetLatestVersion` method and make the interface public.
- Add a (non-blocking) method to check if there are pending migrations to the `goose.Provider`
  (#751):

```go
func (p *Provider) HasPending(context.Context) (bool, error) {}
```

The underlying implementation **does not respect the `SessionLocker`** (if one is enabled) and can
be used to check for pending migrations without blocking or being blocked by other operations.

- The methods `.Up`, `.UpByOne`, and `.UpTo` from `goose.Provider` will invoke `.HasPending` before
  acquiring a lock with `SessionLocker` (if enabled). This addresses an edge case in
  Kubernetes-style deployments where newer pods with long-running migrations prevent older pods -
  which have all known migrations applied - from starting up due to an advisory lock. For more
  details, refer to https://github.com/pressly/goose/pull/507#discussion_r1266498077 and #751.
- Move integration tests to `./internal/testing` and make it a separate Go module. This will allow
  us to have a cleaner top-level go.mod file and avoid imports unrelated to the goose project. See
  [integration/README.md](https://github.com/pressly/goose/blob/d0641b5bfb3bd5d38d95fe7a63d7ddf2d282234d/internal/testing/integration/README.md)
  for more details. This shouldn't affect users of the goose library.

## [v3.19.2] - 2024-03-13

- Remove duckdb support. The driver uses Cgo and we've decided to remove it until we can find a
  better solution. If you were using duckdb with goose, please let us know by opening an issue.

## [v3.19.1] - 2024-03-11

- Fix selecting dialect for `redshift`
- Add `GOOSE_MIGRATION_DIR` documentation
- Bump github.com/opencontainers/runc to `v1.1.12` (security fix)
- Update CI tests for go1.22
- Make goose annotations case-insensitive
  - All `-- +goose` annotations are now case-insensitive. This means that `-- +goose Up` and `--
+goose up` are now equivalent. This change was made to improve the user experience and to make the
    annotations more consistent.

## [v3.19.0] - 2024-03-11

- Use [v3.19.1] instead. This was tagged but not released and does not contain release binaries.

## [v3.18.0] - 2024-01-31

- Add environment variable substitution for SQL migrations. (#604)

  - This feature is **disabled by default**, and can be enabled by adding an annotation to the
    migration file:

    ```sql
    -- +goose ENVSUB ON
    ```

  - When enabled, goose will attempt to substitute environment variables in the SQL migration
    queries until the end of the file, or until the annotation `-- +goose ENVSUB OFF` is found. For
    example, if the environment variable `REGION` is set to `us_east_1`, the following SQL migration
    will be substituted to `SELECT * FROM regions WHERE name = 'us_east_1';`

    ```sql
    -- +goose ENVSUB ON
    -- +goose Up
    SELECT * FROM regions WHERE name = '${REGION}';
    ```

- Add native [Turso](https://turso.tech/) support with libsql driver. (#658)

- Fixed query for list migrations in YDB (#684)

## [v3.17.0] - 2023-12-15

- Standardised the MIT license (#647)
- Improve provider `Apply()` errors, add `ErrNotApplied` when attempting to rollback a migration
  that has not been previously applied. (#660)
- Add `WithDisableGlobalRegistry` option to `NewProvider` to disable the global registry. (#645)
- Add `-timeout` flag to CLI to set the maximum allowed duration for queries to run. Default remains
  no timeout. (#627)
- Add optional logging in `Provider` when `WithVerbose` option is supplied. (#668)

⚠️ Potential Breaking Change ⚠️

- Update `goose create` to use UTC time instead of local time. (#242)

## [v3.16.0] - 2023-11-12

- Added YDB support. (#592)
- Fix sqlserver query to ensure DB version. (#601)
- Allow setting / resetting the global Go migration registry. (#602)
  - `SetGlobalMigrations` and `ResetGlobalMigrations` functions have been added.
  - Introduce `NewGoMigration` for constructing Go migrations.
- Add initial implementation of `goose.NewProvider`.

🎉 Read more about this new feature here:

https://pressly.github.io/goose/blog/2023/goose-provider/

The motivation behind the Provider was simple - to reduce global state and make goose easier to
consume as an imported package.

Here's a quick summary:

- Avoid global state
- Make Provider safe to use concurrently
- Unlock (no pun intended) new features, such as database locking
- Make logging configurable
- Better error handling with proper return values
- Double down on Go migrations
- ... and more!

## [v3.15.1] - 2023-10-10

- Fix regression that prevented registering Go migrations that didn't have the corresponding files
  available in the filesystem. (#588)
  - If Go migrations have been registered globally, but there are no .go files in the filesystem,
    **always include** them.
  - If Go migrations have been registered, and there are .go files in the filesystem, **only
    include** those migrations. This was the original motivation behind #553.
  - If there are .go files in the filesystem but not registered, **raise an error**. This is to
    prevent accidentally adding valid looking Go migration files without explicitly registering
    them.

## [v3.15.0] - 2023-08-12

- Fix `sqlparser` to avoid skipping the last statement when it's not terminated with a semicolon
  within a StatementBegin/End block. (#580)
- Add `**go1.21**` to the CI matrix.
- Bump minimum version of module in go.mod to `go1.19`.
- Fix version output when installing pre-built binaries (#585).

## [v3.14.0] - 2023-07-26

- Filter registered Go migrations from the global map with corresponding .go files from the
  filesystem.
  - The code previously assumed all .go migrations would be in the same folder, so this should not
    be a breaking change.
  - See #553 for more details
- Improve output log message for applied up migrations. #562
- Fix an issue where `AddMigrationNoTxContext` was registering the wrong source because it skipped
  too many frames. #572
- Improve binary version output when using go install.

## [v3.13.4] - 2023-07-07

- Fix pre-built binary versioning and make small improvements to GoReleaser config.
- Fix an edge case in the `sqlparser` where the last up statement may be ignored if it's
  unterminated with a semicolon and followed by a `-- +goose Down` annotation.
- Trim `Logger` interface to `Printf` and `Fatalf` methods only. Projects that have previously
  implemented the `Logger` interface should not be affected, and can remove unused methods.

## [v3.13.1] - 2023-07-03

- Add pre-built binaries with GoReleaser and update the build process.

## [v3.13.0] - 2023-06-29

- Add a changelog to the project, based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/).
- Update go.mod and retract all `v3.12.X` tags. They were accidentally pushed and contain a
  reference to the wrong Go module.
- Fix `up` and `up -allowing-missing` behavior.
- Fix empty version in log output.
- Add new `context.Context`-aware functions and methods, for both sql and go migrations.
- Return error when no migration files found or dir is not a directory.

[Unreleased]: https://github.com/pressly/goose/compare/v3.30.2...HEAD
[v3.30.2]: https://github.com/pressly/goose/compare/v3.30.1...v3.30.2
[v3.30.1]: https://github.com/pressly/goose/compare/v3.30.0...v3.30.1
[v3.30.0]: https://github.com/pressly/goose/compare/v3.29.0...v3.30.0
[v3.29.0]: https://github.com/pressly/goose/compare/v3.28.0...v3.29.0
[v3.28.0]: https://github.com/pressly/goose/compare/v3.27.3...v3.28.0
[v3.27.3]: https://github.com/pressly/goose/compare/v3.27.2...v3.27.3
[v3.27.2]: https://github.com/pressly/goose/compare/v3.27.1...v3.27.2
[v3.27.1]: https://github.com/pressly/goose/compare/v3.27.0...v3.27.1
[v3.27.0]: https://github.com/pressly/goose/compare/v3.26.0...v3.27.0
[v3.26.0]: https://github.com/pressly/goose/compare/v3.25.0...v3.26.0
[v3.25.0]: https://github.com/pressly/goose/compare/v3.24.3...v3.25.0
[v3.24.3]: https://github.com/pressly/goose/compare/v3.24.2...v3.24.3
[v3.24.2]: https://github.com/pressly/goose/compare/v3.24.1...v3.24.2
[v3.24.1]: https://github.com/pressly/goose/compare/v3.24.0...v3.24.1
[v3.24.0]: https://github.com/pressly/goose/compare/v3.23.1...v3.24.0
[v3.23.1]: https://github.com/pressly/goose/compare/v3.23.0...v3.23.1
[v3.23.0]: https://github.com/pressly/goose/compare/v3.22.1...v3.23.0
[v3.22.1]: https://github.com/pressly/goose/compare/v3.22.0...v3.22.1
[v3.22.0]: https://github.com/pressly/goose/compare/v3.21.1...v3.22.0
[v3.21.1]: https://github.com/pressly/goose/compare/v3.20.0...v3.21.1
[v3.21.0]: https://github.com/pressly/goose/compare/v3.20.0...v3.21.0
[v3.20.0]: https://github.com/pressly/goose/compare/v3.19.2...v3.20.0
[v3.19.2]: https://github.com/pressly/goose/compare/v3.19.1...v3.19.2
[v3.19.1]: https://github.com/pressly/goose/compare/v3.19.0...v3.19.1
[v3.19.0]: https://github.com/pressly/goose/compare/v3.18.0...v3.19.0
[v3.18.0]: https://github.com/pressly/goose/compare/v3.17.0...v3.18.0
[v3.17.0]: https://github.com/pressly/goose/compare/v3.16.0...v3.17.0
[v3.16.0]: https://github.com/pressly/goose/compare/v3.15.1...v3.16.0
[v3.15.1]: https://github.com/pressly/goose/compare/v3.15.0...v3.15.1
[v3.15.0]: https://github.com/pressly/goose/compare/v3.14.0...v3.15.0
[v3.14.0]: https://github.com/pressly/goose/compare/v3.13.4...v3.14.0
[v3.13.4]: https://github.com/pressly/goose/compare/v3.13.1...v3.13.4
[v3.13.1]: https://github.com/pressly/goose/compare/v3.13.0...v3.13.1
[v3.13.0]: https://github.com/pressly/goose/releases/tag/v3.13.0
