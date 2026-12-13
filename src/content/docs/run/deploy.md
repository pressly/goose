---
title: On deploy
description: Choose where migrations run when you deploy, at application startup, in the deploy pipeline, or as a separate job, with Docker Compose and Kubernetes examples.
---

Each deploy that changes the schema must apply its migrations before the new version of the
application uses the new schema. This page compares the places where migrations can run. It then
shows a separate migration job with Docker Compose and Kubernetes.

## Where migrations can run

| Place | Choose it when |
| --- | --- |
| At application startup | One Go service owns the database, and the migrations are fast. |
| A step of the deploy pipeline | The pipeline can connect to the database, and you want the result in the deploy log. |
| A separate job before the new version starts | The application runs in containers, the application user cannot change the schema, or a migration is slow. |

- **At application startup**, the program applies its embedded migrations before it serves
  requests. With more than one instance, use a [lock](/goose/run/locking/). See
  [Embedded in a Go binary](/goose/run/embed/).
- **In the deploy pipeline**, a step runs `goose up` before the step that deploys the application.
  See [In CI](/goose/run/ci/#apply-migrations-in-a-deploy-job).
- **As a separate job**, a container runs `goose up` one time, and the new version of the
  application starts only if that container succeeds. The rest of this page shows this method.

## A separate job with Docker Compose

This Compose file has three services. `db` is Postgres with a health check. `migrate` runs the
goose image after `db` is healthy. `app` starts only after `migrate` exits with code `0`.

```yaml title="compose.yaml"
services:
  db:
    image: postgres:17
    environment:
      POSTGRES_USER: app
      POSTGRES_PASSWORD: secret
      POSTGRES_DB: app
    healthcheck:
      test: ["CMD", "pg_isready", "-h", "localhost", "-U", "app", "-d", "app"]
      interval: 2s
      timeout: 5s
      retries: 15

  migrate:
    image: ghcr.io/pressly/goose:v3.30.2
    command: up
    environment:
      GOOSE_DRIVER: postgres
      GOOSE_DBSTRING: postgres://app:secret@db:5432/app?sslmode=disable
    volumes:
      - ./migrations:/migrations:ro
    depends_on:
      db:
        condition: service_healthy

  app:
    # Replace this stand-in with the image of your application.
    image: postgres:17
    command: ["psql", "postgres://app:secret@db:5432/app", "-c", "SELECT * FROM goose_db_version"]
    depends_on:
      migrate:
        condition: service_completed_successfully
```

The two `depends_on` conditions set the order:

- `condition: service_healthy` makes `migrate` wait until the health check of `db` passes.
- `condition: service_completed_successfully` makes `app` wait until `migrate` exits with code `0`.

The image runs `goose` in the directory `/migrations`, so the mounted files need no `-dir` flag. The
`app` service here is a stand-in that reads the version table.

Start the services, then look at the result:

```shell
docker compose up -d
docker compose ps -a --format "table {{.Service}}\t{{.Status}}"
docker compose logs migrate app
```

```text frame="terminal" title="Output"
SERVICE   STATUS
app       Exited (0) 2 seconds ago
db        Up 5 seconds (healthy)
migrate   Exited (0) 2 seconds ago
migrate-1  | 2026/12/12 14:27:44 OK   00001_create_users.sql (3.39ms)
migrate-1  | 2026/12/12 14:27:44 OK   00002_add_email.sql (2.48ms)
migrate-1  | 2026/12/12 14:27:44 goose: successfully migrated database to version: 2
app-1      |  id | version_id | is_applied |           tstamp
app-1      | ----+------------+------------+----------------------------
app-1      |   1 |          0 | t          | 2026-12-12 14:27:44.730126
app-1      |   2 |          1 | t          | 2026-12-12 14:27:44.735111
app-1      |   3 |          2 | t          | 2026-12-12 14:27:44.739082
app-1      | (3 rows)
```

## When a migration fails

This run has a third migration with a syntax error. `docker compose up -d` exits with code `1` and
prints `service "migrate" didn't complete successfully: exit 1`. The application does not start:

```text frame="terminal" title="Output"
SERVICE   STATUS
app       Created
db        Up 3 seconds (healthy)
migrate   Exited (1) Less than a second ago
migrate-1  | 2026/12/12 14:28:01 OK   00001_create_users.sql (2.47ms)
migrate-1  | 2026/12/12 14:28:01 OK   00002_add_email.sql (1.86ms)
migrate-1  | 2026/12/12 14:28:01 goose run: ERROR 00003_add_phone.sql: failed to run SQL migration: failed to execute SQL query "ALTER TABLE users ADD COLUMN phone text NOT NUL;": ERROR: syntax error at or near "NUL" (SQLSTATE 42601)
```

The `app` container stays in the state `Created`. Correct the migration, then run
`docker compose up -d` again.

## A Kubernetes Job

In Kubernetes, run the migrations as a Job before you roll out the new version. This Job mounts the
migration files from a ConfigMap and reads the connection string from a Secret:

```yaml title="migrate-job.yaml"
apiVersion: batch/v1
kind: Job
metadata:
  name: migrate-1-4-0
spec:
  backoffLimit: 0
  ttlSecondsAfterFinished: 86400
  template:
    spec:
      restartPolicy: Never
      containers:
        - name: goose
          image: ghcr.io/pressly/goose:v3.30.2
          args: ["up"]
          env:
            - name: GOOSE_DRIVER
              value: postgres
            - name: GOOSE_DBSTRING
              valueFrom:
                secretKeyRef:
                  name: app-db
                  key: url
          volumeMounts:
            - name: migrations
              mountPath: /migrations
              readOnly: true
      volumes:
        - name: migrations
          configMap:
            name: app-migrations-1-4-0
```

Create the ConfigMap from your migrations directory, start the Job, and wait for it:

```shell
kubectl create configmap app-migrations-1-4-0 --from-file=migrations/
kubectl apply -f migrate-job.yaml
kubectl wait --for=condition=complete job/migrate-1-4-0 --timeout=10m
```

Roll out the application only when `kubectl wait` exits with code `0`. Give the Job and the
ConfigMap the name of the release, so that each release gets a new Job. `backoffLimit: 0` stops
Kubernetes from running a failed migration again. A ConfigMap holds at most 1 MiB. For more files,
build your own image from the goose image and copy the files into `/migrations`.

## Rules for each deploy

- **Run one deploy at a time.** The `goose` command and the goose image do not use a lock. Two
  deploys that run together can apply the same migration. See [Locking](/goose/run/locking/).
- **Make each migration work with the old version of the application.** The old version runs
  until the new version replaces it. See [Zero-downtime changes](/goose/guides/zero-downtime/).
- **Prefer a new migration to `goose down` in production.** A Down part can drop data. A new
  migration that reverses the change goes through the same review and tests as the first one.

## Related pages

- [Docker image](/goose/reference/docker-image/) describes the image that the examples use.
- [Commands](/goose/reference/commands/) lists `up` and the other commands.
