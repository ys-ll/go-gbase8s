# Go-Gbase8s-Driver


--
临时提交

// export SQLIDEBUG=level:path 格式，例如 "2:/tmp/debug"

debug: export GBASE_DEBUG=1 

运行代码 测试

cd u && go run .
2025-11-01 12:05:05.000000  周六临时提交， 初步到next的demo中， 切换到其他工作上去
在 pipeline分支上开发； pipeline分支优化的协议的代码，以后在这个分支上开发
master暂时废弃掉




###  dns参数
1. 后面的会覆盖前面
2. 优先级如果自己用config结构 params参数的优先级最高，会覆盖结构体字段

### 类型
- date类型  如果传入非法的时间串比如 0000-00-00或者非法的串， 默认当做nil值插入
- datetime类型  如果传入非法的时间串比如 0000-00-00或者非法的串， 默认当做nil值插入, ：注意直插入0000 这个年份是合法的，但是被go转成0值后变成了0001年份了
- 尽量不用float字段进行查询，存在误差
- decimal如果超过精度，会有不精确的情况发生
- text / byte  不允许在where条件中查询

### todo
1. 添加类似版权问题
	```
	/ Go MySQL Driver - A MySQL-Driver for Go's database/sql package
	//
	// Copyright 2016 The Go-MySQL-Driver Authors. All rights reserved.
	//
	// This Source Code Form is subject to the terms of the Mozilla Public
	// License, v. 2.0. If a copy of the MPL was not distributed with this file,
	// You can obtain one at http://mozilla.org/MPL/2.0/.
	```