## Append Support

parma


lockModeWait  锁超时时间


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



1. 浣溪沙
代表作：晏殊《浣溪沙·一曲新词酒一杯》
2. 水调歌头
代表作：苏轼《水调歌头·明月几时有》
3. 鹧鸪天
代表作：晏几道《鹧鸪天·彩袖殷勤捧玉钟》
4. 菩萨蛮
代表作：温庭筠《菩萨蛮·小山重叠金明灭》。
5. 念奴娇
代表作：苏轼《念奴娇·赤壁怀古》
6. 满江红
代表作：岳飞《满江红·怒发冲冠》
7. 临江仙
代表作：杨慎《临江仙·滚滚长江东逝水》"滚滚长江东逝水，浪花淘尽英雄"；苏轼《临江仙·夜饮东坡醒复醉》"小舟从此逝，江海寄余生"。
8. 蝶恋花
代表作：柳永《蝶恋花·伫倚危楼风细细》"衣带渐宽终不悔，为伊消得人憔悴"；
9. 西江月
代表作：辛弃疾《西江月·夜行黄沙道中》
10. 清平乐
代表作：辛弃疾《清平乐·村居》"最喜小儿亡赖，溪头卧剥莲蓬"；黄庭坚《清平乐·春归何处》。
11. 沁园春
代表作：毛泽东《沁园春·雪》"江山如此多娇，引无数英雄竞折腰"；苏轼《沁园春·孤馆灯青》。
12. 虞美人
代表作：李煜《虞美人·春花秋月何时了》
13. 卜算子
代表作：陆游《卜算子·咏梅》
14. 如梦令
代表作：李清照《如梦令·常记溪亭日暮》"争渡，争渡，惊起一滩鸥鹭"；《如梦令·昨夜雨疏风骤》"知否？知否？应是绿肥红瘦"。
15. 浪淘沙
代表作：李煜《浪淘沙令·帘外雨潺潺》
16. 一剪梅
代表作：李清照《一剪梅·红藕香残玉簟秋》
17. 青玉案
代表作：辛弃疾《青玉案·元夕》
18. 点绛唇
代表作：秦观《点绛唇·醉漾轻舟》
19. 渔家傲
代表作：范仲淹《渔家傲·秋思》
20. 踏莎行
代表作：秦观《踏莎行·郴州旅舍》
21. 鹊桥仙
代表作：秦观《鹊桥仙·纤云弄巧》
22. 江城子
代表作：苏轼《江城子·乙卯正月二十日夜记梦》"十年生死两茫茫"。
23. 南乡子
代表作：辛弃疾《南乡子·登京口北固亭有怀》
24. 采桑子
代表作：欧阳修《采桑子·轻舟短棹西湖好》；
25. 忆秦娥
代表作：李白《忆秦娥·箫声咽》"西风残照，汉家陵阙"。
26. 长相思
代表作：纳兰性德《长相思·山一程》"风一更，雪一更，聒碎乡心梦不成"。
27. 苏幕遮
代表作：范仲淹《苏幕遮·碧云天》
28. 定风波
代表作：苏轼《定风波·莫听穿林打叶声》
29. 雨霖铃
代表作：柳永《雨霖铃·寒蝉凄切》
30. 望江南
代表作：白居易《忆江南·江南好》"日出江花红胜火，春来江水绿如蓝"；
31. 贺新郎
代表作：辛弃疾《贺新郎·甚矣吾衰矣》"我见青山多妩媚，料青山见我应如是"；苏轼《贺新郎·夏景》。

32. 醉花阴
代表作：李清照《醉花阴·薄雾浓云愁永昼》"莫道不消魂，帘卷西风，人比黄花瘦"。

33. 相见欢
代表作：李煜《相见欢·无言独上西楼》"剪不断，理还乱，是离愁，别是一般滋味在心头"；《相见欢·林花谢了春红》。

34. 生查子
代表作：欧阳修《生查子·元夕》"月上柳梢头，人约黄昏后"。

35. 永遇乐
代表作：辛弃疾《永遇乐·京口北固亭怀古》"千古江山，英雄无觅，孙仲谋处"；李清照《永遇乐·落日熔金》。

36. 破阵子
代表作：辛弃疾《破阵子·为陈同甫赋壮词以寄之》"醉里挑灯看剑，梦回吹角连营"。

37. 摸鱼儿
代表作：辛弃疾《摸鱼儿·更能消几番风雨》"千金纵买相如赋，脉脉此情谁诉"；元好问《摸鱼儿·雁丘词》"问世间，情是何物，直教生死相许"。

38. 小重山
代表作：岳飞《小重山·昨夜寒蛩不住鸣》"欲将心事付瑶琴，知音少，弦断有谁听"。

39. 扬州慢
代表作：姜夔《扬州慢·淮左名都》"二十四桥仍在，波心荡，冷月无声"。

40 钗头凤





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





/*

GBASEDBTSERVER=gbase01;
SQLMODE=GBase;sqlmode=oracle;
delimident=y;

ifx_isolation_level=1;
IFX_LOCK_MODE_WAIT=10;

DB_LOCALE=zh_CN.utf8;CLIENT_LOCALE=zh_CN.utf8;NEWCODESET=UTF8,utf8,57372;

SQLH_TYPE=FILE;SQLH_FILE=/etc/sqlhosts.gbaseserver;

FET_BUF_SIZE=1048576

IFX_TRIMTRAILINGSPACES=1;
ifx_use_strenc=true;
IFX_INTERVAL=1800;
IFX_SOC_TIMEOUT=3600000;
LOGINTIMEOUT=30;
IFX_AUTOFREE=true;

*/





苍山负雪，明烛天南
来如风雨，去似微尘
山有扶苏，隰有荷华
雁字回时，月满西楼
三秋桂子，十里荷花
大音希声，大象无形
功名半纸，风雪千山。
山中何事？松花酿酒，春水煎茶。
醒来明月，醉后清风。

温柔半两，从容一生。
面朝大海，春暖花开。

浮光跃金，静影沉璧。
十年来，深恩负尽，死生师友
听风无忧，落雪成眠
但行好事，莫问前程。
浮生若梦，为欢几何。
家人闲坐，灯火可亲。
迷途漫漫，终有一归。
.尔尔辞晚，朝朝辞暮。
生如芥子，心藏须弥。
山川异域，风月同天。

顺遂无虞，皆得所愿。——《黄帝内经·上古天真论》
人间忽晚，山河已秋。——《鸟鸣涧》
身如琉璃，内外明澈。
花看半开，酒饮微醺。
清风徐来，水波不兴。
杨柳风柔，海棠月淡
繁华靡丽，过眼皆空，五十年来，总成一梦。
海棠未雨，梨花先雪。
红了樱桃，绿了芭蕉。
高山仰止，景行行止 。
布衣饭菜，可乐终身。
见你所见，爱你所爱。
人生海海，山山而川。
念念不忘，必有回响。
凡是过往，皆为序章。
以梦为马，不负韶华。
山水一程，三生有幸。
听风无忧，落雪成眠。
东隅已逝，桑榆非晚。
今夕何夕，见此良人？

山高月小，水落石出
