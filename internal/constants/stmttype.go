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

const (
	LO_READ = iota
	LO_READWITHSEEK
	LO_WRITE
	LO_WRITEWITHSEEK
)

const (
	LO_COL_INFO     = "function gbasedbt.ifx_lo_col_sbinfo(lvarchar,ifx_lo_spec)"
	LO_CREATE       = "function gbasedbt.ifx_lo_create(ifx_lo_spec,integer,blob)"
	LO_RELEASE      = "function gbasedbt.ifx_lo_release(blob)"
	LO_OPEN         = "function gbasedbt.ifx_lo_open(blob,integer)"
	LO_CLOSE        = "function gbasedbt.ifx_lo_close(integer)"
	LO_SEEK         = "function gbasedbt.ifx_lo_seek(integer,int8,integer,int8)"
	LO_LOCK         = "function gbasedbt.ifx_lo_lock(integer,int8,integer,int8,integer)"
	LO_UNLOCK       = "function gbasedbt.ifx_lo_unlock(integer,int8,integer,int8)"
	LO_TELL         = "function gbasedbt.ifx_lo_tell(int,int8)"
	LO_TRUNCATE     = "function gbasedbt.ifx_lo_truncate(integer,int8)"
	LO_COPY_TO_LO   = "function gbasedbt.ifx_lo_from_file(int,lvarchar,int,int,int)"
	LO_COPY_TO_FILE = "function gbasedbt.ifx_lo_to_file(blob,luarchar,int,int)"
	LO_FILENAME     = "function gbasedbt.ifx_lo_filename(blob,lvarchar)"
	LO_ALTER        = "function gbasedbt.ifx_lo_alter(blob,ifx_lo_spec)"
	LO_STAT         = "function gbasedbt.ifx_lo_stat(int,ifx_lo_stat)"
)
