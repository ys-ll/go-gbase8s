// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package typeconv

import (
	"fmt"
	"reflect"
	"time"

	"gitee.com/GBase8s/go-gbase8s/internal/constants"
)

var sqlTypeNames = map[uint16]string{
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

var SqlTypeNamesExt = map[uint16]uint16{
	constants.XID_LVARCHAR:  constants.SQLLVARCHAR,
	constants.XID_BOOLEAN:   constants.SQLBOOL,
	constants.XID_BLOB:      constants.SQLSENDRECV,
	constants.XID_CLOB:      constants.SQLSENDRECV,
	constants.XID_JSON:      constants.SQLLVARCHAR,
	constants.XID_BSON:      constants.SQLLVARCHAR,
	constants.XID_CLOB2:     constants.SQLLVARCHAR,
	constants.XID_RAW:       constants.SQLLVARCHAR,
	constants.XID_VARBINARY: constants.SQLLVARCHAR,
	// 	XID_LOLIST           = 12
	// XID_IFX_LO_SPEC      = 13
	// XID_IFX_LO_STAT      = 14
	// XID_STAT             = 15
}

// 核心解码函数
func MaskNoNull(t uint16) uint16 { return t & constants.SQLTYPEMASK }
func IsUDTType(t uint16) bool    { return MaskNoNull(t)>>1 == 20 }
func ISSQLTYPE(t uint16) bool {
	return MaskNoNull(t) >= constants.SQLCHAR && MaskNoNull(t) < constants.SQLMAXTYPES
}

func IsSimpleType(t uint16) bool {
	base := MaskNoNull(t)
	simple := base <= constants.SQLSERIAL8 ||
		base == constants.SQLREFSER8 ||
		base == constants.SQLBIGINT ||
		base == constants.SQLBIGSERIAL ||
		base == constants.SQLVCHAR2 ||
		base == constants.SQLNVCHAR2 ||
		base == constants.SQLTIMESTAMP ||
		base == constants.SQLBIGINTUNS ||
		base == constants.SQLTINYINT ||
		base == constants.SQLMDINT ||
		base == constants.SQLBIT ||
		base == constants.SQLUNKNOWN

	distinct := (t & constants.SQLDISTINCT) != 0
	return simple && !distinct
}

func FormatTypeNullable(i uint16) string {
	t, b := DescribeType(i)
	n := "NOTNULL"
	if b {
		n = "NULLABLE"
	}
	return fmt.Sprintf("%s, %s", t, n)
}

func DescribeType(t uint16) (string, bool) {
	baseType := MaskNoNull(t)
	typeName, ok := sqlTypeNames[baseType]
	if !ok {
		typeName = fmt.Sprintf("UNKNOWN(%d)", baseType)
	}
	nullable := (t & constants.SQLNONULL) == 0
	return typeName, nullable
}

func ResolveScanType(t uint16, parseTime bool) reflect.Type {
	t = MaskNoNull(t)
	switch t {
	case constants.SQLCHAR, constants.SQLNCHAR, constants.SQLVCHAR, constants.SQLNVCHAR,
		constants.SQLNVCHAR2, constants.SQLVCHAR2, constants.SQLLVARCHAR, constants.SQLTEXT:
		return reflect.TypeOf("")

	case constants.SQLSMINT, constants.SQLINT, constants.SQLINT8, constants.SQLBIGINT,
		constants.SQLSERIAL, constants.SQLSERIAL8, constants.SQLBIGSERIAL:
		return reflect.TypeOf(int64(0))

	case constants.SQLSMFLOAT, constants.SQLFLOAT:
		return reflect.TypeOf(float64(0))

	case constants.SQLDECIMAL, constants.SQLMONEY:
		return reflect.TypeOf("")

	case constants.SQLDATE, constants.SQLDTIME:
		if parseTime {
			return reflect.TypeOf(time.Time{})
		}
		return reflect.TypeOf("")

	case constants.SQLINTERVAL:
		return reflect.TypeOf("")

	case constants.SQLBOOL:
		return reflect.TypeOf(false)

	case constants.SQLBYTES:
		return reflect.TypeOf([]byte{})

	default:
		return reflect.TypeOf([]byte{})
	}
}

func DecodeDecimalPrecisionScale(t, declen uint16) (precision, scale int64, ok bool) {
	t = MaskNoNull(t)
	switch t {
	case constants.SQLDECIMAL, constants.SQLMONEY:
		p, s := DecodePrecisionCode(declen)
		return int64(p), int64(s), true
	default:
		return 0, 0, false
	}
}
