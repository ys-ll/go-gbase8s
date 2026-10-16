# GBase8s Go Driver

GBase8s Go Driver 是面向 GBase8s 数据库的 Go 数据库驱动，遵循 Go 标准库 `database/sql` 接口，支持连接池、预处理语句、事务、Context 以及 GBase8s 常用数据类型映射。

本项目采用 **Restricted Source License (GRSL)** 授权。源码和编译版本可公开获取，但使用、修改、商业部署及再分发均须遵守 [LICENSE](./LICENSE) 中的具体条款。

## 功能特性

- **纯 Go 实现**：无需 CGO。
- **标准接口**：兼容 Go `database/sql`。
- **连接管理**：支持数据库连接池。
- **SQL 执行**：支持预处理语句。
- **上下文控制**：支持 Context。
- **事务处理**：支持数据库事务。
- **数据类型映射**：支持 GBase8s 常用数据类型。
- **安全连接**：支持 TLS/SSL 连接。
- **连接配置**：支持 DSN、Config 和 Connector。

## 环境要求

- Go 1.19 或更高版本。
- GBase8s V10 或更高版本。

实际支持的数据库版本、协议及功能可能受服务器配置和运行环境影响。

## 安装

在项目中执行：

```bash
go get gitee.com/GBase8s/go-gbase8s
```

## 快速开始

下面的示例展示如何通过 `database/sql` 建立连接并执行简单查询。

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

**注意：**

- `sql.Open` 通常只初始化数据库句柄，不保证立即建立实际网络连接。
- 使用 `PingContext` 可以主动验证连接是否可用。
- 请将示例中的用户名、密码、主机、端口和数据库名替换为实际配置。
- 上述示例假设当前驱动版本支持 `PingContext` 和对应的 DSN 格式。

## 连接配置

驱动提供 DSN、Config 和 Connector 三种配置方式。

### 1. DSN 字符串

适用于配置简单、希望直接通过连接字符串建立数据库句柄的场景。

```go
dsn := "gbase8s://user:password@host:port/dbname?param=value"

db, err := sql.Open("gbase8s", dsn)
if err != nil {
	log.Fatal(err)
}
defer db.Close()
```

### 2. Config 结构体

适用于需要通过结构化字段配置连接参数的场景。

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

适用于希望显式创建 Connector，再通过标准库 `sql.OpenDB` 创建数据库句柄的场景。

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

## DSN 格式

### 基本语法

```text
gbase8s://user:password@host:port/database?param=value
```

### 示例

```text
gbase8s://gbasedbt:gbasedb@127.0.0.1:9088/testdb?GBASEDBTSERVER=gbaseserver&PROTOCOL=onsoctcp&sqlmode=oracle
```

### 使用注意事项

- DSN 中的用户名、密码、主机、端口和数据库名应替换为实际值。
- 如果用户名或密码包含 `@`、`:`、`/`、`?`、`#` 等特殊字符，应根据驱动采用的 DSN 解析规则进行 URL 编码。
- 查询参数名称不区分大小写。
- 同一个参数由多个配置来源提供时，按下方的优先级规则确定最终值。

## 配置参数与优先级

### 参数优先级

当同一个参数同时出现在多个配置来源中时，优先级从高到低为：

1. `Config.Params`
2. DSN 查询参数
3. `Config` 结构体字段
4. 驱动默认值

例如，如果 `Config.Params` 和 DSN 查询参数都指定了同一个配置项，则以 `Config.Params` 中的值为准。

> 以上优先级应与实际代码实现保持一致。若某个参数存在特殊处理规则，应以对应参数的实现和测试为准。

### 支持的参数

| 参数 | 说明 |
|---|---|
| `timeout` | 连接超时配置，涵盖 TCP 拨号及握手操作。 |
| `readTimeout` | 网络协议读取操作的超时配置。 |
| `writeTimeout` | 网络协议写入操作的超时配置。 |
| `sqlHostFile` | `sqlhosts` 配置文件路径，对应 `SQLH_FILE`。 |
| `sqlmode` | SQL 兼容模式，例如 `oracle`、`gbase` 及其他受支持的 GBase8s 模式。 |
| `protocol` | 连接协议，例如 `onsoctcp`。 |
| `gbasedbtserver` | GBase8s 服务器名称，对应 `GBASEDBTSERVER`；部分连接配置需要此参数。 |
| `lockModeWait` | 锁等待超时，单位为秒，对应 `LOCK_MODE_WAIT`。 |
| `delimident` | 是否启用双引号引用标识符。支持值：`true`、`false`、`1`、`0`。 |
| `parseTime` | 是否将日期或时间类型转换为 `time.Time`。 |
| `loc` | 时间位置配置，例如 `Local`、`UTC`、`Asia/Shanghai`。具体大小写规则以实现为准。 |
| `wireTrace` | 是否启用协议层数据跟踪，用于调试。 |
| `params` | 附加连接参数；通过 `Config.Params` 提供时具有最高优先级。 |
| `DB_LOCALE` | 数据库区域设置，例如 `zh_CN.utf8`。 |
| `CLIENT_LOCALE` | 客户端区域设置，例如 `zh_CN.utf8`。 |
| `DBDATE` | 日期格式配置，例如 `Y4MD-`。 |

参数是否适用于所有连接方式，以及各参数的默认值、格式与平台限制，应以当前版本代码和测试为准。

## 默认超时配置

当前文档记录的默认值如下：

| 配置项 | 默认值 | 说明 |
|---|---|---|
| `Timeout` | `6 * time.Second` | 连接超时 |
| `ReadTimeout` | `3 * time.Second` | 网络读取超时 |
| `WriteTimeout` | `3 * time.Second` | 网络写入超时 |

请注意，连接超时、读取超时和写入超时的生效范围不同。实际行为还可能受连接阶段、Context 截止时间以及服务器响应情况影响。

## 连接池与资源管理

驱动通过 Go 标准库 `database/sql` 提供的数据库句柄使用连接池。

建议：

- 在应用生命周期内复用 `*sql.DB`，避免为每个查询反复创建数据库句柄。
- 不再使用数据库句柄时调用 `Close`。
- 根据应用负载合理配置连接池。
- 在适当的操作中使用 Context 和截止时间，避免请求无限期等待。
- 对生产环境中的连接数、超时及错误处理进行实际测试。

## 故障排查

连接失败时，建议依次检查：

1. GBase8s 服务是否正常运行。
2. 客户端到数据库服务器的网络是否可达。
3. 主机、端口、数据库名、用户名和密码是否正确。
4. `GBASEDBTSERVER`、`PROTOCOL`、`sqlHostFile` 等配置是否符合当前环境要求。
5. SQL 模式、数据库区域设置及客户端区域设置是否匹配。
6. 连接超时、读取超时及写入超时是否符合实际网络环境。
7. 如需进一步定位问题，可在确认敏感信息已妥善处理后，使用 `wireTrace` 等调试能力。

排查过程中不要在公开日志、工单或代码仓库中暴露数据库密码及其他敏感连接信息。

## 文档

- [变更记录（CHANGELOG）](./CHANGELOG)
- [许可证（LICENSE）](./LICENSE)
- [法律声明（NOTICE）](./NOTICE)

## 技术支持

如需了解 GBase8s 产品或获取相关技术支持，请访问：

[GBase 官方社区](https://www.gbase.cn/community)

## 许可证与商业授权

本项目采用 **Restricted Source License (GRSL)**。

源码和编译版本可以公开获取，但这不代表用户可以不受限制地使用、修改、分发或商业部署本软件。

使用者必须遵守 [LICENSE](./LICENSE) 中的具体条款。生产环境使用资格、商业用途、修改版本发布以及随其他软件分发等行为，均受该许可证约束；未经许可的行为可能需要事先取得书面授权。

商业授权咨询：

- 邮箱：info@gbase.cn
- 网站：[GBase 联系我们](https://www.gbase.cn/about-us/contact)

---

Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase).

[官方网站](https://www.gbase.cn)