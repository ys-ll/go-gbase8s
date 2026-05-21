# Go-Gbase8s-Driver

A pure Go driver for GBase8s database implementing Go's `database/sql` interface.

---
## ✨ Features

* Pure Go implementation (no CGO)
* Compatible with `database/sql`
* Connection pooling supported
* Prepared statements
* Context support
* Basic data types support
* Transactions support


## 🫶 Requirements

- Go 1.18 or higher
- GBase8s V8.8 or higher

---

## 📦 Installation

```bash
go get gitee.com/GBase8s/go-gbase8s
```

---

## 🚀 Quick Start

```go
package main

import (
	"database/sql"
	"log"

	_ "gitee.com/GBase8s/go-gbase8s"
)

func main() {
	dsn := "gbase8s://user:password@host:port/dbname"

	db, err := sql.Open("gbase8s", dsn)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	var now string
	err = db.QueryRow("SELECT CURRENT FROM systables WHERE tabid = 1").Scan(&now)
	if err != nil {
		log.Fatal(err)
	}

	log.Println("current:", now)
}
```

### 连接方式详解

### 方式一 
``` go
	dsn := "gbase8s://[username]:[password]@[host]:[port]/[database]?gbasedbtServer=[server_name]&protocol=onsoctcp&sqlmode=[oracle|mysql]"
	db, err := sql.Open("gbase8s", dsn)
```

### 方式二 
``` go
	config := &gbase8s.Config{
		User:           "[username]",
		Passwd:         "[password]",
		Addr:           "[host]:[port]",
		DBName:         "[database]",
		Sqlmode:        "[oracle|default]",
		Protocol:       "onsoctcp",
		GbasedbtServer: "[server_name]",
		Params:         map[string]string{},
	}
	db, err := sql.Open("gbase8s",  config.FormatDSN())
```

### 方式三 
``` go
    config := &gbase8s.Config{
		User:           "[username]",
		Passwd:         "[password]",
		Addr:           "[host]:[port]",
		DBName:         "[database]",
		Sqlmode:        "[oracle|default]",
		Protocol:       "onsoctcp",
		GbasedbtServer: "[server_name]",
	}
	connector, err := gbase8s.NewConnector(config)
    if err != nil {
        log.Fatal(err)
    }
    db := sql.OpenDB(connector)
```


---

## 🔗 DSN Format
This driver supports both DSN string and Config struct for connection configuration.

### 📌 DSN Syntax
```
gbase8s://user:password@host:port/database?param=value&param2=value2
```

### 📌 Example
```
gbase8s://gbasedbt:gbasedb@127.0.0.1:9088/testdb?GBASEDBTSERVER=gbaseserver&PROTOCOL=onsoctcp&sqlmode=oracle
```
### 📌 DSN参数说明
1. 后面的会覆盖前面
2. 优先级：如果自己用config结构, params参数的优先级最高，会覆盖结构体字段
3. 参数的key不区分大小写，建议用小驼峰方便阅读


### 📌 设置了默认值
- Timeout:      6 * time.Second
- ReadTimeout:  3 * time.Second
- WriteTimeout: 3 * time.Second



### 📌 Supported Params

| Param          | Description                                                                      |
| -------------- | -------------------------------------------------------------------------------- |
| parseTime      | Parse `DATETIME` / `TIMESTAMP` into `time.Time` (otherwise returns raw `[]byte`) |
| timeout        | Connection timeout (dial + handshake)                                            |
| readTimeout    | Protocol read timeout                                                            |
| writeTimeout   | Protocol write timeout                                                           |
| sqlmode        | SQL mode (e.g. `oracle`, `gbase`)                                                |
| protocol       | Connection protocol (e.g. `onsoctcp`)                                            |
| gbasedbtserver | GBase server name (`GBASEDBTSERVER`) ⚠️ required                                 |
| lockModeWait   | Lock wait timeout in seconds (maps to `IFX_LOCK_MODE_WAIT`)                      |
| sqlHostFile    | Path to sqlhosts file (maps to `SQLH_FILE`)                                       |
| delimident     | Enable quoted identifiers using double quotes (expected true/false/1/0)           |
| DB_LOCALE      | Database locale (e.g. `zh_CN.utf8`)                                              |
| CLIENT_LOCALE  | Client locale (e.g. `zh_CN.utf8`)                                                |
| DBDATE         | Date format (e.g. `Y4MD-`)                                                       |
| gbug           | GBase internal dbug protocol (e.g. `0`)                                          |
| IFX_ALLOW_NEWLINE    | 't'（或 'T'、1）：允许换行符  'f'（或 'F'、0）：禁止换行符                                           |



---

## 📄 Documentation

* [TYPES.md](./TYPES.md)
* [CHANGELOG.md](./CHANGELOG.md)


## ⚠️ Important Notes

- date类型  如果传入非法的时间串比如 0000-00-00或者非法的串， 默认当做nil值插入
- datetime类型  如果传入非法的时间串比如 0000-00-00或者非法的串， 默认当做nil值插入, ：注意直插入0000 这个年份是合法的，但是被go转成0值后变成了0001年份了
- 尽量不用float字段进行查询，存在误差
- decimal如果超过精度，会有不精确的情况发生
- text / byte  不允许在where条件中查询
- 插入时间数据，必须和查询的时间的小数秒一致才能查出来；例如：time.Date(2023, 3, 14, 1, 59, 26, 110000000, time.UTC)
- 插入的 FRACTION(1)  这样是查询不出来的， 因为数据库存的0.1  而查询的是0.11
- 插入的 FRACTION(2)  这样是可以查询出来的， 因为数据库存的0.11  而查询的是0.11
- 其他的DATETIME HOUR TO SECOND 等 不支持查询，和go的时间不匹配，支持插入和 字符串查询
- TIMESTAMP  默认是 second
- bool类型的默认值  好像只支持 0， 1   比较奇葩，取出来的默认值是  1 ===> : "1 ::boolean"


---

## ⚠️ Known Issues & Limitations

* Some complex types not fully supported
* Performance tuning ongoing

---

### 🐞 Known Issues

1. 布尔默认值
❌ default(true) → ✅ default('t') default('F') 或 default(1)

2. 布尔值取反操作
CASE WHEN col = 't' THEN 'f' ELSE 't' END
不支持 ❌ SetExpr("show", not+" `show`")

3. 字符串字段类型变更限制
不能直接：ALTER COLUMN xxx VARCHAR → ❌ TEXT
可行路径：→ 改用 CLOB / CLOB2 

4. 更新/删除：必须用 WHERE 精确限定（如主键条件），无法用 LIMIT 控制行数。❌ UPDATE ... LIMIT 1;
UPDATE table SET col = ? WHERE id = ?; -- 唯一条件

5. 更新/删除：必须用 WHERE 精确限定（如主键条件），无法用 LIMIT 控制行数。❌ DELETE ... LIMIT 1;

6. 不支持 ❌ UPDATE ... FROM 联表更新
考虑子查询或者merge into等

7. 保留关键字：如：USER （类似 CURRENT_USER）
最佳实践：建表时避免使用保留字（如用 username 代替 user）

8. ❌ 不支持对 TEXT/ 字段使用 WHERE 条件查询
例如：WHERE content = ?（若 content 是 TEXT/）会失败

9. other:
剩余两个棘手问题
TestCustomType1:
  Received unexpected error:   op: bind_blob; msg: no blob handler set for BLOB/CLOB type.
TestNilFromDB:
	也是和text类型相关  我设置成clob 就不错了  到时候追一下

10. 在GBase 8s中, 如果主键或者联合主键有字符串，  则这个字段不能传"", 但是可以用用char去支持“”， 但是有坑，所以不支持了

---


## 🔑 Troubleshooting
* export SQLIDEBUG=level:path 格式，例如 "2:/tmp/debug"

---

## 🆘 帮助
如有问题请前往Gbase8s社区[官网](https://www.gbase.cn/community)寻求帮助。

---

## 📜 License

Copyright (c) 2025 [南大通用数据技术股份有限公司](https://www.gbase.cn)

本项目采用 **GBase Restricted Source License v1.0** 授权：

| 使用场景 | 是否允许 |
|---|---|
| 学生学习 / 个人研究 | ✅ 允许 |
| GBase 客户生产使用 | ✅ 允许 |
| 非商业开源项目 | ✅ 允许 |
| 商业修改后再分发 | ❌ 需书面授权 |
| 非客户商业部署 | ❌ 需书面授权 |

详见 [LICENSE](./LICENSE)，商业授权请联系：info@gbase.cn



---------------------
