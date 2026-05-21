// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package constants

import "fmt"

// ------ const
// 获取类型掩码
func MASKNONULL(t int) int {
	return t & SQLTYPE
}

// 获取标志掩码
func MASKNOFLAGS(t int) int {
	return t & 0xFF00
}
func ISSQLTYPE(t int) bool {
	return MASKNONULL(t) >= SQLCHAR && MASKNONULL(t) < SQLMAXTYPES
}

func IsSimpleType(t int) bool {
	base := MASKNONULL(t)
	simple := base <= SQLSERIAL8 ||
		base == SQLREFSER8 ||
		base == SQLBIGINT ||
		base == SQLBIGSERIAL ||
		base == SQLVCHAR2 ||
		base == SQLNVCHAR2 ||
		base == SQLUNKNOWN

	distinct := (t & SQLDISTINCT) != 0
	return simple && !distinct
}

func IsUdtType(t int) bool {
	return MASKNONULL(t)>>1 == 20
}

func UdtConv(t int, extId uint32) (sqtype int) {
	if IsUdtType(t) {
		switch extId {
		case 1:
			sqtype = SQLLVARCHAR
		case 2:
			sqtype = SQLSENDRECV
		case 3:
			sqtype = SQLIMPEXP
		case 4:
			sqtype = SQLIMPEXPBIN
		case 5:
			sqtype = SQLBOOL
		case 10:
			sqtype = SQLBLOB
		case 11:
			sqtype = SQLCLOB
		case 25:
			sqtype = SQLJSON
		case 26:
			sqtype = SQLBSON
		case 29:
			sqtype = SQLLVARCHAR
		default:
			sqtype = SQLUDTFIXED
		}
	} else if t == SQLSENDRECV {
		switch extId {
		case 10:
			sqtype = SQLBLOB
		case 11:
			sqtype = SQLCLOB
		case 29:
			sqtype = SQLLVARCHAR
		default:
			sqtype = SQLUDTFIXED
		}
	} else {
		sqtype = t
	}
	return
}

func TypeNameNullStr(i uint16) string {
	t, b := TypeNameAndNullable(i)
	n := "NOTNULL"
	if b {
		n = "NULLABLE"
	}
	return fmt.Sprintf("%s, %s", t, n)
}
func TypeNameAndNullable(t uint16) (string, bool) {
	var typeNames = map[uint16]string{
		SQLCHAR:       "CHAR",
		SQLSMINT:      "SMALLINT",
		SQLINT:        "INT",
		SQLFLOAT:      "FLOAT",
		SQLSMFLOAT:    "SMALLFLOAT",
		SQLDECIMAL:    "DECIMAL",
		SQLSERIAL:     "SERIAL",
		SQLDATE:       "DATE",
		SQLMONEY:      "MONEY",
		SQLNULL:       "NULL",
		SQLDTIME:      "DATETIME",
		SQLBYTES:      "BYTES",
		SQLTEXT:       "TEXT",
		SQLVCHAR:      "VARCHAR",
		SQLINTERVAL:   "INTERVAL",
		SQLNCHAR:      "NCHAR",
		SQLNVCHAR:     "NVARCHAR",
		SQLINT8:       "INT8",
		SQLSERIAL8:    "SERIAL8",
		SQLSET:        "SET",
		SQLMULTISET:   "MULTISET",
		SQLLIST:       "LIST",
		SQLROW:        "ROW",
		SQLCOLLECTION: "COLLECTION",
		SQLROWREF:     "ROWREF",
		SQLUDTVAR:     "UDTVAR",
		SQLUDTFIXED:   "UDTFIXED",
		SQLREFSER8:    "REFSER8",
		SQLLVARCHAR:   "LVARCHAR",
		SQLSENDRECV:   "SENDRECV",
		SQLBOOL:       "BOOL",
		SQLIMPEXP:     "IMPEXP",
		SQLIMPEXPBIN:  "IMPEXPBIN",
		SQLUDRDEFAULT: "UDRDEFAULT",
		SQLUNKNOWN:    "UNKNOWN",
		SQLBIGINT:     "BIGINT",
		SQLBIGSERIAL:  "BIGSERIAL",
		SQL_ORA_IT:    "ORA_IT",
		SQL_ORA_AA:    "ORA_AA",
		SQL_ORA_VA:    "ORA_VA",
		SQLVCHAR2:     "VARCHAR2",
		SQLNVCHAR2:    "NVARCHAR2",
	}

	baseType := t & SQLTYPE
	typeName, ok := typeNames[baseType]
	if !ok {
		typeName = fmt.Sprintf("UNKNOWN(%d)", baseType)
	}
	nullable := (t & SQLNONULL) == 0
	return typeName, nullable
}

// ------ protocols

func ProtocolIndex(protocol ProtocolSupportType) ProtocolSupportType {
	return protocol / 8
}

func ProtocolBit(protocol ProtocolSupportType) ProtocolSupportType {
	return 1 << (7 - (protocol % 8))
}

func SetProtocol(parray []ProtocolSupportType, protocol ProtocolSupportType) {
	index := ProtocolIndex(protocol)
	bit := ProtocolBit(protocol)
	parray[index] |= bit
}

// SET_SERVER_PROTOCOLS 实现设置服务器协议的功能
func SetServerProtocolS(parray []ProtocolSupportType) {
	SetProtocol(parray, PROTOCOL_ASFVER)
	SetProtocol(parray, PROTOCOL_USVER)
	SetProtocol(parray, PROTOCOL_USVER9_02)
	SetProtocol(parray, PROTOCOL_USVER9_03)
	SetProtocol(parray, PROTOCOL_USVER9_0301)
	SetProtocol(parray, PROTOCOL_USVER9_0302)
	SetProtocol(parray, PROTOCOL_USVER9_0303)
	SetProtocol(parray, PROTOCOL_USVER9_0304)
	SetProtocol(parray, PROTOCOL_USVER9_0305)
	SetProtocol(parray, PROTOCOL_USVER9_0306)
	SetProtocol(parray, PROTOCOL_USVER9_0307)
	SetProtocol(parray, PROTOCOL_USVER9_0308)
	SetProtocol(parray, PROTOCOL_USVER9_0310)
	SetProtocol(parray, PROTOCOL_USVER4_10)
	SetProtocol(parray, PROTOCOL_USVER5_00)
	SetProtocol(parray, PROTOCOL_USVER5_01)
	SetProtocol(parray, PROTOCOL_USVER6_00)
	SetProtocol(parray, PROTOCOL_USVER7_00)
	SetProtocol(parray, PROTOCOL_USVER7_01)
	SetProtocol(parray, PROTOCOL_USVER7_10)
	SetProtocol(parray, PROTOCOL_USVER7_21)
	SetProtocol(parray, PROTOCOL_USVER7_31)
	SetProtocol(parray, PROTOCOL_USVER8_00)
	SetProtocol(parray, PROTOCOL_USVER9_00)
	SetProtocol(parray, PROTOCOL_USVER9_0311)
	SetProtocol(parray, PROTOCOL_USVER9_0314)
	SetProtocol(parray, PROTOCOL_USVER9_0315)
	SetProtocol(parray, PROTOCOL_USVER9_0316)
	SetProtocol(parray, PROTOCOL_USVER9_0317)
	SetProtocol(parray, PROTOCOL_USVER9_0318)
	SetProtocol(parray, PROTOCOL_USVER9_0319)
	SetProtocol(parray, PROTOCOL_USVER9_0320)
	SetProtocol(parray, PROTOCOL_USVER9_0321)
	SetProtocol(parray, PROTOCOL_USVER9_0322)
	SetProtocol(parray, PROTOCOL_USVER9_0323)
	SetProtocol(parray, PROTOCOL_USVER9_0325)
	SetProtocol(parray, PROTOCOL_USVER9_0326)
	SetProtocol(parray, PROTOCOL_USVER9_0327)
	SetProtocol(parray, PROTOCOL_USVER9_0328)
	SetProtocol(parray, PROTOCOL_USVER9_0329)
	SetProtocol(parray, PROTOCOL_USVER9_0330)
	SetProtocol(parray, PROTOCOL_USVER9_0331)
	SetProtocol(parray, PROTOCOL_USVER9_0332)
	SetProtocol(parray, PROTOCOL_USVER9_0333)
	SetProtocol(parray, PROTOCOL_USVER9_0334)
	SetProtocol(parray, PROTOCOL_USVER9_0335)
	SetProtocol(parray, PROTOCOL_USVER9_0336)
	SetProtocol(parray, PROTOCOL_USVER9_0337)
	SetProtocol(parray, PROTOCOL_USVER9_0338)
	SetProtocol(parray, PROTOCOL_USVER9_0340)
	SetProtocol(parray, PROTOCOL_USVER9_0341)
	SetProtocol(parray, PROTOCOL_USVER9_0342)
	SetProtocol(parray, PROTOCOL_USVER9_0343)
	SetProtocol(parray, PROTOCOL_USVER9_0344)
	SetProtocol(parray, PROTOCOL_USVER9_0345)
	SetProtocol(parray, PROTOCOL_USVER9_0346)
	SetProtocol(parray, PROTOCOL_USVER12_32k)
}

func ClientSupportsProtocol(protocolID ProtocolSupportType) bool {
	return supportsProtocol(SendProto, protocolID)
}

func ServerSupportsProtocol(protocolID ProtocolSupportType) bool {
	return supportsProtocol(RecvProto, protocolID)
}

func supportsProtocol(data []byte, id ProtocolSupportType) bool {
	bitIndex := id
	byteIndex := bitIndex / 8
	bitOffset := 7 - (bitIndex % 8)

	if byteIndex >= ProtocolSupportType(len(data)) {
		return false
	}
	return (data[byteIndex]>>bitOffset)&1 == 1
}

// ------ sqltype

func GetSqName(data []byte) string {
	if data == nil {
		return incompleteSqutype
	}
	if len(data) < 2 {
		return invalidData
	}
	return GetSqTypeName(uint16(data[0])<<8 | uint16(data[1]))
}

func GetSqTypeName(t uint16) string {
	pt := ProtocolType(t)
	return pt.String()
}
