// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package parser

import (
	"database/sql/driver"
	"encoding/binary"
	"log"
	"math"
	"strings"
	"time"

	"gitee.com/GBase8s/go-gbase8s/internal/constants"
	"gitee.com/GBase8s/go-gbase8s/internal/protocol"
	"gitee.com/GBase8s/go-gbase8s/internal/typeconv"
	"gitee.com/GBase8s/go-gbase8s/internal/util"
)

// UDT 协议头构成：1 字节 Indicator/Flag + 4 字节 Length (uint32)
const (
	udtFlagLen   = 1                        // 1 字节 UDT 状态标志位
	udtLenField  = 4                        // 4 字节 Payload 长度字段
	udtHeaderLen = udtFlagLen + udtLenField // 5 字节 协议头总长度

	headerLength = 2
)

func ParseField(rawData []byte, field protocol.DescFieldInfo, offset int, callbackFunc LoDecodeFunc,
	parseTime bool, loc *time.Location) (newOffset int, val driver.Value, textHeader []byte, err error) {
	sqtype := typeconv.MaskNoNull(field.Type)

	switch sqtype {
	case constants.SQLSMINT, constants.SQLTINYINT:
		if err := checkTruncated(rawData, offset, constants.SIZSMINT, "smint", field.Name); err != nil {
			return offset, nil, nil, err
		}
		u := binary.BigEndian.Uint16(rawData[offset:])
		offset += constants.SIZSMINT
		if u == constants.SMALLINT_NULL {
			val = nil
		} else {
			val = int64(int16(u))
		}

	case constants.SQLINT, constants.SQLSERIAL, constants.SQLMDINT:
		if err := checkTruncated(rawData, offset, constants.SIZINT, "integer", field.Name); err != nil {
			return offset, nil, nil, err
		}
		u := binary.BigEndian.Uint32(rawData[offset:])
		offset += constants.SIZINT
		if u == constants.INTEGER_NULL {
			val = nil
		} else {
			val = int64(int32(u))
		}

	case constants.SQLBIGINT, constants.SQLBIGSERIAL, constants.SQLBIGINTUNS:
		if err := checkTruncated(rawData, offset, constants.SIZBIGINT, "bigint", field.Name); err != nil {
			return offset, nil, nil, err
		}
		u := binary.BigEndian.Uint64(rawData[offset:])
		offset += constants.SIZBIGINT
		if u == constants.BIGINT_NULL {
			val = nil
		} else {
			val = int64(u)
		}

	case constants.SQLINT8, constants.SQLSERIAL8:
		if err := checkTruncated(rawData, offset, constants.SIZINT8, "int8", field.Name); err != nil {
			return offset, nil, nil, err
		}
		u8, isNull := typeconv.DecodeInt8(rawData[offset : offset+constants.SIZINT8])
		if isNull {
			val = nil
		} else {
			val = u8
		}
		offset += constants.SIZINT8

	case constants.SQLSMFLOAT:
		if err := checkTruncated(rawData, offset, constants.SIZSMFLOAT, "smfloat", field.Name); err != nil {
			return offset, nil, nil, err
		}
		d1Bits := binary.BigEndian.Uint32(rawData[offset:])
		offset += constants.SIZSMFLOAT
		if d1Bits == constants.FLOAT32_NULL {
			val = nil
		} else {
			val = math.Float32frombits(d1Bits)
		}

	case constants.SQLFLOAT:
		if err := checkTruncated(rawData, offset, constants.SIZFLOAT, "float", field.Name); err != nil {
			return offset, nil, nil, err
		}
		d1Bits := binary.BigEndian.Uint64(rawData[offset:])
		offset += constants.SIZFLOAT
		if d1Bits == constants.FLOAT64_NULL {
			val = nil
		} else {
			val = math.Float64frombits(d1Bits)
		}

	case constants.SQLMONEY, constants.SQLDECIMAL:
		decLen := typeconv.DecimalByteLen(int(field.Len))
		if err := checkTruncated(rawData, offset, decLen, "decimal/money", field.Name); err != nil {
			return offset, nil, nil, err
		}
		valDec, decErr := typeconv.DecimalDecode(rawData[offset : offset+decLen])
		if decErr != nil {
			return offset, nil, nil, util.WrapError("parse_decimal", util.KindProtocol,
				"failed to decode decimal/money value for column "+field.Name, decErr)
		}
		if len(valDec) == 0 {
			val = nil
		} else {
			val = valDec
		}
		offset += decLen

	case constants.SQLDATE:
		if err := checkTruncated(rawData, offset, constants.SIZDATE, "date", field.Name); err != nil {
			return offset, nil, nil, err
		}
		if binary.BigEndian.Uint32(rawData[offset:]) == constants.INTEGER_NULL {
			val = nil
		} else {
			valStr, dErr := typeconv.DateDecode(rawData[offset : offset+constants.SIZDATE])
			if dErr != nil {
				return offset, nil, nil, util.WrapError("parse_date", util.KindProtocol,
					"failed to decode date value for column "+field.Name, dErr)
			}
			val = valStr
			if parseTime {
				valDt, perr := typeconv.ParseDateTime(valStr, loc)
				if perr == nil {
					val = valDt
				} else {
					log.Println("parse_time_error", perr)
				}
			}
		}
		offset += constants.SIZDATE

	case constants.SQLDTIME, constants.SQLINTERVAL, constants.SQLTIMESTAMP:
		dtLen := typeconv.CalcDtiFieldLength(int16(field.Len))
		if err := checkTruncated(rawData, offset, dtLen, "datetime", field.Name); err != nil {
			return offset, nil, nil, err
		}
		raw := rawData[offset : offset+dtLen]
		if isAllZero(raw) { // 全零字节 = NULL，这是 Informix/GBase 系时间类型的惯例编码
			val = nil
		} else {
			valStr, dtErr := typeconv.DTimeDecode(raw, int16(field.Len))
			if dtErr != nil {
				return offset, nil, nil, util.WrapError("parse_dtime", util.KindProtocol,
					"failed to decode datetime value for column "+field.Name, dtErr)
			}
			//val = trimLeadingZeros(valStr) // 是否移除前面的0
			val = valStr
			if parseTime {
				valDt, perr := typeconv.ParseDateTime(valStr, loc)
				if perr == nil {
					val = valDt
				} else {
					log.Println("parse_dt_time_error", perr)
				}
			}
		}
		offset += dtLen

	case constants.SQLCHAR, constants.SQLNCHAR:
		length := int(field.Len)
		if err := checkTruncated(rawData, offset, length, "char", field.Name); err != nil {
			return offset, nil, nil, err
		}
		// 零内存分配 NULL 判定
		if length > 0 && rawData[offset] == constants.CHAR_NULL_BYTE {
			val = nil
		} else {
			originVal := string(rawData[offset : offset+length])
			val = strings.TrimRight(originVal, " \x00") // 裁剪尾部空格与 ASCII 0
		}
		offset += length

	case constants.SQLVCHAR, constants.SQLVCHAR2, constants.SQLNVCHAR, constants.SQLNVCHAR2:
		if err := checkTruncated(rawData, offset, headerLength, "varchar length", field.Name); err != nil {
			return offset, nil, nil, err
		}
		length := int(binary.BigEndian.Uint16(rawData[offset:]))
		offset += headerLength

		if err := checkTruncated(rawData, offset, length, "varchar data", field.Name); err != nil {
			return offset, nil, nil, err
		}
		strVal := string(rawData[offset : offset+length])
		if strVal == constants.CHAR_NULL {
			val = nil
		} else {
			val = strVal
		}
		offset += length

	case constants.SQLTEXT, constants.SQLBYTES:
		if err := checkTruncated(rawData, offset, constants.SIZTEXT, "text/bytes", field.Name); err != nil {
			return offset, nil, nil, err
		}
		textStruct, bErr := typeconv.DecodeText(rawData[offset : offset+constants.SIZTEXT])
		if bErr != nil {
			return offset, nil, nil, util.WrapError("parse_text", util.KindInternal,
				"failed to parse text/bytes header for column "+field.Name, bErr)
		}
		if textStruct.IsNull() {
			val = nil
		} else {
			textHeader = typeconv.EncodeText(textStruct)
		}
		offset += constants.SIZTEXT

	case constants.SQLUDTVAR, constants.SQLUDTFIXED, constants.SQLSENDRECV:
		switch field.ExtInfo.ExtID {
		case constants.XID_LVARCHAR, constants.XID_JSON, constants.XID_BSON, constants.XID_CLOB2, constants.XID_RAW, constants.XID_VARBINARY:
			payload, nextOff, isNull, err := parseUDTData(rawData, offset, field.Name, "lvarchar")
			if err != nil {
				return offset, nil, nil, err
			}
			offset = nextOff
			if !isNull {
				val = string(payload)
			}

		case constants.XID_BOOLEAN:
			payload, nextOff, isNull, err := parseUDTData(rawData, offset, field.Name, "bool")
			if err != nil {
				return offset, nil, nil, err
			}
			offset = nextOff
			if !isNull {
				if len(payload) == 0 {
					return offset, nil, nil, util.NewErrorf("parse_bool", util.KindProtocol,
						"empty payload for boolean column %s", field.Name)
				}
				val = payload[0] != 0 // 非 0 即为 true
			}

		case constants.XID_BLOB, constants.XID_CLOB:
			payload, nextOff, isNull, err := parseUDTData(rawData, offset, field.Name, "blob/clob")
			if err != nil {
				return offset, nil, nil, err
			}
			offset = nextOff
			if !isNull {
				val, err = callbackFunc(payload)
				if err != nil {
					return offset, nil, nil, util.WrapError("parse_bclob", util.KindProtocol,
						"blob/clob decode callback failed for column "+field.Name, err)
				}
			}

		default:
			return offset, nil, nil, util.NewErrorf("bind_udt_var", util.KindInvalidArg, "unsupported UDT type %v", field.ExtInfo.ExtID)
		}

	default:
		return offset, nil, nil, util.NewErrorf("parse_field", util.KindInternal,
			"unsupported column type %d (raw=%d, ext_id=%d) for field %s", sqtype, field.Type, field.ExtInfo.ExtID, field.Name)
	}

	return offset, val, textHeader, nil
}

func checkTruncated(rawData []byte, offset, need int, typeName, colName string) error {
	if need < 0 {
		return util.NewErrorf("parse_"+typeName, util.KindProtocol,
			"invalid length %d for column %s", need, colName)
	}
	got := len(rawData) - offset
	if got < need {
		if got < 0 {
			got = 0
		}
		return util.NewErrorf("parse_"+typeName, util.KindProtocol,
			"truncated %s data for column %s (need %d bytes, got %d)", typeName, colName, need, got)
	}
	return nil
}

func parseUDTData(rawData []byte, offset int, colName, typeName string) (payload []byte, nextOffset int, isNull bool, err error) {
	if err := checkTruncated(rawData, offset, udtHeaderLen, typeName+" header", colName); err != nil {
		return nil, offset, false, err
	}

	if rawData[offset] == constants.UDT_NULL_FLAG {
		return nil, offset + udtHeaderLen, true, nil
	}

	length := int(binary.BigEndian.Uint32(rawData[offset+udtFlagLen:]))
	payloadOffset := offset + udtHeaderLen

	if err := checkTruncated(rawData, payloadOffset, length, typeName+" data", colName); err != nil {
		return nil, offset, false, err
	}

	return rawData[payloadOffset : payloadOffset+length], payloadOffset + length, false, nil
}

func isAllZero(b []byte) bool {
	for _, c := range b {
		if c != 0 {
			return false
		}
	}
	return true
}

func trimLeadingZeros(s string) string {
	if s == "" {
		return ""
	}

	isNeg := false
	if s[0] == '-' {
		isNeg = true
		s = s[1:]
	}

	s = strings.TrimLeft(s, "0")
	if s == "" {
		return "0"
	}

	if isNeg {
		return "-" + s
	}
	return s
}
