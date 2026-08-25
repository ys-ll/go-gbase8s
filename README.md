# GBase8s Go Driver

A pure Go database driver for GBase8s, implementing Go's `database/sql` interface.


## ✨ Features

- Pure Go implementation (no cgo)
- Compatible with Go `database/sql`
- Connection pooling support
- Prepared statements
- Context support
- Transaction support
- Basic GBase8s data type mapping
- TLS/SSL connection support


## 🫶 Requirements

- Go 1.19 or higher
- GBase8s V10 or higher


## 📦 Installation

```bash
go get gitee.com/GBase8s/go-gbase8s
```


## 🚀 Quick Start

```golang
package main

import (
	"database/sql"
	"log"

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

	var now string
	err = db.QueryRow(
		"SELECT CURRENT FROM systables WHERE tabid = 1",
	).Scan(&now)

	if err != nil {
		log.Fatal(err)
	}
	log.Println(now)
}
```

## 🔧 Connection Configuration

The driver supports three configuration methods:

### 1. DSN String
``` golang
	dsn := "gbase8s://[username]:[password]@[host]:[port]/[database]?param=value"
	db, err := sql.Open("gbase8s", dsn)
```

### 2. Config
``` golang
	config := &gbase8s.Config{
		User:           "[username]",
		Passwd:         "[password]",
		Addr:           "[host]:[port]",
		DBName:         "[database]",
		Sqlmode:        "[oracle|default]",
		Protocol:       "onsoctcp",
		Params:         map[string]string{},
	}
	db, err := sql.Open("gbase8s",  config.FormatDSN())
```

### 3. Connector
``` golang
    config := &gbase8s.Config{
		User:           "[username]",
		Passwd:         "[password]",
		Addr:           "[host]:[port]",
		DBName:         "[database]",
		Sqlmode:        "[oracle|default]",
		Protocol:       "onsoctcp",
	}
	connector, err := gbase8s.NewConnector(config)
    if err != nil {
        log.Fatal(err)
    }
    db := sql.OpenDB(connector)
```


## 🔗 DSN Format

This driver supports both DSN string and Config struct for connection configuration.

### Syntax
```bash
gbase8s://user:password@host:port/database?param=value
```

### Example
```bash
gbase8s://gbasedbt:gbasedb@127.0.0.1:9088/testdb?GBASEDBTSERVER=gbaseserver&PROTOCOL=onsoctcp&sqlmode=oracle
```

### Parameter Rules 📐
1. Parameters are case-insensitive.
2. Config Params has the highest priority.
3. Later parameters override earlier values.


## 🟢 设置了默认值

- Timeout:      6 * time.Second
- ReadTimeout:  3 * time.Second
- WriteTimeout: 3 * time.Second


## 📍 Supported Param Description

The driver supports configuring connection options through DSN parameters or the Config structure.

Parameters are case-insensitive. When multiple sources provide the same parameter, the priority order is:
1. Parameters specified in `Config.Params`
2. DSN query parameters
3. Values defined in `Config` fields
4. Driver default values

| Parameter           | Description                                                                                            |
| ------------------- | ------------------------------------------------------------------------------------------------------ |
| `timeout`           | Connection timeout, including TCP dialing and handshake operations.                                    |
| `readTimeout`       | Protocol read timeout for network operations.                                                          |
| `writeTimeout`      | Protocol write timeout for network operations.                                                         |
| `sqlHostFile`       | Path to the sqlhosts configuration file. Maps to `SQLH_FILE`.                                            |
| `sqlmode`           | SQL compatibility mode. Supported values include `oracle`, `gbase`, and other GBase8s SQL modes.       |
| `protocol`          | Connection protocol. Example: `onsoctcp`.                                                              |
| `gbasedbtserver`    | GBase8s server name (`GBASEDBTSERVER`). Required for some connection configurations.                    |
| `lockModeWait`      | Lock wait timeout in seconds. Maps to `IFX_LOCK_MODE_WAIT`.                                            |
| `delimident`        | Enable quoted identifiers using double quotes. Supported values: `true`, `false`, `1`, `0`.             |
| `parseTime`         | Enable conversion of date/time values into `time.Time`.                                                |
| `loc`               | case-sensitive: E.G. `Local`, `UTC`, `Asia/Shanghai`.                                                  |
| `wireTrace`         | Enable protocol-level wire tracing for debugging.                                                      |
| `params`            | Additional connection parameters. Values in this map have the highest priority.                        |
| `DB_LOCALE`         | Database locale. Example: `zh_CN.utf8`.                                                                |
| `CLIENT_LOCALE`     | Client locale. Example: `zh_CN.utf8`.                                                                  |
| `DBDATE`            | Date format configuration. Example: `Y4MD-`.                                                            |


## 📄 Documentation

* [CHANGELOG](./CHANGELOG)
* [LICENSE](./LICENSE)
* [NOTICE](./NOTICE)


## 🆘 Troubleshooting

For technical support or assistance, please visit the GBase8s community:[GBASE](https://www.gbase.cn/community)。


## 📜 License

Copyright (c) 2025-present [南大通用数据技术股份有限公司](https://www.gbase.cn)

See [LICENSE](./LICENSE) for detailed license terms.

For commercial licensing inquiries, please contact: Email: [info@gbase.cn](mailto:info@gbase.cn)