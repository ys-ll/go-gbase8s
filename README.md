# Go-Gbase8s-Driver

## License

Copyright (c) 2025 [南大通用数据技术股份有限公司](https://www.gbase.cn)

本项目采用 **GBase Restricted Source License v1.0** 授权：

| 使用场景 | 是否允许 |
|---|---|
| 学生学习 / 个人研究 | ✅ 允许 |
| GBase 客户生产使用 | ✅ 允许 |
| 非商业开源项目 | ✅ 允许 |
| 商业修改后再分发 | ❌ 需书面授权 |
| 非客户商业部署 | ❌ 需书面授权 |

详见 [LICENSE](./LICENSE)，商业授权请联系：opensource@gbase.cn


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

