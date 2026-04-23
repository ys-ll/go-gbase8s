// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package asf

const (
	SQ_ASSOC uint16 = iota + 100
	SQ_ASCBINARY
	SQ_ASCINITRESP
	SQ_ASCDBLIST
	SQ_ASCINITREQ
	SQ_ASCRAWDATA
	SQ_ASCENV
	SQ_ASCPINFO
	SQ_ASCBPARMS
	SQ_ASCSCATTER
	SQ_ASCUMASK
	SQ_ASCMISC_60 uint16 = 116
	SQ_ASCEOT     uint16 = 127
)

const (
	SLTYPE_UNDEF = iota
	SLTYPE_CONREQ
	SLTYPE_CONACC
	SLTYPE_CONREJ
)

const (
	FixedBlk12 = 12
	FixedBlk8  = 8
	FixedBlk6  = 6
	SlDataLen  = 6
)

const (
	SL_RESTORE = 61 // prot_level levsql_prot
	PF_RESTORE

	sqlprot    = "on"
	sqlprotLev = 61
	netprot    = "soctcp"
	netprotLev = 1

	stmtType    = 6
	stmtOptions = 3

	zeroVal    = 0
	zeroStrVal = "0"

	FLTTYPE     = "IEEEI"
	applType    = "sqlexec"
	applVersion = "9.240"
	applSerial  = "RDS#N000000"
	applName    = "sqli"
)
