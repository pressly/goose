---
title: Versioning
description: How goose reads the version from a file name, timestamp and sequential versions, the goose fix command, and when a rename is safe.
---

Each migration file has a version number in its name. This page explains how goose reads that
number, how the two types of version work together, and what `goose fix` changes. For a short
introduction, see [Version numbers](/goose/concepts/how-goose-works/#version-numbers).

The examples use SQLite. `GOOSE_DRIVER`, `GOOSE_DBSTRING`, and `GOOSE_MIGRATION_DIR` are set as
on the [Commands](/goose/reference/commands/) page.

## Timestamp and sequential versions

`goose create` gives the new file a timestamp version. The timestamp is the current UTC time in
the form `YYYYMMDDHHMMSS`. With the `-s` flag, the version is the next sequential number, with
five digits:

```shell
goose -dir migrations create create_posts sql
goose -dir migrations -s create add_posts_index sql
```

```text frame="terminal" title="Output"
2026/12/12 15:26:37 Created new file: migrations/20261212142637_create_posts.sql
2026/12/12 15:26:37 Created new file: migrations/00003_add_posts_index.sql
```

The log line shows the local time, and the version shows the UTC time.

With `-s`, goose looks only at the sequential versions. It ignores timestamp versions. Here the
directory had `00001` and `00002`, so goose picked `00003`. The new file sorts before
`20261212142637_create_posts.sql`, although you created it later. Use one type of version on a
branch to prevent this.

## How goose reads the version from a file name

goose uses these rules for each file in the migrations directory:

- The extension must be `.sql` or `.go`.
- The version is the text before the first underscore.
- The version must be a base 10 integer that is greater than 0. The maximum is the largest
  64-bit integer, `9223372036854775807`.
- goose ignores leading zeros. `1_`, `01_`, and `00001_` are all version 1.
- Gaps are permitted. The versions 1, 2, and 10 are a valid set.
- goose reads only the top level of the directory. It ignores subdirectories.

goose ignores files with other extensions, `.go` files that have no version, and files that end
with `_test.go`. This directory has four valid migration files:

```text
migrations/
  00002_add_email.sql
  010_create_posts.sql
  1_create_users.sql
  20261212140321_add_posts_index.sql
  README.md
  helpers.go
  archive/
    00005_old.sql
```

```shell
goose status
```

```text frame="terminal" title="Output"
2026/12/12 15:26:37     Applied At                  Migration
2026/12/12 15:26:37     =======================================
2026/12/12 15:26:37     Pending                  -- 1_create_users.sql
2026/12/12 15:26:37     Pending                  -- 00002_add_email.sql
2026/12/12 15:26:37     Pending                  -- 010_create_posts.sql
2026/12/12 15:26:37     Pending                  -- 20261212140321_add_posts_index.sql
```

goose sorts the files by version, not by name. `010_create_posts.sql` is version 10, so it comes
after version 2.

A `.sql` file without a valid version stops the `goose` command:

```text frame="terminal" title="Output of goose status"
2026/12/12 15:26:37 goose run: failed to collect migrations: could not parse SQL migration file "migrations/create_tags.sql": failed to parse version from migration file: create_tags.sql: strconv.ParseInt: parsing "create": invalid syntax
```

```text frame="terminal" title="Output of goose status"
2026/12/12 15:26:37 goose run: failed to collect migrations: could not parse SQL migration file "migrations/0_init.sql": migration version must be greater than zero
```

`goose validate` reports the same errors. The library [Provider](/goose/reference/provider/) is
different: it skips a file without a valid version and gives no error.

## Timestamps in development, sequential versions in a release

Timestamps prevent conflicts between branches. Sequential versions are easy to read and keep a
fixed order. The hybrid workflow uses both:

1. During development, create each migration with a timestamp version.
2. After the merge, run `goose fix` on the main branch, or in a CI job before the release.
3. Commit the renamed files. Apply only sequential versions to shared databases.

`goose fix` does these steps:

- It finds the files whose version is a valid timestamp.
- It renames them, from the lowest version to the highest, to the next sequential numbers. The
  first number is one more than the highest sequential version in the directory. goose does not
  fill gaps.
- It changes only the file name. It does not change the content of the file, and it does not
  connect to a database.

```text
migrations/
  00001_create_users.sql
  00002_add_email.sql
  20261210093000_create_posts.sql
  20261211154500_add_posts_index.sql
```

```shell
goose -dir migrations fix
```

```text frame="terminal" title="Output"
2026/12/12 15:26:37 RENAMED 20261210093000_create_posts.sql => 00003_create_posts.sql
2026/12/12 15:26:37 RENAMED 20261211154500_add_posts_index.sql => 00004_add_posts_index.sql
```

When there are no timestamp versions, `goose fix` prints nothing and changes nothing. You can run
it again safely.

## When a rename is safe

A renamed file has a new version. goose identifies a migration only by its version, so the
renamed file is a new migration for goose. Rename a file only if no database that you keep has
applied the old version.

This database applied the four files above with their timestamp versions. Then `goose fix`
renamed them:

```shell
goose up
goose fix
goose status
```

```text frame="terminal" title="Output"
2026/12/12 15:26:37 OK   00001_create_users.sql (541.42µs)
2026/12/12 15:26:37 OK   00002_add_email.sql (418.42µs)
2026/12/12 15:26:37 OK   20261210093000_create_posts.sql (453.21µs)
2026/12/12 15:26:37 OK   20261211154500_add_posts_index.sql (481.96µs)
2026/12/12 15:26:37 goose: successfully migrated database to version: 20261211154500
2026/12/12 15:26:37 RENAMED 20261210093000_create_posts.sql => 00003_create_posts.sql
2026/12/12 15:26:37 RENAMED 20261211154500_add_posts_index.sql => 00004_add_posts_index.sql
2026/12/12 15:26:37     Applied At                  Migration
2026/12/12 15:26:37     =======================================
2026/12/12 15:26:37     Sat Dec 12 14:26:37 2026 -- 00001_create_users.sql
2026/12/12 15:26:37     Sat Dec 12 14:26:37 2026 -- 00002_add_email.sql
2026/12/12 15:26:37     Pending                  -- 00003_create_posts.sql
2026/12/12 15:26:37     Pending                  -- 00004_add_posts_index.sql
```

The tables exist, but goose shows the renamed files as pending. The next `goose up` stops,
because versions 3 and 4 are lower than the database version:

```text frame="terminal" title="Output of goose up"
2026/12/12 15:26:37 goose run: error: found 2 missing migrations before current version 20261211154500:
	version 3: migrations/00003_create_posts.sql
	version 4: migrations/00004_add_posts_index.sql
```

On your local database, reverse the timestamp migrations before the rename. Then apply them again
with their new versions:

```shell
goose down-to 2
goose fix
goose up
```

```text frame="terminal" title="Output"
2026/12/12 15:26:37 OK   20261211154500_add_posts_index.sql (538.79µs)
2026/12/12 15:26:37 OK   20261210093000_create_posts.sql (464.5µs)
2026/12/12 15:26:37 goose: no migrations to run. current version: 2
2026/12/12 15:26:37 RENAMED 20261210093000_create_posts.sql => 00003_create_posts.sql
2026/12/12 15:26:37 RENAMED 20261211154500_add_posts_index.sql => 00004_add_posts_index.sql
2026/12/12 15:26:37 OK   00003_create_posts.sql (699.79µs)
2026/12/12 15:26:37 OK   00004_add_posts_index.sql (575µs)
2026/12/12 15:26:37 goose: successfully migrated database to version: 4
```

:::caution
Do not rename a migration that a shared database or production has applied. If a release applied
a timestamp version, keep that file name.
:::

## Two files with the same version

Two files must not have the same version, for example `00002_add_email.sql` and
`00002_create_posts.sql`. Today, goose handles this case in different ways:

- `goose status` and `goose up` stop with a panic before they connect to the database. The first
  lines of the output are:

  ```text frame="terminal" title="Output of goose status"
  panic: goose: duplicate version 2 detected:
  	migrations/00002_create_posts.sql
  	migrations/00002_add_email.sql
  ```

- `goose validate` does not report the duplicate. It prints nothing and its exit code is `0`.
- `goose.NewProvider` returns an error that names the two files.

This is a known issue, see [pressly/goose#1203](https://github.com/pressly/goose/issues/1203). Two
branches that use sequential versions can cause it. To correct it, give one of the files a free
version. If a database applied one of the two files, keep the name of that file.

## Related pages

- [Out-of-order migrations](/goose/concepts/out-of-order/) explains the error about missing
  migrations.
- [Commands](/goose/reference/commands/#fix) lists `goose fix` and `goose create`.
