// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package constants

const (
	LayoutDt5  = "20060102150405.99999"
	LayoutDate = "2006-01-02"

	IndicatorNull    = -1 // value  null
	IndicatorNotNull = 0  //value not null

	Precision0 = 0

	RwBufSize = 32000 // 最大读/写缓冲区大小

	incompleteSqutype = "INCOMPLETE SQTYPE"
	invalidData       = "INVALID DATA"
)

// 定义所有可能的数据库类型
const (
	SQLCHAR     = 0
	SQLSMINT    = 1
	SQLINT      = 2
	SQLFLOAT    = 3
	SQLSMFLOAT  = 4
	SQLDECIMAL  = 5
	SQLSERIAL   = 6
	SQLDATE     = 7
	SQLMONEY    = 8
	SQLNULL     = 9
	SQLDTIME    = 10
	SQLBYTES    = 11
	SQLTEXT     = 12
	SQLVCHAR    = 13
	SQLINTERVAL = 14
	SQLNCHAR    = 15
	SQLNVCHAR   = 16
	SQLINT8     = 17
	SQLSERIAL8  = 18

	SQLSET        = 19
	SQLMULTISET   = 20
	SQLLIST       = 21
	SQLROW        = 22
	SQLCOLLECTION = 23
	SQLROWREF     = 24
	// 注意：SQLXXX 值从 25 到 39 是保留的，以避免与该范围内保留的PTXXX值发生冲突
	SQLUDTVAR   = 40
	SQLUDTFIXED = 41
	SQLSTREAM   = SQLUDTFIXED //SQLUDTFIXED 的同义词
	SQLREFSER8  = 42

	// 这些类型由前端使用，它们不是后端中的真实主要类型
	SQLLVARCHAR  = 43
	SQLSENDRECV  = 44
	SQLBOOL      = 45
	SQLIMPEXP    = 46
	SQLIMPEXPBIN = 47

	// 此类型由 UDR 代码用于跟踪默认参数，它不是后端中的真实主要类型
	SQLUDRDEFAULT = 48
	SQLUNKNOWN    = 51
	SQLBIGINT     = 52
	SQLBIGSERIAL  = 53
	// 为 oracle 集合添加开始
	SQL_ORA_IT = 60
	SQL_ORA_AA = 61
	SQL_ORA_VA = 62

	SQLVCHAR2  = 63
	SQLNVCHAR2 = 64

	SQLJSON = 43 // json -> SQLLVARCHAR
	SQLBSON = 43 // bson -> SQLLVARCHAR
	SQLCLOB = 98 // 虚拟id
	SQLBLOB = 99 //不要超过100

	SQLMAXTYPES   = 100
	SQLLABEL      = SQLINT
	SQLTYPE       = 0xFF   // 类型掩码
	SQLNONULL     = 0x0100 // 禁止空值
	SQLHOST       = 0x0200 // 值来自主机变量
	SQLNETFLTLIT  = 0x0400 // 网络后端的浮点转十进制
	SQLDISTINCT   = 0x0800 // 区分位
	SQLNAME       = 0x1000 //
	SQLDLVARCHAR  = 0x2000 // lvarchar 的区分
	SQLBOOLEAN    = 0x4000 // boolean 的区分
	SQLCLIENTCOLL = 0x8000 // 集合在客户端处理
	SQLROWTYPE    = 0x4000 // 可变长行类型
	SQLCSTTYPE    = 0x1000 // 构造类型标志
)

// 各种数据类型的大小
const (
	SIZBOOL      = 1
	SIZCHAR      = 1
	SIZSMINT     = 2
	SIZINT       = 4
	SIZFLOAT     = 8
	SIZSMFLOAT   = 4
	SIZDECIMAL   = 17 // decimal(32)
	SIZSERIAL    = 4
	SIZDATE      = 4
	SIZMONEY     = 17 // decimal(32)
	SIZDTIME     = 7  // decimal(12,0)
	SIZDTIMESYS  = 8  // datetime year to second
	SIZINTVLDS   = 8  // Interval day(7) to second
	SIZDTIMEYF5  = 11 // datetime y to f5, decimal(19,0)
	SIZVARCHAR   = 1
	SIZINT8      = 10 //unsafe.Sizeof(int16(0)) + unsafe.Sizeof(uint32(0))*2
	SIZSERIAL8   = SIZINT8
	SIZBIGINT    = 8
	SIZBIGSERIAL = 8

	SIZCOLL     = 0 //unsafe.Sizeof(struct{}{})
	SIZESET     = SIZCOLL
	SIZMULTISET = SIZCOLL
	SIZLIST     = SIZCOLL
	SIZROW      = SIZCOLL
	SIZORA_NT   = SIZCOLL
	SIZORA_AA   = SIZCOLL
	SIZORA_VA   = SIZCOLL
	SIZQREF     = 18

	SIZTEXT = 64
)
