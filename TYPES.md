## Append Support

parma



## dns参数
1. 后面的会覆盖前面
2. 优先级如果自己用config结构 params参数的优先级最高，会覆盖结构体字段
3. 参数的key不区分大小写，建议用小驼峰方便阅读


- interval 类型未实现，暂时不支持
- clob2 按照这个直接实现的 SQLLVARCHAR，  我看协议结构差不多， 只是 lvarchar 有最大长度限制， 而 clob2 没有长度限制而已




Timeout      conn 链接超时时间，就是连接数据的及验证的超时间
ReadTimeout  读取协议数据的超时时间
WriteTimeout 往连接中写入协议数据的发送的超时时间


设置了默认值
Timeout:      6 * time.Second,
ReadTimeout:  3 * time.Second,
WriteTimeout: 3 * time.Second,


## 连接方式详解

### 方式一 
``` golang
	dsn := "gbase8s://gbasedbt:gbasedbt123@127.0.0.1:9086/testdb?gbasedbtServer=gbase8s&protocol=onsoctcp&sqlmode=oracle"
	db, err := sql.Open("gbase8s", dsn)
```

### 方式二 
``` golang
	config := &gbase8s.Config{
		User:           "gbasedbt",
		Passwd:         "gbasedbt123",
		Addr:           "127.0.0.1:9086",
		DBName:         "testdb",
		Sqlmode:        "oracle",
		Protocol:       "onsoctcp",
		GbasedbtServer: "gbase8s",
		Params: map[string]string{}
	}
	db, err := sql.Open("gbase8s",  config.FormatDSN())
```

### 方式三 
``` golang
    config := &gbase8s.Config{
		User:           "gbasedbt",
		Passwd:         "gbasedbt123",
		Addr:           "127.0.0.1:9086",
		DBName:         "testdb",
		Sqlmode:        "oracle",
		Protocol:       "onsoctcp",
		GbasedbtServer: "gbase8s",
	}
	connector, err := gbase8s.NewConnector(config)
    if err != nil {
        log.Fatal(err)
    }
    db := sql.OpenDB(connector)
```


## 日期时间

- 插入时间数据，必须和查询的时间的小数秒一致才能查出来
例如：time.Date(2023, 3, 14, 1, 59, 26, 110000000, time.UTC)
1. 插入的 FRACTION(1)  这样是查询不出来的， 因为数据库存的0.1  而查询的是0.11
2. 插入的 FRACTION(2)  这样是可以查询出来的， 因为数据库存的0.11  而查询的是0.11
- 其他的DATETIME HOUR TO SECOND 等 不支持查询，和go的时间不匹配，支持插入和 字符串查询



TIMESTAMP  默认是 second





mysql的版本 有问题：

S->C (13)                               Time: 2025-12-12 01:31:01.68890


C->S (8)                                Time: 2025-12-12 01:31:01.68796
        SQ_ID
                0
        SQ_CIDESCRIBE
        SQ_EOT

S->C (13)                               Time: 2025-12-12 01:31:01.68890

ERROR: Invalid msg type: 32000 (0x7d00).  Reset Message to skip forward to next packet!




		case "delimident":
			var isBool bool
			cfg.Delimident, isBool = readBool(value)
			if !isBool {
				return fmt.Errorf("invalid boolean value for delimident parameter: %s (expected true/false/1/0)", value)
			}
			if cfg.Delimident {
				cfg.Params[key] = "y"
			}




parsetime  参数

			/root/code/test-case/regression-tests/gorm-v2/count_test.go:52 sql: Scan error on column index 1, name "created_at": unsupported Scan, storing driver.Value type string into type *time.Time; sql: Scan error on column index 1, name "created_at": unsupported Scan, storing driver.Value type string into type *time.Time
[6.984ms] [rows:2] SELECT * FROM "users" WHERE (name = 'count-1' OR name = 'count-3') AND "users"."deleted_at" IS NULL
    /root/code/test-case/regression-tests/gorm-v2/count_test.go:53: Count should work, but got err sql: Scan error on column index 1, name "created_at": unsupported Scan, storing driver.Value type string into type *time.Time; sql: Scan error on column index 1, name "created_at": unsupported Scan, storing driver.Value type string into type *time.Time


code=-1204,   可能是日期格式不对 ，比如加上这个环境变量 &DBDATE=Y4MD-




bool类型的默认值  好像只支持 0， 1   比较奇葩，取出来的默认值是  1 ===> : "1 ::boolean"






---------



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


-------
剩余两个棘手问题  已给  
TestCustomType1
```
  Received unexpected error:   op: bind_blob; msg: no blob handler set for BLOB/CLOB type.
```
TestNilFromDB
好像也是和text类型先关  我设置成clob 就不错了  到时候追一下



- 在GBase 8s 中： 如果主键或者联合主键有字符串，  则这个字段不能传"", 但是可以用用char去支持“”， 但是有坑，所以不支持了
