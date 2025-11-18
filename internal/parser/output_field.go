package parser

import (
	"database/sql/driver"
	"encoding/binary"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/maktub/go-gbase8s/internal/constants"
	"github.com/maktub/go-gbase8s/internal/protocol"
	"github.com/maktub/go-gbase8s/internal/util"
)

func ParseField(rawData []byte, field protocol.DescFieldInfo, offset int, parseTime bool) (newOffset int, val driver.Value, err error) {
	var sqtype int
	sqtype = constants.UdtConv(int(field.Type), field.ExtInfo.ExtID)
	if sqtype == int(field.Type) {
		sqtype = constants.MASKNONULL(int(field.Type))
	}
	switch sqtype {
	case constants.SQLSMINT:
		if len(rawData) < offset+constants.SIZSMINT {
			return offset, nil, fmt.Errorf("truncated smint data for column %s", field.Name)
		}
		u := binary.BigEndian.Uint16(rawData[offset : offset+constants.SIZSMINT])
		val = int64(int16(u))
		offset += constants.SIZSMINT

	case constants.SQLINT, constants.SQLSERIAL:
		if len(rawData) < offset+constants.SIZINT {
			return offset, nil, fmt.Errorf("truncated integer data for column %s", field.Name)
		}
		u := binary.BigEndian.Uint32(rawData[offset : offset+constants.SIZINT])
		val = int64(int32(u))
		offset += constants.SIZINT

	case constants.SQLBIGINT, constants.SQLBIGSERIAL:
		if len(rawData) < offset+constants.SIZBIGINT {
			return offset, nil, fmt.Errorf("truncated bigint data for column %s", field.Name)
		}
		u := binary.BigEndian.Uint64(rawData[offset : offset+constants.SIZBIGINT])
		val = int64(u)
		offset += constants.SIZBIGINT

	case constants.SQLINT8, constants.SQLSERIAL8:
		if len(rawData) < offset+constants.SIZINT8 {
			return offset, nil, fmt.Errorf("truncated int8 data for column %s", field.Name)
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
			return offset, nil, fmt.Errorf("truncated smfloat data for column %s (need 4 bytes, got %d)", field.Name, len(rawData)-offset)
		}
		fmt.Println(constants.SIZSMFLOAT, constants.SIZFLOAT)
		d1Bits := binary.BigEndian.Uint32(rawData[offset : offset+int(constants.SIZSMFLOAT)])
		val = math.Float32frombits(d1Bits)
		offset += int(constants.SIZSMFLOAT)

	case constants.SQLFLOAT:
		if len(rawData) < offset+int(constants.SIZFLOAT) {
			return offset, nil, fmt.Errorf("truncated float data for column %s (need 8 bytes, got %d)", field.Name, len(rawData)-offset)
		}
		d1Bits := binary.BigEndian.Uint64(rawData[offset : offset+int(constants.SIZFLOAT)])
		val = math.Float64frombits(d1Bits)
		offset += int(constants.SIZFLOAT)

	case constants.SQLMONEY, constants.SQLDECIMAL:
		decLen, _, _ := util.GetDecimalLength(int(field.Len))
		if len(rawData) < offset+decLen {
			return offset, nil, fmt.Errorf("truncated decimal/money data for column %s (need %d bytes, got %d)", field.Name, decLen, len(rawData)-offset)
		}
		val = util.NewDecimal(rawData[offset : offset+decLen]).ToString()
		offset += decLen

	case constants.SQLDTIME, constants.SQLINTERVAL:
		_, high, low := util.GetDTimeLength(int(field.Len))
		dtLen, _, _ := util.GetDecimalLength(int(field.Len))
		deciVal := util.NewDecimal(rawData[offset : offset+dtLen]).ToString()
		if len(rawData) < offset+dtLen {
			return offset, nil, fmt.Errorf("truncated dtime/interval data for column %s (need %d bytes, got %d)", field.Name, dtLen, len(rawData)-offset)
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
					return offset, "", err
				}
			} else {
				val = gdt.SplitDatetimeField(high, low, dtVal, false)
			}
		}
		offset += dtLen

	case constants.SQLDATE:
		dateLen := int(field.Len)
		if len(rawData) < offset+dateLen {
			return offset, nil, fmt.Errorf("truncated date data for column %s (need %d bytes, got %d)", field.Name, dateLen, len(rawData)-offset)
		}
		val = (util.GDate{}).ParseDate(rawData[offset : offset+dateLen])
		if !parseTime {
			val = val.(time.Time).Format(constants.LayoutDate)
		}
		offset += dateLen

	case constants.SQLBOOL:
		const BOOL_NULL_LEN = 5
		if len(rawData) < offset+BOOL_NULL_LEN {
			return offset, nil, fmt.Errorf("truncated bool length for column %s", field.Name)
		}
		if rawData[offset] != 0 {
			val = nil
			offset += BOOL_NULL_LEN
		} else {
			if len(rawData) < offset+BOOL_NULL_LEN+constants.SIZBOOL {
				return offset, nil, fmt.Errorf("truncated bool length for column %s", field.Name)
			}
			offset += BOOL_NULL_LEN
			val = rawData[offset] != 0
			offset += constants.SIZBOOL
		}

	case constants.SQLVCHAR, constants.SQLVCHAR2, constants.SQLNVCHAR, constants.SQLNVCHAR2:
		if len(rawData) < offset+2 {
			return offset, nil, fmt.Errorf("truncated varchar length for column %s", field.Name)
		}
		length := int(binary.BigEndian.Uint16(rawData[offset : offset+2]))
		offset += 2
		if len(rawData) < offset+length {
			return offset, nil, fmt.Errorf("truncated varchar data for column %s", field.Name)
		}
		val = string(rawData[offset : offset+length])
		offset += length

	case constants.SQLLVARCHAR:
		const LVARCHAR_NULL_LEN = 5
		const LVARCHAR_NULL_FLAG_LEN = 1
		const LVARCHAR_LEN_FIELD = 4
		if len(rawData) < offset+LVARCHAR_NULL_LEN {
			return offset, nil, fmt.Errorf("truncated lvarchar length for column %s", field.Name)
		}
		if rawData[offset] != 0 { // NULL判断
			val = nil
			offset += LVARCHAR_NULL_LEN
		} else { // 有值，继续读取长度
			offset += LVARCHAR_NULL_FLAG_LEN
			if len(rawData) < offset+LVARCHAR_LEN_FIELD {
				return offset, nil, fmt.Errorf("truncated lvarchar length field for column %s", field.Name)
			}
			length := int(binary.BigEndian.Uint32(rawData[offset : offset+LVARCHAR_LEN_FIELD]))
			offset += LVARCHAR_LEN_FIELD
			if len(rawData) < offset+length {
				return offset, nil, fmt.Errorf("truncated lvarchar data for column %s", field.Name)
			}
			val = string(rawData[offset : offset+length])
			offset += length
		}

	case constants.SQLCHAR, constants.SQLNCHAR:
		length := int(field.Len)
		if len(rawData) < offset+length {
			return offset, nil, fmt.Errorf("truncated char data for column %s (need %d bytes, got %d)", field.Name, length, len(rawData)-offset)
		}
		originVal := string(rawData[offset : offset+length])
		val = strings.TrimRight(originVal, " ")
		offset += length

		// TODO: 根据你的协议解析数字 其他类型
	case constants.SQLTEXT, constants.SQLBYTES: //blob
		return offset, nil, fmt.Errorf("SQLTEXT/SQLBYTES parsing not implemented for column %s", field.Name)

	default:
		return offset, nil, fmt.Errorf("unsupported column type %v for field %s", field.Type, field.Name)
	}
	return offset, val, nil
}
