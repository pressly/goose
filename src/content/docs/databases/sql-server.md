---
title: SQL Server
description: Use goose with Microsoft SQL Server and Azure SQL. Driver names, connection strings, the version table, and the Go driver packages.
---

goose works with Microsoft SQL Server and Azure SQL through the
[go-mssqldb](https://github.com/microsoft/go-mssqldb) driver. This page lists the facts that are
specific to SQL Server.

## Connect

goose has two driver names for SQL Server:

| Driver name | Database | Go package in the `goose` binary |
| --- | --- | --- |
| `mssql` | SQL Server | `github.com/microsoft/go-mssqldb` |
| `azuresql` | Azure SQL | `github.com/microsoft/go-mssqldb/azuread` |

Both driver names use the same dialect and the same version table. The `goose` command also
accepts `sqlserver` as a different name for `mssql`. `goose -h` shows these examples:

```shell
goose mssql "sqlserver://user:password@dbname:1433?database=master" status
```

```shell
goose azuresql "sqlserver://myserver.database.windows.net?database=mydb&fedauth=ActiveDirectoryDefault" status
```

For the connection string parameters, such as `fedauth`, see the
[go-mssqldb documentation](https://github.com/microsoft/go-mssqldb).

## The version table

goose creates this table on the first run:

```sql
CREATE TABLE goose_db_version (
    id INT NOT NULL IDENTITY(1,1) PRIMARY KEY,
    version_id BIGINT NOT NULL,
    is_applied BIT NOT NULL,
    tstamp DATETIME NULL DEFAULT CURRENT_TIMESTAMP
);
```

## Use the library

Open the database with the go-mssqldb driver, and give the provider the `goose.DialectMSSQL`
dialect. The driver name for `sql.Open` is `sqlserver`. For Azure SQL, import
`github.com/microsoft/go-mssqldb/azuread` and use the driver name `azuresql`.

```go
import (
	"database/sql"

	_ "github.com/microsoft/go-mssqldb"
	"github.com/pressly/goose/v3"
)

db, err := sql.Open("sqlserver", "sqlserver://app:secret@localhost:1433?database=app")
if err != nil {
	log.Fatal(err)
}

provider, err := goose.NewProvider(goose.DialectMSSQL, db, migrations)
```

## Build goose without SQL Server

The build tag `no_mssql` removes both drivers from the `goose` binary. The tag `no_azuresql`
removes only the `azuresql` driver.

The goose repository has no integration tests for SQL Server.

## Related pages

- [More databases](/goose/databases/more/) lists all databases that goose supports.
- [Commands](/goose/reference/commands/) lists the flags of the `goose` command.
