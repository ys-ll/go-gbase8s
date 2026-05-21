// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package gbase8s

const timeFormat = "5:04:05.000"

const (
	// 字符串类型
	TypeChar      = "CHAR"
	TypeNChar     = "NCHAR"
	TypeVarChar   = "VARCHAR"
	TypeVarChar2  = "VARCHAR2"
	TypeNVarChar  = "NVARCHAR"
	TypeNVarChar2 = "NVARCHAR2"
	TypeLVarChar  = "LVARCHAR"
	TypeText      = "TEXT"

	// 整数类型
	TypeSmallInt  = "SMALLINT"
	TypeInteger   = "INTEGER"
	TypeInt       = "INT"
	TypeBigInt    = "BIGINT"
	TypeInt8      = "INT8"
	TypeBigSerial = "BIGSERIAL"
	TypeSerial8   = "SERIAL8"
	TypeSerial    = "SERIAL"

	// 浮点类型
	TypeSmallFloat = "SMALLFLOAT"
	TypeFloat      = "FLOAT"
	TypeDouble     = "DOUBLE"
	TypeDecimal    = "DECIMAL"
	TypeMoney      = "MONEY"

	// 时间类型
	TypeDate     = "DATE"
	TypeDateTime = "DATETIME"
	TypeInterval = "INTERVAL"

	// 其他
	TypeBool = "BOOL"
	TypeByte = "BYTES"
	TypeClob = "CLOB"
	TypeJSON = "JSON"
	TypeBlob = "BLOB"
)
