// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package constants

// stmttype
const (
	SQ_DATABASE = 1
	SQ_SELECT   = 2
	SQ_INSERT   = 6
)

const (
	INT8_NEGA_FLAG = 0xFFFF // 65535
	INT8_NULL_FLAG = 0

	SMALLINT_NULL = 0x8000
	INTEGER_NULL  = 0x80000000
	BIGINT_NULL   = 0x8000000000000000 // math.MinInt64

	FLOAT32_NULL = 0xFFFFFFFF
	FLOAT64_NULL = 0xFFFFFFFFFFFFFFFF

	CHAR_NULL = "\x00"

	LVARCHAR_FIRST_FLAG_NULL = 1
	BOOL_FIRST_FLAG_NULL     = 1

	BLOB_NULL = 0x0001
)
