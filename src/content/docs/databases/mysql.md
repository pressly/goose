---
title: MySQL and MariaDB
description: Use goose with MySQL and MariaDB. Connection strings, TLS, the version table, failed migrations that leave a part of their changes, and stored procedures.
---

goose works with MySQL and MariaDB through the [go-sql-driver/mysql](https://github.com/go-sql-driver/mysql)
driver. This page covers the parts that are specific to these two databases.

## Connect

The driver name is `mysql` for MySQL and for MariaDB. The connection string uses the format of the
Go driver, `user:password@tcp(host:port)/database?parameters`:

```shell
goose -dir migrations mysql "app:secret@tcp(localhost:3306)/app?parseTime=true" status
```

```text frame="terminal" title="Output"
2026/12/12 15:27:44     Applied At                  Migration
2026/12/12 15:27:44     =======================================
2026/12/12 15:27:44     Pending                  -- 00001_create_users.sql
```

The `goose` command reads the connection string before it connects, and it always sets
`parseTime=true`. goose needs this parameter to read the time values in the version table. You
can leave it out on the command line, but not in your own program. See
[Use the library](#use-the-library).

A URL such as `mysql://...` is not a valid connection string for this driver:

```shell
goose -dir migrations mysql "mysql://app:secret@localhost:3306/app" status
```

```text frame="terminal" title="Output"
2026/12/12 15:27:22 failed to normalize MySQL connection string: default addr for network 'localhost:3306' unknown
```

### Connect with TLS

The `goose` command has three TLS flags for the `mysql` driver name. Each flag takes a PEM file:
`-certfile` for the root CA certificates, `-ssl-cert` for the client certificate, and `-ssl-key`
for its key. With `-certfile`, goose adds `tls=custom` to the connection string. goose uses the
client certificate only when you set both `-ssl-cert` and `-ssl-key`.

```shell
goose -certfile ca.pem -ssl-cert client-cert.pem -ssl-key client-key.pem \
  -dir migrations mysql "app:secret@tcp(db.example.com:3306)/app" status
```

## The version table

goose creates this table on the first run:

```sql
CREATE TABLE goose_db_version (
    id bigint(20) unsigned NOT NULL AUTO_INCREMENT,
    version_id bigint NOT NULL,
    is_applied boolean NOT NULL,
    tstamp datetime NULL default CURRENT_TIMESTAMP,
    PRIMARY KEY(id)
);
```

## A failed migration can leave a part of its changes

goose runs each migration in a transaction. But MySQL and MariaDB commit each schema statement,
such as `CREATE TABLE`, `ALTER TABLE`, or `CREATE INDEX`, immediately. A rollback cannot remove a
schema change.

This migration adds a column, then a unique index. The table already has two rows:

```sql title="migrations/00002_add_email.sql"
-- +goose Up
ALTER TABLE users ADD COLUMN email VARCHAR(255) NOT NULL;
CREATE UNIQUE INDEX users_email_idx ON users (email);

-- +goose Down
DROP INDEX users_email_idx ON users;
ALTER TABLE users DROP COLUMN email;
```

The new column gets an empty string in both rows, so the unique index fails:

```text frame="terminal" title="Output of goose up"
2026/12/12 15:27:44 goose run: ERROR 00002_add_email.sql: failed to run SQL migration: failed to execute SQL query "CREATE UNIQUE INDEX users_email_idx ON users (email);": Error 1062 (23000): Duplicate entry '' for key 'users.users_email_idx'
```

goose did not record the migration, so it is pending. But the column stays. The next
`goose up` fails at the first statement:

```text frame="terminal" title="Output of goose up"
2026/12/12 15:27:44 goose run: ERROR 00002_add_email.sql: failed to run SQL migration: failed to execute SQL query "ALTER TABLE users ADD COLUMN email VARCHAR(255) NOT NULL;": Error 1060 (42S21): Duplicate column name 'email'
```

To recover:

1. Reverse the statements that ran. Here, that is the first statement:

   ```sql
   ALTER TABLE users DROP COLUMN email;
   ```

2. Correct the migration file. Here, the column permits `NULL`, so the unique index accepts the
   existing rows:

   ```sql title="migrations/00002_add_email.sql"
   -- +goose Up
   ALTER TABLE users ADD COLUMN email VARCHAR(255) NULL;
   CREATE UNIQUE INDEX users_email_idx ON users (email);

   -- +goose Down
   DROP INDEX users_email_idx ON users;
   ALTER TABLE users DROP COLUMN email;
   ```

3. Run `goose up` again:

   ```text frame="terminal" title="Output"
   2026/12/12 15:27:44 OK   00002_add_email.sql (32.51ms)
   2026/12/12 15:27:44 goose: successfully migrated database to version: 2
   ```

Data changes, such as `INSERT` and `UPDATE`, roll back when the migration fails. But a schema
statement also commits the data changes before it. Thus, keep one schema statement in each
migration. Then a failed migration leaves no changes to reverse.

## Stored procedures and triggers

The body of a procedure or a trigger has semicolons. Put `-- +goose StatementBegin` and
`-- +goose StatementEnd` around the statement, so that goose sends it as one statement:

```sql title="migrations/00003_rename_user.sql"
-- +goose Up
CREATE TABLE users_audit (
    id      BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    user_id BIGINT UNSIGNED NOT NULL
);

-- +goose StatementBegin
CREATE PROCEDURE rename_user(IN p_id BIGINT UNSIGNED, IN p_name VARCHAR(255))
BEGIN
    UPDATE users SET name = p_name WHERE id = p_id;
    INSERT INTO users_audit (user_id) VALUES (p_id);
END;
-- +goose StatementEnd

-- +goose Down
DROP PROCEDURE rename_user;
DROP TABLE users_audit;
```

Do not use `DELIMITER`. It is a command of the `mysql` client, and the server does not know it.
goose sends it to the server, and the migration fails:

```text frame="terminal" title="Output of goose up"
2026/12/12 15:27:44 goose run: ERROR 00003_rename_user.sql: failed to run SQL migration: failed to execute SQL query "DELIMITER //\nCREATE PROCEDURE rename_user(IN p_id BIGINT UNSIGNED, IN p_name VARCHAR(255))\nBEGIN\n    UPDATE users SET name = p_name WHERE id = p_id;": Error 1064 (42000): You have an error in your SQL syntax; check the manual that corresponds to your MySQL server version for the right syntax to use near 'DELIMITER //
CREATE PROCEDURE rename_user(IN p_id BIGINT UNSIGNED, IN p_name VAR' at line 1
```

### More than one statement in a block

A `StatementBegin` block with two statements, such as two `CREATE TABLE` statements, fails with
the default connection string:

```text frame="terminal" title="Output of goose up"
2026/12/12 15:27:44 goose run: ERROR 00004_create_teams.sql: failed to run SQL migration: failed to execute SQL query "CREATE TABLE teams (id BIGINT UNSIGNED PRIMARY KEY);\nCREATE TABLE projects (id BIGINT UNSIGNED PRIMARY KEY);": Error 1064 (42000): You have an error in your SQL syntax; check the manual that corresponds to your MySQL server version for the right syntax to use near 'CREATE TABLE projects (id BIGINT UNSIGNED PRIMARY KEY)' at line 2
```

The driver sends more than one statement in a query only with `multiStatements=true`. The `goose`
command keeps this parameter when you add it:

```shell
goose -dir migrations mysql "app:secret@tcp(localhost:3306)/app?parseTime=true&multiStatements=true" up
```

A procedure body does not need this parameter, because it is one statement.

## MariaDB

The migrations on this page give the same results on MariaDB 11. Only the error texts are a little
different. For example, MariaDB names the key `'users_email_idx'` in place of
`'users.users_email_idx'`. MariaDB also accepts `ADD COLUMN IF NOT EXISTS` and
`DROP COLUMN IF EXISTS`, and MySQL 8.4 does not. With these clauses, a migration can run again
after it failed at a later statement.

## Use the library

Open the database with the Go driver, and give the provider the MySQL dialect. Add
`parseTime=true` to the connection string yourself:

```go
import (
	"database/sql"

	_ "github.com/go-sql-driver/mysql"
	"github.com/pressly/goose/v3"
)

db, err := sql.Open("mysql", "app:secret@tcp(localhost:3306)/app?parseTime=true")
if err != nil {
	log.Fatal(err)
}

provider, err := goose.NewProvider(goose.DialectMySQL, db, migrations)
```

Without `parseTime=true`, `provider.Up` works, but `provider.Status` fails with
`unsupported Scan, storing driver.Value type []uint8 into type *time.Time`. See
[Embedded in a Go binary](/goose/run/embed/) for the full program.

To make sure that only one instance applies migrations at a time, the library has a table lock
for MySQL, `lock.NewMySQLTableLocker`. See [Locking](/goose/run/locking/).

## Related pages

- [SQL migrations](/goose/migrations/sql/) covers the annotations on this page.
- [More databases](/goose/databases/more/) covers TiDB and StarRocks, which use the same Go driver.
- [How goose works](/goose/concepts/how-goose-works/#one-transaction-for-each-migration) explains
  the transaction for each migration.
