## Append Support





## dns参数
1. 后面的会覆盖前面
2. 优先级如果自己用config结构 params参数的优先级最高，会覆盖结构体字段
3. 参数的key不区分大小写，建议用小驼峰方便阅读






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