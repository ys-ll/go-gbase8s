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
	"gitee.com/GBase8s/go-gbase8s/internal/util"
)

func ParseField(rawData []byte, field protocol.DescFieldInfo, offset int, interFunc LoRWorkFunc, parseTime bool) (newOffset int,
	val driver.Value, blobHeader []byte, err error) {
	var sqtype int
	sqtype = constants.UdtConv(int(field.Type), field.ExtInfo.ExtID)
	if sqtype == int(field.Type) {
		sqtype = constants.MASKNONULL(int(field.Type))
	}
	switch sqtype {
	case constants.SQLSMINT:
		if len(rawData) < offset+constants.SIZSMINT {
			return offset, nil, nil, util.Newf("parse_smint", util.KindProtocol, "truncated smint data for column %s (need %d bytes, got %d)",
				field.Name, constants.SIZSMINT, len(rawData)-offset)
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
			return offset, nil, nil, util.Newf("parse_integer", util.KindProtocol, "truncated integer data for column %s (need %d bytes, got %d)",
				field.Name, constants.SIZINT, len(rawData)-offset)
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
			return offset, nil, nil, util.Newf("parse_bigint", util.KindProtocol, "truncated bigint data for column %s (need %d bytes, got %d)",
				field.Name, constants.SIZBIGINT, len(rawData)-offset)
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
			return offset, nil, nil, util.Newf("parse_int8", util.KindProtocol, "truncated int8 data for column %s (need %d bytes, got %d)",
				field.Name, constants.SIZINT8, len(rawData)-offset)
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
			return offset, nil, nil, util.Newf("parse_smfloat", util.KindProtocol, "truncated smfloat data for column %s (need %d bytes, got %d)",
				field.Name, constants.SIZSMFLOAT, len(rawData)-offset)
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
			return offset, nil, nil, util.Newf("parse_float", util.KindProtocol, "truncated float data for column %s (need %d bytes, got %d)",
				field.Name, constants.SIZFLOAT, len(rawData)-offset)
		}
		d1Bits := binary.BigEndian.Uint64(rawData[offset : offset+int(constants.SIZFLOAT)])
		if d1Bits == constants.FLOAT64_NULL {
			val = nil
		} else {
			val = math.Float64frombits(d1Bits)
		}
		offset += int(constants.SIZFLOAT)

	case constants.SQLMONEY, constants.SQLDECIMAL:
		decLen, _, _ := util.GetDecimalLength(int(field.Len))
		if len(rawData) < offset+decLen {
			return offset, nil, nil, util.Newf("parse_decimal", util.KindProtocol, "truncated decimal/money data for column %s (need %d bytes, got %d)",
				field.Name, decLen, len(rawData)-offset)
		}
		valDec := util.NewDecimal(rawData[offset : offset+decLen]).ToString()
		if len(valDec) == 0 {
			val = nil
		} else {
			val = valDec
		}
		offset += decLen

	case constants.SQLDTIME: // constants.SQLINTERVAL 不支持
		gdt := util.NewGDateTime(int(field.Len))
		dtLen := gdt.Length
		deciVal := util.NewDecimal(rawData[offset : offset+dtLen]).ToString()
		if len(rawData) < offset+dtLen {
			return offset, nil, nil, util.Newf("parse_dtime", util.KindProtocol, "truncated dtime/interval data for column %s (need %d bytes, got %d)",
				field.Name, dtLen, len(rawData)-offset)
		}
		if len(deciVal) == 0 {
			val = nil
		} else {
			layout, dtstart, dtlen, fraclen := gdt.GetLayout()
			dtVal := gdt.DeciConvDtVal(deciVal, dtstart, dtlen, fraclen)
			if parseTime {
				val, err = time.Parse(layout, dtVal)
				if err != nil {
					return offset, nil, nil, util.Wrap("parse_datetime", util.KindProtocol, "failed to parse datetime value", err)
				}
			} else {
				val = gdt.SplitDatetimeField(dtVal, false)
			}
		}
		offset += dtLen

	case constants.SQLDATE:
		dateLen := int(field.Len)
		if len(rawData) < offset+dateLen {
			return offset, nil, nil, util.Newf("parse_date", util.KindProtocol, "truncated date data for column %s (need %d bytes, got %d)",
				field.Name, dateLen, len(rawData)-offset)
		}
		if binary.BigEndian.Uint32(rawData[offset:offset+dateLen]) == constants.INTEGER_NULL {
			val = nil
		} else {
			val = (util.NewGDate()).ParseDateToString(rawData[offset : offset+dateLen])
		}
		offset += dateLen

	case constants.SQLBOOL:
		const BOOL_NULL_LEN = 5
		if len(rawData) < offset+BOOL_NULL_LEN {
			return offset, nil, nil, util.Newf("parse_bool", util.KindProtocol, "truncated bool length for column %s (need %d bytes, got %d)",
				field.Name, BOOL_NULL_LEN, len(rawData)-offset)
		}
		if rawData[offset] == constants.BOOL_FIRST_FLAG_NULL {
			val = nil
			offset += BOOL_NULL_LEN
		} else {
			if len(rawData) < offset+BOOL_NULL_LEN+constants.SIZBOOL {
				return offset, nil, nil, util.Newf("parse_bool", util.KindProtocol,
					"truncated bool length for column %s (need %d bytes, got %d)",
					field.Name, BOOL_NULL_LEN+constants.SIZBOOL, len(rawData)-offset)
			}
			offset += BOOL_NULL_LEN
			val = rawData[offset] != 0
			offset += constants.SIZBOOL
		}

	case constants.SQLVCHAR, constants.SQLVCHAR2, constants.SQLNVCHAR, constants.SQLNVCHAR2:
		const headerLength = 2
		if len(rawData) < offset+headerLength {
			return offset, nil, nil, util.Newf("parse_varchar", util.KindProtocol, "truncated varchar length for column %s (need %d bytes, got %d)",
				field.Name, headerLength, len(rawData)-offset)
		}
		length := int(binary.BigEndian.Uint16(rawData[offset : offset+headerLength]))
		offset += headerLength
		if len(rawData) < offset+length {
			return offset, nil, nil, util.Newf("parse_varchar", util.KindProtocol, "truncated varchar data for column %s (need %d bytes, got %d)",
				field.Name, length, len(rawData)-offset)
		}
		val = string(rawData[offset : offset+length])
		if val == constants.CHAR_NULL {
			val = nil
		}
		offset += length

	case constants.SQLLVARCHAR:
		const LVARCHAR_NULL_LEN = 5
		const LVARCHAR_NULL_FLAG_LEN = 1
		const LVARCHAR_LEN_FIELD = 4
		if len(rawData) < offset+LVARCHAR_NULL_LEN {
			return offset, nil, nil, util.Newf("parse_lvarchar", util.KindProtocol, "truncated lvarchar length for column %s (need %d bytes, got %d)",
				field.Name, LVARCHAR_NULL_LEN, len(rawData)-offset)
		}
		if rawData[offset] == constants.LVARCHAR_FIRST_FLAG_NULL { // NULL判断
			val = nil
			offset += LVARCHAR_NULL_LEN
		} else { // 有值，继续读取长度
			offset += LVARCHAR_NULL_FLAG_LEN
			length := int(binary.BigEndian.Uint32(rawData[offset : offset+LVARCHAR_LEN_FIELD]))
			offset += LVARCHAR_LEN_FIELD
			if len(rawData) < offset+length {
				return offset, nil, nil, util.Newf("parse_lvarchar", util.KindProtocol,
					"truncated lvarchar data for column %s (need %d bytes, got %d)",
					field.Name, length, len(rawData)-offset)
			}
			val = string(rawData[offset : offset+length])
			offset += length
		}

	case constants.SQLCHAR, constants.SQLNCHAR:
		length := int(field.Len)
		if len(rawData) < offset+length {
			return offset, nil, nil, util.Newf("parse_char", util.KindProtocol, "truncated char data for column %s (need %d bytes, got %d)",
				field.Name, length, len(rawData)-offset)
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
			return offset, nil, nil, util.Newf("parse_text", util.KindProtocol, "truncated char data for column %s (need %d bytes, got %d)",
				field.Name, constants.SIZTEXT, len(rawData)-offset)
		}
		blobStruct, err := readBlob(rawData[offset : offset+constants.SIZTEXT])
		if err != nil {
			return offset, nil, nil, util.Wrap("parse_text", util.KindInternal, "error parsing text data error", err)
		}
		if blobStruct.IsNull() {
			val = nil
		} else {
			blobHeader = blobStruct.Serialize()
		}
		offset += constants.SIZTEXT

	case constants.SQLBLOB, constants.SQLCLOB: //blob clob
		const LO_NULL_LEN = 5
		const LO_NULL_FLAG_LEN = 1
		const LO_LEN_FIELD = 4
		if len(rawData) < offset+LO_NULL_LEN {
			return offset, nil, nil, util.Newf("parse_lvarchar", util.KindProtocol, "truncated lvarchar length for column %s (need %d bytes, got %d)",
				field.Name, LO_NULL_LEN, len(rawData)-offset)
		}
		if rawData[offset] == constants.LVARCHAR_FIRST_FLAG_NULL { // NULL判断
			val = nil
			offset += LO_NULL_LEN
		} else { // 有值，继续读取长度
			offset += LO_NULL_FLAG_LEN
			length := int(binary.BigEndian.Uint32(rawData[offset : offset+LO_LEN_FIELD]))
			offset += LO_LEN_FIELD
			if len(rawData) < offset+length {
				return offset, nil, nil, util.Newf("parse_lvarchar", util.KindProtocol,
					"truncated lvarchar data for column %s (need %d bytes, got %d)",
					field.Name, length, len(rawData)-offset)
			}
			val, err = interFunc(rawData[offset : offset+length])
			offset += length
		}
	default:
		return offset, nil, nil, util.Newf("parse_field", util.KindInternal, "unsupported column type %v for field %s", field.Type, field.Name)
	}
	return offset, val, blobHeader, nil
}
