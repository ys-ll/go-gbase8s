// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package typeconv

import (
	"fmt"

	"gitee.com/GBase8s/go-gbase8s/internal/constants"
)

const (
	incompleteSqutype = "INCOMPLETE SQTYPE"
	invalidData       = "INVALID DATA"
)

var (
	// 应该是什么值呢 协议交互先固定
	SendProto = []byte{0xff, 0xfe, 0x9f, 0xfe, 0x74, 0xaa, 0x72, 0x93, 0x14}
	// parray := make([]int, 9)  SET_SERVER_PROTOCOLS(parray) [, ] 这个是端返回的支持的情况
	RecvProto = []byte{0xbd, 0xbe, 0x9f, 0xfe, 0x7f, 0xb7, 0xff, 0xef, 0xf0}
)

// ------ const
// 获取类型掩码
func MASKNONULL(t int) int {
	return t & constants.SQLTYPE
}

// 获取标志掩码
func MASKNOFLAGS(t int) int {
	return t & 0xFF00
}
func ISSQLTYPE(t int) bool {
	return MASKNONULL(t) >= constants.SQLCHAR && MASKNONULL(t) < constants.SQLMAXTYPES
}

func IsSimpleType(t int) bool {
	base := MASKNONULL(t)
	simple := base <= constants.SQLSERIAL8 ||
		base == constants.SQLREFSER8 ||
		base == constants.SQLBIGINT ||
		base == constants.SQLBIGSERIAL ||
		base == constants.SQLVCHAR2 ||
		base == constants.SQLNVCHAR2 ||
		base == constants.SQLUNKNOWN

	distinct := (t & constants.SQLDISTINCT) != 0
	return simple && !distinct
}

func IsUdtType(t int) bool {
	return MASKNONULL(t)>>1 == 20
}

func UdtConv(t int, extId uint32) (sqtype int) {
	if IsUdtType(t) {
		switch extId {
		case 1:
			sqtype = constants.SQLLVARCHAR
		case 2:
			sqtype = constants.SQLSENDRECV
		case 3:
			sqtype = constants.SQLIMPEXP
		case 4:
			sqtype = constants.SQLIMPEXPBIN
		case 5:
			sqtype = constants.SQLBOOL
		case 10:
			sqtype = constants.SQLBLOB
		case 11:
			sqtype = constants.SQLCLOB
		case 25:
			sqtype = constants.SQLJSON
		case 26:
			sqtype = constants.SQLBSON
		case 29:
			sqtype = constants.SQLLVARCHAR
		default:
			sqtype = constants.SQLUDTFIXED
		}
	} else if t == constants.SQLSENDRECV {
		switch extId {
		case 10:
			sqtype = constants.SQLBLOB
		case 11:
			sqtype = constants.SQLCLOB
		case 29:
			sqtype = constants.SQLLVARCHAR
		default:
			sqtype = constants.SQLUDTFIXED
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
		constants.SQLCHAR:       "CHAR",
		constants.SQLSMINT:      "SMALLINT",
		constants.SQLINT:        "INT",
		constants.SQLFLOAT:      "FLOAT",
		constants.SQLSMFLOAT:    "SMALLFLOAT",
		constants.SQLDECIMAL:    "DECIMAL",
		constants.SQLSERIAL:     "SERIAL",
		constants.SQLDATE:       "DATE",
		constants.SQLMONEY:      "MONEY",
		constants.SQLNULL:       "NULL",
		constants.SQLDTIME:      "DATETIME",
		constants.SQLBYTES:      "BYTES",
		constants.SQLTEXT:       "TEXT",
		constants.SQLVCHAR:      "VARCHAR",
		constants.SQLINTERVAL:   "INTERVAL",
		constants.SQLNCHAR:      "NCHAR",
		constants.SQLNVCHAR:     "NVARCHAR",
		constants.SQLINT8:       "INT8",
		constants.SQLSERIAL8:    "SERIAL8",
		constants.SQLSET:        "SET",
		constants.SQLMULTISET:   "MULTISET",
		constants.SQLLIST:       "LIST",
		constants.SQLROW:        "ROW",
		constants.SQLCOLLECTION: "COLLECTION",
		constants.SQLROWREF:     "ROWREF",
		constants.SQLUDTVAR:     "UDTVAR",
		constants.SQLUDTFIXED:   "UDTFIXED",
		constants.SQLREFSER8:    "REFSER8",
		constants.SQLLVARCHAR:   "LVARCHAR",
		constants.SQLSENDRECV:   "SENDRECV",
		constants.SQLBOOL:       "BOOL",
		constants.SQLIMPEXP:     "IMPEXP",
		constants.SQLIMPEXPBIN:  "IMPEXPBIN",
		constants.SQLUDRDEFAULT: "UDRDEFAULT",
		constants.SQLUNKNOWN:    "UNKNOWN",
		constants.SQLBIGINT:     "BIGINT",
		constants.SQLBIGSERIAL:  "BIGSERIAL",
		constants.SQL_ORA_IT:    "ORA_IT",
		constants.SQL_ORA_AA:    "ORA_AA",
		constants.SQL_ORA_VA:    "ORA_VA",
		constants.SQLVCHAR2:     "VARCHAR2",
		constants.SQLNVCHAR2:    "NVARCHAR2",
	}

	baseType := t & constants.SQLTYPE
	typeName, ok := typeNames[baseType]
	if !ok {
		typeName = fmt.Sprintf("UNKNOWN(%d)", baseType)
	}
	nullable := (t & constants.SQLNONULL) == 0
	return typeName, nullable
}

// ------ protocols

func ProtocolIndex(protocol constants.ProtocolSupportType) constants.ProtocolSupportType {
	return protocol / 8
}

func ProtocolBit(protocol constants.ProtocolSupportType) constants.ProtocolSupportType {
	return 1 << (7 - (protocol % 8))
}

func SetProtocol(parray []constants.ProtocolSupportType, protocol constants.ProtocolSupportType) {
	index := ProtocolIndex(protocol)
	bit := ProtocolBit(protocol)
	parray[index] |= bit
}

// SET_SERVER_PROTOCOLS 实现设置服务器协议的功能
func SetServerProtocolS(parray []constants.ProtocolSupportType) {
	SetProtocol(parray, constants.PROTOCOL_ASFVER)
	SetProtocol(parray, constants.PROTOCOL_USVER)
	SetProtocol(parray, constants.PROTOCOL_USVER9_02)
	SetProtocol(parray, constants.PROTOCOL_USVER9_03)
	SetProtocol(parray, constants.PROTOCOL_USVER9_0301)
	SetProtocol(parray, constants.PROTOCOL_USVER9_0302)
	SetProtocol(parray, constants.PROTOCOL_USVER9_0303)
	SetProtocol(parray, constants.PROTOCOL_USVER9_0304)
	SetProtocol(parray, constants.PROTOCOL_USVER9_0305)
	SetProtocol(parray, constants.PROTOCOL_USVER9_0306)
	SetProtocol(parray, constants.PROTOCOL_USVER9_0307)
	SetProtocol(parray, constants.PROTOCOL_USVER9_0308)
	SetProtocol(parray, constants.PROTOCOL_USVER9_0310)
	SetProtocol(parray, constants.PROTOCOL_USVER4_10)
	SetProtocol(parray, constants.PROTOCOL_USVER5_00)
	SetProtocol(parray, constants.PROTOCOL_USVER5_01)
	SetProtocol(parray, constants.PROTOCOL_USVER6_00)
	SetProtocol(parray, constants.PROTOCOL_USVER7_00)
	SetProtocol(parray, constants.PROTOCOL_USVER7_01)
	SetProtocol(parray, constants.PROTOCOL_USVER7_10)
	SetProtocol(parray, constants.PROTOCOL_USVER7_21)
	SetProtocol(parray, constants.PROTOCOL_USVER7_31)
	SetProtocol(parray, constants.PROTOCOL_USVER8_00)
	SetProtocol(parray, constants.PROTOCOL_USVER9_00)
	SetProtocol(parray, constants.PROTOCOL_USVER9_0311)
	SetProtocol(parray, constants.PROTOCOL_USVER9_0314)
	SetProtocol(parray, constants.PROTOCOL_USVER9_0315)
	SetProtocol(parray, constants.PROTOCOL_USVER9_0316)
	SetProtocol(parray, constants.PROTOCOL_USVER9_0317)
	SetProtocol(parray, constants.PROTOCOL_USVER9_0318)
	SetProtocol(parray, constants.PROTOCOL_USVER9_0319)
	SetProtocol(parray, constants.PROTOCOL_USVER9_0320)
	SetProtocol(parray, constants.PROTOCOL_USVER9_0321)
	SetProtocol(parray, constants.PROTOCOL_USVER9_0322)
	SetProtocol(parray, constants.PROTOCOL_USVER9_0323)
	SetProtocol(parray, constants.PROTOCOL_USVER9_0325)
	SetProtocol(parray, constants.PROTOCOL_USVER9_0326)
	SetProtocol(parray, constants.PROTOCOL_USVER9_0327)
	SetProtocol(parray, constants.PROTOCOL_USVER9_0328)
	SetProtocol(parray, constants.PROTOCOL_USVER9_0329)
	SetProtocol(parray, constants.PROTOCOL_USVER9_0330)
	SetProtocol(parray, constants.PROTOCOL_USVER9_0331)
	SetProtocol(parray, constants.PROTOCOL_USVER9_0332)
	SetProtocol(parray, constants.PROTOCOL_USVER9_0333)
	SetProtocol(parray, constants.PROTOCOL_USVER9_0334)
	SetProtocol(parray, constants.PROTOCOL_USVER9_0335)
	SetProtocol(parray, constants.PROTOCOL_USVER9_0336)
	SetProtocol(parray, constants.PROTOCOL_USVER9_0337)
	SetProtocol(parray, constants.PROTOCOL_USVER9_0338)
	SetProtocol(parray, constants.PROTOCOL_USVER9_0340)
	SetProtocol(parray, constants.PROTOCOL_USVER9_0341)
	SetProtocol(parray, constants.PROTOCOL_USVER9_0342)
	SetProtocol(parray, constants.PROTOCOL_USVER9_0343)
	SetProtocol(parray, constants.PROTOCOL_USVER9_0344)
	SetProtocol(parray, constants.PROTOCOL_USVER9_0345)
	SetProtocol(parray, constants.PROTOCOL_USVER9_0346)
	SetProtocol(parray, constants.PROTOCOL_USVER12_32k)
}

func ClientSupportsProtocol(protocolID constants.ProtocolSupportType) bool {
	return supportsProtocol(SendProto, protocolID)
}

func ServerSupportsProtocol(protocolID constants.ProtocolSupportType) bool {
	return supportsProtocol(RecvProto, protocolID)
}

func supportsProtocol(data []byte, id constants.ProtocolSupportType) bool {
	bitIndex := id
	byteIndex := bitIndex / 8
	bitOffset := 7 - (bitIndex % 8)

	if byteIndex >= constants.ProtocolSupportType(len(data)) {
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
	pt := constants.ProtocolType(t)
	return pt.String()
}
