---
title: Installation
description: Install the goose command with Homebrew, go install, the install script, a release binary, or Docker, or build a smaller binary.
---

goose is a command line program and a Go library. This page installs the command. To use the
library, add it to your Go module:

```shell
go get github.com/pressly/goose/v3
```

## Homebrew

On macOS and Linux with [Homebrew](https://brew.sh):

```shell
brew install goose
```

## go install

With Go 1.26 or later:

```shell
go install github.com/pressly/goose/v3/cmd/goose@latest
```

Go puts the binary in `$(go env GOPATH)/bin`. Make sure that this directory is in your `PATH`.

## Install script

The [install script](https://github.com/pressly/goose/blob/main/install.sh) downloads a release
binary for macOS or Linux. It installs to `/usr/local/bin`:

```shell
curl -fsSL https://raw.githubusercontent.com/pressly/goose/main/install.sh | sh
```

:::note
If your user cannot write to `/usr/local/bin`, curl stops with
`curl: (23) Failure writing output to destination`. Use `sudo sh` in place of `sh`, or set
`GOOSE_INSTALL` as shown below.
:::

To select the directory and the version, set `GOOSE_INSTALL` and give the version as an argument.
The script adds `/bin` to the directory:

```shell
curl -fsSL https://raw.githubusercontent.com/pressly/goose/main/install.sh \
    | GOOSE_INSTALL=$HOME/.goose sh -s v3.30.2
```

```text frame="terminal" title="Output"
Goose was installed successfully to $HOME/.goose/bin/goose
Run 'goose --help' to get started
```

Use a fixed version in CI, so that each run uses the same goose. See [In CI](/goose/run/ci/).

## Release binaries

Each [GitHub release](https://github.com/pressly/goose/releases) has binaries for these systems:

| System | File |
| --- | --- |
| macOS, Apple silicon | `goose_darwin_arm64` |
| macOS, Intel | `goose_darwin_x86_64` |
| Linux, arm64 | `goose_linux_arm64` |
| Linux, x86-64 | `goose_linux_x86_64` |
| Windows, arm64 | `goose_windows_arm64.exe` |
| Windows, x86-64 | `goose_windows_x86_64.exe` |

On macOS and Linux, make the file executable with `chmod +x`. The release also has a
`checksums.txt` file.

On Windows, there is no install script. Download the `.exe` file, or use `go install`.

## Docker

The image `ghcr.io/pressly/goose` contains the `goose` binary:

```shell
docker run --rm ghcr.io/pressly/goose:v3.30.2 -version
```

```text frame="terminal" title="Output"
goose version: v3.30.2
```

See [Docker image](/goose/reference/docker-image/) for how to give it your migrations.

## Check the installation

```shell
goose -version
```

```text frame="terminal" title="Output"
goose version: v3.30.2
```

Then continue with [Your first migration](/goose/first-migration/).

## Build from source

```shell
git clone https://github.com/pressly/goose
cd goose
go build -o goose ./cmd/goose
```

The binary contains the drivers for all supported databases. Its size is approximately 59 MB.

## Build a smaller binary

If you use one database, you can leave the other drivers out. Each driver has a build tag that
removes it:

| Build tag | Removes the driver for |
| --- | --- |
| `no_postgres` | PostgreSQL and Redshift |
| `no_mysql` | MySQL, MariaDB, TiDB, and StarRocks |
| `no_sqlite3` | SQLite |
| `no_clickhouse` | ClickHouse |
| `no_mssql` | Microsoft SQL Server |
| `no_azuresql` | Azure SQL |
| `no_libsql` | Turso |
| `no_vertica` | Vertica |
| `no_ydb` | YDB |

This command builds a binary that has only the SQLite driver:

```shell
go build \
    -tags='no_postgres no_mysql no_clickhouse no_mssql no_azuresql no_libsql no_vertica no_ydb' \
    -o goose ./cmd/goose
```

Add `-ldflags='-s -w'` to remove the debug information. These are the sizes on macOS (arm64)
for a build from the `main` branch:

| Build | Size |
| --- | --- |
| All drivers | 58.7 MB |
| SQLite only | 13.2 MB |
| SQLite only, with `-ldflags='-s -w'` | 8.7 MB |
| Postgres only | 17.2 MB |

`goose beta drivers` lists the drivers that a binary contains:

```text frame="terminal" title="Output of the SQLite-only build"
Available drivers:
  sqlite
```

A command for a database that is not in the binary fails with an error such as
`sql: unknown driver "pgx" (forgotten import?)`.
