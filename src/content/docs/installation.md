---
title: Installation
description: Install the goose CLI or Go library, or build a binary with selected drivers.
---

Choose a CLI installation method or [build from source](#build-from-source).
For a Go application, you can [install the library](#go-library) without the CLI.

## Install the CLI

Use [Homebrew](#homebrew), [go install](#go-install), the [install script](#install-script),
a [release binary](#release-binaries), or [Docker](#docker).

### Homebrew

Use [Homebrew](https://brew.sh) on macOS or Linux.

```shell
brew install goose
```

### go install

Use Go 1.26 or later.

```shell
go install github.com/pressly/goose/v3/cmd/goose@latest
```

Add the Go binary directory to your `PATH`. The default is `$(go env GOPATH)/bin`.

### Install script

The [install script](https://github.com/pressly/goose/blob/main/install.sh) installs the
macOS or Linux binary in `/usr/local/bin`.

```shell
curl -fsSL https://raw.githubusercontent.com/pressly/goose/main/install.sh | sh
```

If you cannot write to `/usr/local/bin`, set `GOOSE_INSTALL` to a directory you own.
The script adds `/bin` to that path. You can also specify a release version.

```shell
curl -fsSL https://raw.githubusercontent.com/pressly/goose/main/install.sh \
    | GOOSE_INSTALL=$HOME/.goose sh -s v3.30.2
```

```text frame="terminal" title="Output"
Goose was installed successfully to $HOME/.goose/bin/goose
Run 'goose --help' to get started
```

Pin the version in [CI](/goose/run/ci/) to keep runs consistent.

### Release binaries

Download the file for your system from [GitHub releases](https://github.com/pressly/goose/releases).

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

### Docker

Run the [Docker image](/goose/reference/docker-image/) to check the CLI version.

```shell
docker run --rm ghcr.io/pressly/goose:v3.30.2 -version
```

```text frame="terminal" title="Output"
goose version: v3.30.2
```

## Check the installation

If you installed the CLI locally, check that your shell can find it.

```shell
goose -version
```

```text frame="terminal" title="Output"
goose version: v3.30.2
```

## Go library

Add goose to your Go module.

```shell
go get github.com/pressly/goose/v3
```

Use a [provider](/goose/reference/provider/) to run migrations from your application.

## Build from source

```shell
git clone https://github.com/pressly/goose
cd goose
go build -o goose ./cmd/goose
```

By default, goose includes all CLI drivers for your platform.

### Build a smaller binary

If you use one database, you can leave the other drivers out. Each driver has a build tag that
removes it:

| Build tag | Removes the driver for |
| --- | --- |
| `no_postgres` | PostgreSQL and Redshift |
| `no_mysql` | MySQL, MariaDB, TiDB, and StarRocks |
| `no_sqlite3` | SQLite |
| `no_clickhouse` | ClickHouse |
| `no_mssql` | Microsoft SQL Server and Azure SQL |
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

## Related pages

- [Your first migration](/goose/first-migration/)
- [Run migrations at startup in Go](/goose/run/embed/)
