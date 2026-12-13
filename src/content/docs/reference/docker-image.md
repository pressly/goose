---
title: Docker image
description: Facts about the goose container image ghcr.io/pressly/goose, its tags, user, and working directory, and how to connect it to a database.
---

goose publishes a container image at `ghcr.io/pressly/goose` for each release since v3.30.0. Use it
to run the `goose` command in a container, for example as a migration job. This page describes the
image of v3.30.2. The facts come from `docker image inspect ghcr.io/pressly/goose:v3.30.2` and from
the release configuration of v3.30.2.

## What is in the image

| Item | Value |
| --- | --- |
| Base image | `gcr.io/distroless/static-debian13:nonroot` |
| Binary | `/usr/local/bin/goose`, built with `CGO_ENABLED=0` |
| Entrypoint | `["/usr/local/bin/goose"]` |
| Working directory | `/migrations`, owned by user `65532` |
| User | `65532` (name `nonroot`) |
| Shell | None |
| Other files | CA certificates (`SSL_CERT_FILE=/etc/ssl/certs/ca-certificates.crt`) and time zone data |
| Size | 43.7 MB (`linux/arm64`, not compressed) |

The image contains the same `goose` binary as the release, with all drivers. It has no shell, so
you cannot run `sh -c` or a script in it. Give the driver, the connection string, and the command
as arguments, or set them with `GOOSE_` environment variables.

The labels `org.opencontainers.image.version` and `org.opencontainers.image.revision` give the
release and the commit of the source.

## Tags and platforms

| Tag | Example | Points to |
| --- | --- | --- |
| Full version | `v3.30.2` | One release. |
| Minor version | `v3.30` | The latest patch release of v3.30. |
| Major version | `v3` | The latest release of v3. |
| `latest` | `latest` | The latest release. |

A prerelease, for example `v3.30.0-rc1`, gets only its full version tag. Each tag has images for
`linux/amd64` and `linux/arm64`.

Use the full version in a deploy, so that each run uses the same goose.

## Show the version

```shell
docker run --rm ghcr.io/pressly/goose:v3.30.2 -version
```

```text frame="terminal" title="Output"
goose version: v3.30.2
```

## Run migrations against a database in a container

The most portable method is a user-defined network. Containers on such a network find each other
by container name. Create the network, and start the database on it:

```shell
docker network create app-net
docker run -d --name db --network app-net \
    -e POSTGRES_USER=app -e POSTGRES_PASSWORD=secret -e POSTGRES_DB=app \
    postgres:17
```

Mount your migrations directory at `/migrations`, and use the container name `db` as the host:

```shell
docker run --rm --network app-net \
    -v "$PWD/migrations:/migrations" \
    ghcr.io/pressly/goose:v3.30.2 \
    postgres "postgres://app:secret@db:5432/app?sslmode=disable" status
```

```text frame="terminal" title="Output"
2026/12/12 14:20:36     Applied At                  Migration
2026/12/12 14:20:36     =======================================
2026/12/12 14:20:36     Pending                  -- 00001_create_users.sql
2026/12/12 14:20:36     Pending                  -- 00002_add_email.sql
```

Replace `status` with `up` to apply the migrations:

```text frame="terminal" title="Output"
2026/12/12 14:20:36 OK   00001_create_users.sql (3.52ms)
2026/12/12 14:20:36 OK   00002_add_email.sql (1.65ms)
2026/12/12 14:20:36 goose: successfully migrated database to version: 2
```

On the default network, without `--network`, the container name does not resolve. goose then fails
with `hostname resolving error`.

If you do not mount a directory, `/migrations` is empty, and goose fails with
`failed to collect migrations: no migration files found`.

## Configure with environment variables

Set the `GOOSE_` variables with `-e`. Then the command is the only argument:

```shell
docker run --rm --network app-net \
    -v "$PWD/migrations:/migrations" \
    -e GOOSE_DRIVER=postgres \
    -e GOOSE_DBSTRING="postgres://app:secret@db:5432/app?sslmode=disable" \
    ghcr.io/pressly/goose:v3.30.2 status
```

```text frame="terminal" title="Output"
2026/12/12 14:20:41     Applied At                  Migration
2026/12/12 14:20:41     =======================================
2026/12/12 14:20:41     Sat Dec 12 14:20:36 2026 -- 00001_create_users.sql
2026/12/12 14:20:41     Sat Dec 12 14:20:36 2026 -- 00002_add_email.sql
```

The working directory is `/migrations`, so goose also reads a `.env` file from the mounted
directory. See [Environment variables](/goose/reference/environment-variables/).

The log shows the time in UTC. To show a different time zone, set `-e TZ=Europe/Berlin`.

## Connect to a database on the host

In a container, `localhost` is the container itself. To reach a database that listens on your
computer, use the host name `host.docker.internal`. On Linux, add `--add-host` to define that name:

```shell
docker run --rm --add-host=host.docker.internal:host-gateway \
    -v "$PWD/migrations:/migrations" \
    ghcr.io/pressly/goose:v3.30.2 \
    postgres "postgres://app:secret@host.docker.internal:5432/app?sslmode=disable" status
```

## Create migration files

`goose create` writes the new file into the mounted directory as user `65532`. On Linux, your
directory belongs to your own user, so goose cannot write to it:

```shell
docker run --rm -v "$PWD/migrations:/migrations" ghcr.io/pressly/goose:v3.30.2 create add_posts sql
```

```text frame="terminal" title="Output"
2026/12/12 14:21:21 goose run: failed to create migration file: open 20261212142121_add_posts.sql: permission denied
```

Run the container as your own user. The new file then also belongs to you:

```shell
docker run --rm --user "$(id -u):$(id -g)" \
    -v "$PWD/migrations:/migrations" ghcr.io/pressly/goose:v3.30.2 create add_posts sql
```

```text frame="terminal" title="Output"
2026/12/12 14:21:22 Created new file: 20261212142122_add_posts.sql
```

On macOS, the Docker virtual machine maps the file owner. In a test on macOS, `create` worked
without `--user`, and the new file belonged to the user of the computer.

## Related pages

- [On deploy](/goose/run/deploy/) runs the image as a migration job with Docker Compose and
  Kubernetes.
- [Commands](/goose/reference/commands/) lists the commands that the image can run.
