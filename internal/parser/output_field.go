// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package parser

import (
	"database/sql/driver"
	"encoding/binary"
	"math"
	"strings"
	"time"

	"gitee.com/GBase8s/go-gbase8s/internal/constants"
	"gitee.com/GBase8s/go-gbase8s/internal/protocol"
	"gitee.com/GBase8s/go-gbase8s/internal/typeconv"
	"gitee.com/GBase8s/go-gbase8s/internal/util"
)

// 类型固定长度常量
const (
	lvarcharNullLen     = 5
	lvarcharNullFlagLen = 1
	lvarcharLenField    = 4

	loNullLen     = 5
	loNullFlagLen = 1
	loLenField    = 4

	boolNullLen = 5

	headerLength = 2
)

func ParseField(rawData []byte, field protocol.DescFieldInfo, offset int, interFunc LoRWorkFunc, parseTime bool) (newOffset int,
	val driver.Value, blobHeader []byte, err error) {
	var sqtype int
	sqtype = typeconv.UdtConv(int(field.Type), field.ExtInfo.ExtID)
	if sqtype == int(field.Type) {
		sqtype = typeconv.MASKNONULL(int(field.Type))
	}
	switch sqtype {
	case constants.SQLSMINT:
		if len(rawData) < offset+constants.SIZSMINT {
			return offset, nil, nil, util.NewErrorf("parse_smint", util.KindProtocol,
				"truncated smint data for column %s (need %d bytes, got %d)", field.Name, constants.SIZSMINT, len(rawData)-offset)
		}
		u := binary.BigEndian.Uint16(rawData[offset : offset+constants.SIZSMINT])
		if u == constants.SMALLINT_NULL {
			val = nil
		} else {
			val = int64(int16(u))
		}
		offset += constants.SIZSMINT

	case constants.SQLINT, constants.SQLSERIAL:
		if len(rawData) < offset+constants.SIZINT {
			return offset, nil, nil, util.NewErrorf("parse_integer", util.KindProtocol,
				"truncated integer data for column %s (need %d bytes, got %d)", field.Name, constants.SIZINT, len(rawData)-offset)
		}
		u := binary.BigEndian.Uint32(rawData[offset : offset+constants.SIZINT])
		if u == constants.INTEGER_NULL {
			val = nil
		} else {
			val = int64(int32(u))
		}
		offset += constants.SIZINT

	case constants.SQLBIGINT, constants.SQLBIGSERIAL:
		if len(rawData) < offset+constants.SIZBIGINT {
			return offset, nil, nil, util.NewErrorf("parse_bigint", util.KindProtocol,
				"truncated bigint data for column %s (need %d bytes, got %d)", field.Name, constants.SIZBIGINT, len(rawData)-offset)
		}
		u := binary.BigEndian.Uint64(rawData[offset : offset+constants.SIZBIGINT])
		if u == constants.BIGINT_NULL {
			val = nil
		} else {
			val = int64(u)
		}
		offset += constants.SIZBIGINT

	case constants.SQLINT8, constants.SQLSERIAL8:
		if len(rawData) < offset+constants.SIZINT8 {
			return offset, nil, nil, util.NewErrorf("parse_int8", util.KindProtocol,
				"truncated int8 data for column %s (need %d bytes, got %d)", field.Name, constants.SIZINT8, len(rawData)-offset)
		}
		// 结构拆分：2 + 4 + 4
		sign := binary.BigEndian.Uint16(rawData[offset : offset+2])
		low := binary.BigEndian.Uint32(rawData[offset+2 : offset+6])
		high := binary.BigEndian.Uint32(rawData[offset+6 : offset+10])
		// 合并成完整 64 位数
		value := (uint64(high) << 32) | uint64(low)
		switch sign { // 判断符号
		case constants.INT8_NULL_FLAG:
			val = nil
		case constants.INT8_NEGA_FLAG:
			val = -int64(value)
		default:
			val = int64(value)
		}
		offset += constants.SIZINT8

	case constants.SQLSMFLOAT:
		if len(rawData) < offset+int(constants.SIZSMFLOAT) {
			return offset, nil, nil, util.NewErrorf("parse_smfloat", util.KindProtocol,
				"truncated smfloat data for column %s (need %d bytes, got %d)", field.Name, constants.SIZSMFLOAT, len(rawData)-offset)
		}
		d1Bits := binary.BigEndian.Uint32(rawData[offset : offset+int(constants.SIZSMFLOAT)])
		if d1Bits == constants.FLOAT32_NULL {
			val = nil
		} else {
			val = math.Float32frombits(d1Bits)
		}
		offset += int(constants.SIZSMFLOAT)

	case constants.SQLFLOAT:
		if len(rawData) < offset+int(constants.SIZFLOAT) {
			return offset, nil, nil, util.NewErrorf("parse_float", util.KindProtocol,
				"truncated float data for column %s (need %d bytes, got %d)", field.Name, constants.SIZFLOAT, len(rawData)-offset)
		}
		d1Bits := binary.BigEndian.Uint64(rawData[offset : offset+int(constants.SIZFLOAT)])
		if d1Bits == constants.FLOAT64_NULL {
			val = nil
		} else {
			val = math.Float64frombits(d1Bits)
		}
		offset += int(constants.SIZFLOAT)

	case constants.SQLMONEY, constants.SQLDECIMAL:
		decLen, _, _ := typeconv.GetDecimalLength(int(field.Len))
		if len(rawData) < offset+decLen {
			return offset, nil, nil, util.NewErrorf("parse_decimal", util.KindProtocol,
				"truncated decimal/money data for column %s (need %d bytes, got %d)", field.Name, decLen, len(rawData)-offset)
		}
		valDec := typeconv.NewDecimal(rawData[offset : offset+decLen]).ToString()
		if len(valDec) == 0 {
			val = nil
		} else {
			val = valDec
		}
		offset += decLen

	case constants.SQLDTIME: // constants.SQLINTERVAL 不支持
		gdt := typeconv.NewGDateTime(int(field.Len))
		dtLen := gdt.Length
		deciVal := typeconv.NewDecimal(rawData[offset : offset+dtLen]).ToString()
		if len(rawData) < offset+dtLen {
			return offset, nil, nil, util.NewErrorf("parse_dtime", util.KindProtocol,
				"truncated dtime/interval data for column %s (need %d bytes, got %d)", field.Name, dtLen, len(rawData)-offset)
		}
		if len(deciVal) == 0 {
			val = nil
		} else {
			layout, dtstart, dtlen, fraclen := gdt.GetLayout()
			dtVal := gdt.DeciConvDtVal(deciVal, dtstart, dtlen, fraclen)
			if parseTime {
				val, err = time.ParseInLocation(layout, dtVal, time.Local)
				if err != nil {
					return offset, nil, nil, util.WrapError("parse_datetime", util.KindProtocol, "failed to parse datetime value", err)
				}
			} else {
				val = gdt.SplitDatetimeField(dtVal, false)
			}
		}
		offset += dtLen

	case constants.SQLDATE:
		dateLen := int(field.Len)
		if len(rawData) < offset+dateLen {
			return offset, nil, nil, util.NewErrorf("parse_date", util.KindProtocol,
				"truncated date data for column %s (need %d bytes, got %d)", field.Name, dateLen, len(rawData)-offset)
		}
		if binary.BigEndian.Uint32(rawData[offset:offset+dateLen]) == constants.INTEGER_NULL {
			val = nil
		} else {
			val = (typeconv.NewGDate()).ParseDateToString(rawData[offset : offset+dateLen])
		}
		offset += dateLen

	case constants.SQLBOOL:
		if len(rawData) < offset+boolNullLen {
			return offset, nil, nil, util.NewErrorf("parse_bool", util.KindProtocol,
				"truncated bool length for column %s (need %d bytes, got %d)", field.Name, boolNullLen, len(rawData)-offset)
		}
		if rawData[offset] == constants.BOOL_FIRST_FLAG_NULL {
			val = nil
			offset += boolNullLen
		} else {
			if len(rawData) < offset+boolNullLen+constants.SIZBOOL {
				return offset, nil, nil, util.NewErrorf("parse_bool", util.KindProtocol,
					"truncated bool length for column %s (need %d bytes, got %d)",
					field.Name, boolNullLen+constants.SIZBOOL, len(rawData)-offset)
			}
			offset += boolNullLen
			val = rawData[offset] != 0
			offset += constants.SIZBOOL
		}

	case constants.SQLVCHAR, constants.SQLVCHAR2, constants.SQLNVCHAR, constants.SQLNVCHAR2:
		if len(rawData) < offset+headerLength {
			return offset, nil, nil, util.NewErrorf("parse_varchar", util.KindProtocol,
				"truncated varchar length for column %s (need %d bytes, got %d)", field.Name, headerLength, len(rawData)-offset)
		}
		length := int(binary.BigEndian.Uint16(rawData[offset : offset+headerLength]))
		offset += headerLength
		if len(rawData) < offset+length {
			return offset, nil, nil, util.NewErrorf("parse_varchar", util.KindProtocol,
				"truncated varchar data for column %s (need %d bytes, got %d)", field.Name, length, len(rawData)-offset)
		}
		val = string(rawData[offset : offset+length])
		if val == constants.CHAR_NULL {
			val = nil
		}
		offset += length

	case constants.SQLLVARCHAR:
		if len(rawData) < offset+lvarcharNullLen {
			return offset, nil, nil, util.NewErrorf("parse_lvarchar", util.KindProtocol,
				"truncated lvarchar length for column %s (need %d bytes, got %d)", field.Name, lvarcharNullLen, len(rawData)-offset)
		}
		if rawData[offset] == constants.LVARCHAR_FIRST_FLAG_NULL { // NULL判断
			val = nil
			offset += lvarcharNullLen
		} else { // 有值，继续读取长度
			offset += lvarcharNullFlagLen
			length := int(binary.BigEndian.Uint32(rawData[offset : offset+lvarcharLenField]))
			offset += lvarcharLenField
			if len(rawData) < offset+length {
				return offset, nil, nil, util.NewErrorf("parse_lvarchar", util.KindProtocol,
					"truncated lvarchar data for column %s (need %d bytes, got %d)",
					field.Name, length, len(rawData)-offset)
			}
			val = string(rawData[offset : offset+length])
			offset += length
		}

	case constants.SQLCHAR, constants.SQLNCHAR:
		length := int(field.Len)
		if len(rawData) < offset+length {
			return offset, nil, nil, util.NewErrorf("parse_char", util.KindProtocol,
				"truncated char data for column %s (need %d bytes, got %d)", field.Name, length, len(rawData)-offset)
		}
		if string(rawData[offset:offset+1]) == constants.CHAR_NULL {
			val = nil
		} else {
			originVal := string(rawData[offset : offset+length])
			val = strings.TrimRight(originVal, " \x00") // 处理结尾的 空格 或 ascii0 两种情况
		}
		offset += length

	case constants.SQLTEXT, constants.SQLBYTES: //byte text(blob)
		if len(rawData) < offset+constants.SIZTEXT {
			return offset, nil, nil, util.NewErrorf("parse_text", util.KindProtocol,
				"truncated char data for column %s (need %d bytes, got %d)", field.Name, constants.SIZTEXT, len(rawData)-offset)
		}
		blobStruct, err := typeconv.ReadBlob(rawData[offset : offset+constants.SIZTEXT])
		if err != nil {
			return offset, nil, nil, util.WrapError("parse_text", util.KindInternal, "error parsing text data error", err)
		}
		if blobStruct.IsNull() {
			val = nil
		} else {
			blobHeader = blobStruct.Serialize()
		}
		offset += constants.SIZTEXT

	case constants.SQLBLOB, constants.SQLCLOB: //blob clob
		if len(rawData) < offset+loNullLen {
			return offset, nil, nil, util.NewErrorf("parse_bclob", util.KindProtocol,
				"truncated bclob length for column %s (need %d bytes, got %d)", field.Name, loNullLen, len(rawData)-offset)
		}
		if rawData[offset] == constants.LVARCHAR_FIRST_FLAG_NULL { // NULL判断
			val = nil
			offset += loNullLen
		} else { // 有值，继续读取长度
			offset += loNullFlagLen
			length := int(binary.BigEndian.Uint32(rawData[offset : offset+loLenField]))
			offset += loLenField
			if len(rawData) < offset+length {
				return offset, nil, nil, util.NewErrorf("parse_bclob", util.KindProtocol,
					"truncated bclob data for column %s (need %d bytes, got %d)", field.Name, length, len(rawData)-offset)
			}
			val, err = interFunc(rawData[offset : offset+length])
			if err != nil {
				return offset, nil, nil, util.NewErrorf("parse_bclob", util.KindProtocol,
					"sqlblob/clob error detail  %s ", err)
			}
			offset += length
		}
	default:
		return offset, nil, nil, util.NewErrorf("parse_field", util.KindInternal, "unsupported column type %v for field %s", field.Type, field.Name)
	}
	return offset, val, blobHeader, nil
}
