---
title: In CI
description: Check goose migrations in CI. Validate the files, apply them to an empty database, test the Down parts, and apply migrations in a deploy job.
---

A migration that fails in production is expensive. CI can find most problems before the merge.
This page shows three checks and a deploy step. The examples use GitHub Actions and Postgres, but
the commands are the same in each CI system.

## What to check

| Check | Command | Finds |
| --- | --- | --- |
| The files are valid | `goose validate` | A file that goose cannot parse. Needs no database. |
| The migrations apply | `goose up` | A SQL error, a wrong order, and two files with the same version. |
| The Down parts work | `goose reset`, then `goose up` | A Down part that does not reverse its Up part. |

Run the checks against an empty database of the same type and version as production. A check
against SQLite does not prove that a migration works on Postgres.

This is the sequence on a directory with three migrations:

```shell
goose validate
goose up
goose reset
goose up
goose status
```

```text frame="terminal" title="Output"
2026/12/12 15:07:33 OK   00001_create_users.sql (397.88µs)
2026/12/12 15:07:33 OK   00002_add_email.sql (388.17µs)
2026/12/12 15:07:33 OK   00003_create_posts.sql (371.88µs)
2026/12/12 15:07:33 goose: successfully migrated database to version: 3
2026/12/12 15:07:33 OK   00003_create_posts.sql (690.25µs)
2026/12/12 15:07:33 OK   00002_add_email.sql (625.21µs)
2026/12/12 15:07:33 OK   00001_create_users.sql (422.21µs)
2026/12/12 15:07:33 OK   00001_create_users.sql (877.38µs)
2026/12/12 15:07:33 OK   00002_add_email.sql (665.58µs)
2026/12/12 15:07:33 OK   00003_create_posts.sql (459.38µs)
2026/12/12 15:07:33 goose: successfully migrated database to version: 3
2026/12/12 15:07:33     Applied At                  Migration
2026/12/12 15:07:33     =======================================
2026/12/12 15:07:33     Sat Dec 12 14:07:33 2026 -- 00001_create_users.sql
2026/12/12 15:07:33     Sat Dec 12 14:07:33 2026 -- 00002_add_email.sql
2026/12/12 15:07:33     Sat Dec 12 14:07:33 2026 -- 00003_create_posts.sql
```

If a command fails, its exit code is not `0`, and the CI job stops.

:::note
`goose validate` checks each file by itself. It does not report two files that have the same
version number. The `goose up` step finds that problem.
:::

## Install goose in CI

The install script downloads one binary. Give it a version, so that each run uses the same goose:

```shell
curl -fsSL https://raw.githubusercontent.com/pressly/goose/main/install.sh \
    | GOOSE_INSTALL="$HOME/.goose" sh -s v3.30.2
```

The binary is then at `$HOME/.goose/bin/goose`.

If your job has Go, you can also use `go install`:

```shell
go install github.com/pressly/goose/v3/cmd/goose@v3.30.2
```

## GitHub Actions

This workflow runs when a pull request changes a file in `migrations`. It starts Postgres as a
service container, then runs the three checks.

```yaml title=".github/workflows/migrations.yaml"
name: Migrations

on:
  pull_request:
    paths:
      - "migrations/**"

permissions:
  contents: read

jobs:
  check:
    runs-on: ubuntu-latest

    services:
      postgres:
        image: postgres:17
        env:
          POSTGRES_PASSWORD: postgres
        ports:
          - 5432:5432
        options: >-
          --health-cmd pg_isready
          --health-interval 10s
          --health-timeout 5s
          --health-retries 5

    env:
      GOOSE_DRIVER: postgres
      GOOSE_DBSTRING: postgres://postgres:postgres@localhost:5432/postgres?sslmode=disable
      GOOSE_MIGRATION_DIR: migrations

    steps:
      - uses: actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1 # v7.0.1

      - name: Install goose
        run: |
          curl -fsSL https://raw.githubusercontent.com/pressly/goose/main/install.sh \
              | GOOSE_INSTALL="$HOME/.goose" sh -s v3.30.2
          echo "$HOME/.goose/bin" >> "$GITHUB_PATH"

      - name: Check the files
        run: goose validate

      - name: Apply all migrations
        run: goose up

      - name: Reverse all migrations and apply them again
        run: |
          goose reset
          goose up

      - name: Show the result
        run: goose status
```

Use the Postgres version that you run in production for the `image`.

## Apply migrations in a deploy job

To apply migrations as a step of your deploy, run `goose up` before the new version of the
application starts. Keep the connection string in a secret:

```yaml
      - name: Apply migrations
        env:
          GOOSE_DRIVER: postgres
          GOOSE_DBSTRING: ${{ secrets.DATABASE_URL }}
          GOOSE_MIGRATION_DIR: migrations
        run: goose up
```

Rules for this step:

- **Run one deploy at a time.** The `goose` command does not use a lock. In GitHub Actions, put a
  `concurrency` group on the deploy job.
- **Make each migration compatible with the old code.** The old version of the application runs
  while the migration applies. Add a column in one release, and remove the old column in a later
  release.
- **Do not use `-allow-missing` by default.** A missing migration shows that the branch order and
  the database order are different. Look at the cause first. See
  [Out-of-order migrations](/goose/concepts/out-of-order/).

As an alternative, let the application apply its own migrations at startup. See
[Embedded in a Go binary](/goose/run/embed/).

## Use the container image

goose has a container image at `ghcr.io/pressly/goose`. The image contains only the `goose`
binary, and its working directory is `/migrations`. Mount your migrations there:

```shell
docker run --rm --network host \
    -v "$PWD/migrations:/migrations" \
    ghcr.io/pressly/goose:v3.30.2 \
    postgres "postgres://postgres:postgres@localhost:5432/postgres?sslmode=disable" up
```

```text frame="terminal" title="Output"
2026/12/12 14:25:20 OK   00001_create_users.sql (3.2ms)
2026/12/12 14:25:20 OK   00002_users_updated_at.sql (6.56ms)
2026/12/12 14:25:20 OK   00003_users_email_index.sql (9.47ms)
2026/12/12 14:25:20 OK   00004_add_users_phone.sql (2.44ms)
2026/12/12 14:25:20 goose: successfully migrated database to version: 4
```

`--network host` lets the container reach a database on `localhost`, such as a service container
of the CI job. See [Docker image](/goose/reference/docker-image/) for other network setups.

The image has no shell. Give the driver, the connection string, and the command as arguments, or
set the `GOOSE_` variables with `-e`.

## Related pages

- [Commands](/goose/reference/commands/) lists each command and its output.
- [Postgres](/goose/databases/postgres/) covers lock timeouts and concurrent indexes.
