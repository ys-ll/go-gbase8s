package parser

import (
	"database/sql/driver"
	"encoding/binary"
	"math"
	"strings"
	"time"

	"github.com/maktub/go-gbase8s/internal/constants"
	"github.com/maktub/go-gbase8s/internal/protocol"
	"github.com/maktub/go-gbase8s/internal/util"
)

func ParseField(rawData []byte, field protocol.DescFieldInfo, offset int, parseTime bool) (newOffset int, val driver.Value, blobHeader []byte, err error) {
	var sqtype int
	sqtype = constants.UdtConv(int(field.Type), field.ExtInfo.ExtID)
	if sqtype == int(field.Type) {
		sqtype = constants.MASKNONULL(int(field.Type))
	}
	switch sqtype {
	case constants.SQLSMINT:
		if len(rawData) < offset+constants.SIZSMINT {
			return offset, nil, nil, util.Newf("parse_smint", util.KindProtocol,
				"truncated smint data for column %s (need %d bytes, got %d)",
				field.Name, constants.SIZSMINT, len(rawData)-offset)
		}
		u := binary.BigEndian.Uint16(rawData[offset : offset+constants.SIZSMINT])
		val = int64(int16(u))
		offset += constants.SIZSMINT

	case constants.SQLINT, constants.SQLSERIAL:
		if len(rawData) < offset+constants.SIZINT {
			return offset, nil, nil, util.Newf("parse_integer", util.KindProtocol,
				"truncated integer data for column %s (need %d bytes, got %d)",
				field.Name, constants.SIZINT, len(rawData)-offset)
		}
		u := binary.BigEndian.Uint32(rawData[offset : offset+constants.SIZINT])
		val = int64(int32(u))
		offset += constants.SIZINT

	case constants.SQLBIGINT, constants.SQLBIGSERIAL:
		if len(rawData) < offset+constants.SIZBIGINT {
			return offset, nil, nil, util.Newf("parse_bigint", util.KindProtocol,
				"truncated bigint data for column %s (need %d bytes, got %d)",
				field.Name, constants.SIZBIGINT, len(rawData)-offset)
		}
		u := binary.BigEndian.Uint64(rawData[offset : offset+constants.SIZBIGINT])
		val = int64(u)
		offset += constants.SIZBIGINT

	case constants.SQLINT8, constants.SQLSERIAL8:
		if len(rawData) < offset+constants.SIZINT8 {
			return offset, nil, nil, util.Newf("parse_int8", util.KindProtocol,
				"truncated int8 data for column %s (need %d bytes, got %d)",
				field.Name, constants.SIZINT8, len(rawData)-offset)
		}
		// 结构拆分：2 + 4 + 4
		sign := binary.BigEndian.Uint16(rawData[offset : offset+2])
		low := binary.BigEndian.Uint32(rawData[offset+2 : offset+6])
		high := binary.BigEndian.Uint32(rawData[offset+6 : offset+10])
		// 合并成完整 64 位数
		value := (uint64(high) << 32) | uint64(low)
		if sign == 0xFFFF { // 判断符号
			val = -int64(value)
		} else {
			val = int64(value)
		}
		offset += constants.SIZINT8

	case constants.SQLSMFLOAT:
		if len(rawData) < offset+int(constants.SIZSMFLOAT) {
			return offset, nil, nil, util.Newf("parse_smfloat", util.KindProtocol,
				"truncated smfloat data for column %s (need %d bytes, got %d)",
				field.Name, constants.SIZSMFLOAT, len(rawData)-offset)
		}
		d1Bits := binary.BigEndian.Uint32(rawData[offset : offset+int(constants.SIZSMFLOAT)])
		val = math.Float32frombits(d1Bits)
		offset += int(constants.SIZSMFLOAT)

	case constants.SQLFLOAT:
		if len(rawData) < offset+int(constants.SIZFLOAT) {
			return offset, nil, nil, util.Newf("parse_float", util.KindProtocol,
				"truncated float data for column %s (need %d bytes, got %d)",
				field.Name, constants.SIZFLOAT, len(rawData)-offset)
		}
		d1Bits := binary.BigEndian.Uint64(rawData[offset : offset+int(constants.SIZFLOAT)])
		val = math.Float64frombits(d1Bits)
		offset += int(constants.SIZFLOAT)

	case constants.SQLMONEY, constants.SQLDECIMAL:
		decLen, _, _ := util.GetDecimalLength(int(field.Len))
		if len(rawData) < offset+decLen {
			return offset, nil, nil, util.Newf("parse_decimal", util.KindProtocol,
				"truncated decimal/money data for column %s (need %d bytes, got %d)",
				field.Name, decLen, len(rawData)-offset)
		}
		val = util.NewDecimal(rawData[offset : offset+decLen]).ToString()
		offset += decLen

	case constants.SQLDTIME, constants.SQLINTERVAL:
		_, high, low := util.GetDTimeLength(int(field.Len))
		dtLen, _, _ := util.GetDecimalLength(int(field.Len))
		deciVal := util.NewDecimal(rawData[offset : offset+dtLen]).ToString()
		if len(rawData) < offset+dtLen {
			return offset, nil, nil, util.Newf("parse_dtime", util.KindProtocol,
				"truncated dtime/interval data for column %s (need %d bytes, got %d)",
				field.Name, dtLen, len(rawData)-offset)
		}
		gdt := util.GDateTime{}
		layout, dtpos, fracpos := gdt.GetLayout(high, low)
		dtVal := gdt.DeciConvDtVal(deciVal, dtpos, fracpos)
		if sqtype == constants.SQLINTERVAL {
			val = gdt.SplitDatetimeField(high, low, dtVal, true)
		} else {
			if parseTime {
				val, err = time.Parse(layout, dtVal)
				if err != nil {
					return offset, nil, nil, util.Wrap("parse_datetime", util.KindProtocol,
						"failed to parse datetime value", err, false, map[string]interface{}{
							"layout": layout,
							"value":  dtVal,
							"column": field.Name,
						})

				}
			} else {
				val = gdt.SplitDatetimeField(high, low, dtVal, false)
			}
		}
		offset += dtLen

	case constants.SQLDATE:
		dateLen := int(field.Len)
		if len(rawData) < offset+dateLen {
			return offset, nil, nil, util.Newf("parse_date", util.KindProtocol,
				"truncated date data for column %s (need %d bytes, got %d)",
				field.Name, dateLen, len(rawData)-offset)
		}
		val = (util.GDate{}).ParseDate(rawData[offset : offset+dateLen])
		if !parseTime {
			val = val.(time.Time).Format(constants.LayoutDate)
		}
		offset += dateLen

	case constants.SQLBOOL:
		const BOOL_NULL_LEN = 5
		if len(rawData) < offset+BOOL_NULL_LEN {
			return offset, nil, nil, util.Newf("parse_bool", util.KindProtocol,
				"truncated bool length for column %s (need %d bytes, got %d)",
				field.Name, BOOL_NULL_LEN, len(rawData)-offset)
		}
		if rawData[offset] != 0 {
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
			return offset, nil, nil, util.Newf("parse_varchar", util.KindProtocol,
				"truncated varchar length for column %s (need %d bytes, got %d)",
				field.Name, headerLength, len(rawData)-offset)
		}
		length := int(binary.BigEndian.Uint16(rawData[offset : offset+headerLength]))
		offset += headerLength
		if len(rawData) < offset+length {
			return offset, nil, nil, util.Newf("parse_varchar", util.KindProtocol,
				"truncated varchar data for column %s (need %d bytes, got %d)",
				field.Name, length, len(rawData)-offset)
		}
		val = string(rawData[offset : offset+length])
		offset += length

	case constants.SQLLVARCHAR:
		const LVARCHAR_NULL_LEN = 5
		const LVARCHAR_NULL_FLAG_LEN = 1
		const LVARCHAR_LEN_FIELD = 4
		if len(rawData) < offset+LVARCHAR_NULL_LEN {
			return offset, nil, nil, util.Newf("parse_lvarchar", util.KindProtocol,
				"truncated lvarchar length for column %s (need %d bytes, got %d)",
				field.Name, LVARCHAR_NULL_LEN, len(rawData)-offset)
		}
		if rawData[offset] != 0 { // NULL判断
			val = nil
			offset += LVARCHAR_NULL_LEN
		} else { // 有值，继续读取长度
			offset += LVARCHAR_NULL_FLAG_LEN
			if len(rawData) < offset+LVARCHAR_LEN_FIELD {
				return offset, nil, nil, util.Newf("parse_lvarchar", util.KindProtocol,
					"truncated lvarchar length field for column %s (need %d bytes, got %d)",
					field.Name, LVARCHAR_LEN_FIELD, len(rawData)-offset)
			}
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
			return offset, nil, nil, util.Newf("parse_char", util.KindProtocol,
				"truncated char data for column %s (need %d bytes, got %d)",
				field.Name, length, len(rawData)-offset)
		}
		originVal := string(rawData[offset : offset+length])
		val = strings.TrimRight(originVal, " ")
		offset += length

	case constants.SQLTEXT, constants.SQLBYTES: //blob
		blobSize := 64
		if len(rawData) < offset+blobSize {
			return offset, nil, nil, util.Newf("parse_char", util.KindProtocol,
				"truncated char data for column %s (need %d bytes, got %d)",
				field.Name, blobSize, len(rawData)-offset)
		}
		blobStruct, err := readBlob(rawData[offset : offset+blobSize])

		if err != nil {
			return offset, nil, nil, util.Wrap("parse_field", util.KindInternal,
				"error parsing blob data error", err, false, nil)
		}
		blobHeader = blobStruct.Serialize()

	// TODO: 根据你的协议解析数字 其他类型
	default:
		return offset, nil, nil, util.Newf("parse_field", util.KindInternal,
			"unsupported column type %v for field %s", field.Type, field.Name)
	}
	return offset, val, blobHeader, nil
}
