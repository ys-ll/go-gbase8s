# GBase8s Go Driver

GBase8s Go Driver is a Go database driver for GBase8s. It implements Go's standard `database/sql` interface and supports connection pooling, prepared statements, transactions, Context, and common GBase8s data type mappings.

This project is distributed under the **Restricted Source License (GRSL)**. Source code and compiled binaries may be publicly available for download, but all use, modification, commercial deployment, and redistribution remain subject to the terms of the [LICENSE](./LICENSE).

## Features

- **Pure Go implementation** without CGO.
- **Standard interface** compatible with Go's `database/sql`.
- **Connection pooling** through `database/sql`.
- **Prepared statements** for SQL execution.
- **Context support** for context-aware operations.
- **Transaction support** for database transactions.
- **Data type mapping** for common GBase8s data types.
- **TLS/SSL support** for encrypted connections.
- **Flexible configuration** through DSN, Config, and Connector.

## Requirements

- Go 1.19 or later.
- GBase8s V10 or later.

Actual compatibility may depend on the database version, server configuration, protocol, and runtime environment.

## Installation

Run the following command in your Go project:

```bash
go get gitee.com/GBase8s/go-gbase8s
```

## Quick Start

The following example demonstrates how to use `database/sql` to establish a connection and execute a query.

```go
package main

import (
	"context"
	"database/sql"
	"log"
	"time"

	_ "gitee.com/GBase8s/go-gbase8s"
)

func main() {
	db, err := sql.Open(
		"gbase8s",
		"gbase8s://user:password@host:port/dbname",
	)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	ctx, cancel := context.WithTimeout(
		context.Background(),
		6*time.Second,
	)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		log.Fatal(err)
	}

	var now string
	err = db.QueryRowContext(
		ctx,
		"SELECT CURRENT FROM systables WHERE tabid = 1",
	).Scan(&now)
	if err != nil {
		log.Fatal(err)
	}

	log.Println(now)
}
```

**Notes:**

- `sql.Open` generally initializes a database handle without immediately establishing a network connection.
- Use `PingContext` to explicitly verify that a connection can be established.
- Replace the example credentials, host, port, and database name with your actual configuration.
- This example assumes that the driver version supports `PingContext` and the DSN format shown above.

## Connection Configuration

The driver provides three configuration methods: DSN, Config, and Connector.

### 1. DSN String

Use a DSN string when you prefer to configure the connection directly through a connection string.

```go
dsn := "gbase8s://user:password@host:port/dbname?param=value"

db, err := sql.Open("gbase8s", dsn)
if err != nil {
	log.Fatal(err)
}
defer db.Close()
```

### 2. Config Structure

Use the Config structure when you prefer to specify connection settings through structured fields.

```go
package main

import (
	"database/sql"
	"log"

	gbase8s "gitee.com/GBase8s/go-gbase8s"
)

func main() {
	config := &gbase8s.Config{
		User:     "user",
		Passwd:   "password",
		Addr:     "127.0.0.1:9088",
		DBName:   "testdb",
		Sqlmode:  "oracle",
		Protocol: "onsoctcp",
		Params:   map[string]string{},
	}

	db, err := sql.Open("gbase8s", config.FormatDSN())
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
}
```

### 3. Connector

Use Connector when you want to explicitly create a connector and then open a database handle through the standard library's `sql.OpenDB`.

```go
package main

import (
	"database/sql"
	"log"

	gbase8s "gitee.com/GBase8s/go-gbase8s"
)

func main() {
	config := &gbase8s.Config{
		User:     "user",
		Passwd:   "password",
		Addr:     "127.0.0.1:9088",
		DBName:   "testdb",
		Sqlmode:  "oracle",
		Protocol: "onsoctcp",
	}

	connector, err := gbase8s.NewConnector(config)
	if err != nil {
		log.Fatal(err)
	}

	db := sql.OpenDB(connector)
	defer db.Close()
}
```

## DSN Format

### Syntax

```text
gbase8s://user:password@host:port/database?param=value
```

### Example

```text
gbase8s://gbasedbt:gbasedb@127.0.0.1:9088/testdb?GBASEDBTSERVER=gbaseserver&PROTOCOL=onsoctcp&sqlmode=oracle
```

### Notes

- Replace the username, password, host, port, and database name with your actual settings.
- If the username or password contains special characters such as `@`, `:`, `/`, `?`, or `#`, encode them according to the driver's DSN parsing rules.
- Parameter names are case-insensitive.
- When the same parameter is specified by multiple configuration sources, the precedence rules below determine the effective value.

## Configuration Parameters and Precedence

### Parameter Precedence

When the same parameter is provided by multiple sources, the precedence order from highest to lowest is:

1. `Config.Params`
2. DSN query parameters
3. Fields in the `Config` structure
4. Driver default values

For example, if a parameter is specified in both `Config.Params` and the DSN query string, the value in `Config.Params` takes precedence.

The precedence rules should match the actual implementation. Parameters with special handling must be verified against their implementation and tests.

### Supported Parameters

| Parameter | Description |
|---|---|
| `timeout` | Connection timeout, including TCP dialing and handshake operations. |
| `readTimeout` | Timeout for network protocol read operations. |
| `writeTimeout` | Timeout for network protocol write operations. |
| `sqlHostFile` | Path to the `sqlhosts` configuration file. Maps to `SQLH_FILE`. |
| `sqlmode` | SQL compatibility mode, such as `oracle`, `gbase`, and other supported GBase8s SQL modes. |
| `protocol` | Connection protocol, for example `onsoctcp`. |
| `gbasedbtserver` | GBase8s server name, corresponding to `GBASEDBTSERVER`. Required for some connection configurations. |
| `lockModeWait` | Lock wait timeout in seconds. Maps to `LOCK_MODE_WAIT`. |
| `delimident` | Enables quoted identifiers using double quotes. Supported values: `true`, `false`, `1`, and `0`. |
| `parseTime` | Enables conversion of date/time values to `time.Time`. |
| `loc` | Time location setting, such as `Local`, `UTC`, or `Asia/Shanghai`. Verify case handling against the implementation. |
| `wireTrace` | Enables protocol-level wire tracing for debugging. |
| `params` | Additional connection parameters. When supplied through `Config.Params`, these have the highest precedence. |
| `DB_LOCALE` | Database locale, for example `zh_CN.utf8`. |
| `CLIENT_LOCALE` | Client locale, for example `zh_CN.utf8`. |
| `DBDATE` | Date format configuration, for example `Y4MD-`. |

Parameter availability, defaults, accepted values, and platform-specific behavior should be verified against the current implementation and tests.

## Default Timeouts

The defaults currently documented for the driver are:

| Setting | Default | Description |
|---|---|---|
| `Timeout` | `6 * time.Second` | Connection timeout |
| `ReadTimeout` | `3 * time.Second` | Network read timeout |
| `WriteTimeout` | `3 * time.Second` | Network write timeout |

Connection, read, and write timeouts apply to different operations. Actual behavior may also depend on the connection stage, Context deadlines, and server response times.

## Connection Pooling and Resource Management

The driver uses the connection pooling facilities provided by Go's standard `database/sql` package.

Recommendations:

- Reuse `*sql.DB` throughout the application lifecycle instead of creating a new database handle for every query.
- Call `Close` when the database handle is no longer needed.
- Configure connection pool limits according to your application's workload.
- Use Context and deadlines where appropriate to avoid waiting indefinitely.
- Test connection limits, timeouts, and error handling under realistic production workloads.

## Troubleshooting

If a connection fails, check the following items in order:

1. Verify that the GBase8s server is running.
2. Verify network connectivity between the client and the database server.
3. Check the host, port, database name, username, and password.
4. Verify that `GBASEDBTSERVER`, `PROTOCOL`, `sqlHostFile`, and other settings match your environment.
5. Check the SQL mode, database locale, and client locale.
6. Verify that connection, read, and write timeouts are appropriate for your network environment.
7. If further diagnosis is necessary, consider using debugging facilities such as `wireTrace` after ensuring that sensitive information is properly protected.

Do not expose database passwords or other sensitive connection information in public logs, issue trackers, or source repositories.

## Documentation

- [Changelog](./CHANGELOG)
- [License](./LICENSE)
- [Legal Notices](./NOTICE)

## Technical Support

For GBase8s product information and technical support, visit the [GBase Official Community](https://www.gbase.cn/community).

## License and Commercial Licensing

This project is distributed under the **Restricted Source License (GRSL)**.

The source code and compiled binaries may be publicly available for download. Public availability does not grant unrestricted rights to use, modify, distribute, or commercially deploy the Software.

All users must comply with the terms of the [LICENSE](./LICENSE). Eligibility for production use, commercial use, publication of modified versions, and redistribution with other software are subject to that License. Written authorization may be required for activities not expressly permitted.

For commercial licensing inquiries:

- Email: info@gbase.cn
- Website: [GBase Contact Us](https://www.gbase.cn/about-us/contact)

---

Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase).

[Official Website](https://www.gbase.cn)