package parser

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"math"
	"reflect"
	"strconv"
	"strings"
	"time"

	"github.com/maktub/go-gbase8s/internal/constants"
	"github.com/maktub/go-gbase8s/internal/util"
)

func InputField(buf *bytes.Buffer, value any) error {
	if value == nil {
		util.WriteUShort(buf, constants.SQLNULL)
		util.WriteShort(buf, constants.IndicatorNull) // indicator
		util.WriteShort(buf, constants.Precision0)
		return nil
	}

	v := reflect.ValueOf(value)
	if !v.IsValid() {
		return fmt.Errorf("invalid value")
	}

	// 处理指针类型
	if v.Kind() == reflect.Ptr {
		if v.IsNil() {
			util.WriteUShort(buf, constants.SQLNULL)
			util.WriteShort(buf, constants.IndicatorNull) // indicator
			util.WriteShort(buf, constants.Precision0)
			return nil
		}
		// 解引用指针并递归处理
		return InputField(buf, v.Elem().Interface())
	}

	switch v.Kind() {
	// === Integer types ===
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		val := v.Int()
		util.WriteUShort(buf, constants.SQLBIGINT)
		util.WriteShort(buf, constants.IndicatorNotNull)
		util.WriteUShort(buf, 0x1300) //  precision 19 digits
		util.WriteLong(buf, val)

	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		val := v.Uint()
		util.WriteUShort(buf, constants.SQLBIGINT)
		util.WriteShort(buf, constants.IndicatorNotNull)
		util.WriteUShort(buf, 0x1300) // precision 19 digits
		util.WriteLong(buf, int64(val))

	// === Float ===
	case reflect.Float32:
		f := float32(v.Float())
		util.WriteUShort(buf, constants.SQLSMFLOAT)
		util.WriteShort(buf, constants.IndicatorNotNull)
		util.WriteUShort(buf, 0x1000) //  precision 16 digits
		bits := math.Float32bits(f)
		if err := binary.Write(buf, binary.BigEndian, bits); err != nil {
			return err
		}
	case reflect.Float64:
		f := v.Float()
		util.WriteUShort(buf, constants.SQLFLOAT)
		util.WriteShort(buf, constants.IndicatorNotNull)
		util.WriteUShort(buf, 0x1400) // precision 20 digits
		bits := math.Float64bits(f)
		if err := binary.Write(buf, binary.BigEndian, bits); err != nil {
			return err
		}

	// === Boolean ===
	case reflect.Bool:
		bv := v.Bool()
		util.WriteUShort(buf, constants.SQLBOOL)
		// uscapable 复杂类型若干字段此处要补充  gbasedbt +  boolean 用空代替
		util.WritePadLenBlkStr(buf, "")
		util.WritePadLenBlkStr(buf, "")
		util.WriteUShort(buf, constants.IndicatorNotNull)
		util.WriteShort(buf, constants.Precision0)
		// 直接写入字节值而不是字符串
		if bv {
			buf.Write([]byte{0, 0, 0, 1, 1, 0})
		} else {
			buf.Write([]byte{0, 0, 0, 1, 0, 0})
		}

	// === time.Time ===
	case reflect.Struct:
		if t, ok := value.(time.Time); ok {
			util.WriteUShort(buf, constants.SQLDTIME)
			util.WriteShort(buf, constants.IndicatorNotNull)
			util.WriteUShort(buf, 0x130f) // precision=19, scale=15
			dtBytes, dtLen := encodeDateTime(t)
			util.WriteShort(buf, dtLen)
			util.WriteBytes(buf, dtBytes)
		} else {
			// 其它 struct 按字符串处理
			str := fmt.Sprintf("%v", value)
			util.WriteUShort(buf, constants.SQLCHAR)
			util.WriteShort(buf, constants.IndicatorNotNull)
			util.WriteShort(buf, constants.Precision0)
			util.WritePadLenBlkStr(buf, str)
		}
	// === String ===
	case reflect.String:
		str := v.String()
		util.WriteUShort(buf, constants.SQLCHAR)
		// uscapable todo 复杂类型若干字段
		util.WriteShort(buf, constants.IndicatorNotNull)
		util.WriteShort(buf, constants.Precision0)
		util.WritePadLenBlkStr(buf, str)

	/*
		// === Byte slice ===
		case reflect.Slice:
			if v.Type().Elem().Kind() == reflect.Uint8 {
				// []byte 类型
				bytes := v.Bytes()
				util.WriteUShort(buf, constants.SQLBLOB)
				util.WriteUShort(buf, 0) // indicator
				util.WriteUShort(buf, 0) // precision
				util.WritePadLenBlkStr(buf, string(bytes))
			} else {
				// 其他切片类型按字符串处理
				str := fmt.Sprintf("%v", value)
				util.WriteUShort(buf, constants.SQLCHAR)
				util.WriteUShort(buf, 0)
				util.WriteUShort(buf, 0)
				util.WritePadLenBlkStr(buf, str)
			}

		// === Arrays ===
		case reflect.Array:
			if v.Type().Elem().Kind() == reflect.Uint8 {
				// [N]byte 数组
				length := v.Len()
				byteSlice := make([]byte, length)
				for i := 0; i < length; i++ {
					byteSlice[i] = byte(v.Index(i).Uint())
				}
				util.WriteUShort(buf, constants.SQLBLOB)
				util.WriteUShort(buf, 0) // indicator
				util.WriteUShort(buf, 0) // precision
				util.WritePadLenBlkStr(buf, string(byteSlice))
			} else {
				// 其他数组类型按字符串处理
				str := fmt.Sprintf("%v", value)
				util.WriteUShort(buf, constants.SQLCHAR)
				util.WriteUShort(buf, 0)
				util.WriteUShort(buf, 0)
				util.WritePadLenBlkStr(buf, str)
			}

	*/

	default:
		str := fmt.Sprintf("%v", value)
		util.WriteUShort(buf, constants.SQLCHAR)
		util.WriteShort(buf, constants.IndicatorNotNull)
		util.WriteShort(buf, constants.Precision0)
		util.WritePadLenBlkStr(buf, str)
	}
	return nil
}

func encodeDateTime(dt time.Time) ([]byte, int16) {
	ts := dt.Format(constants.LayoutDt5)
	cleanTs := strings.ReplaceAll(ts, ".", "")
	result := []byte{0xC7} // 因为整数部分的指数是固定的
	length := len(cleanTs)
	for i := 0; i < length; i += 2 { // 遍历字符串，每两位取一次
		if i+1 < length { // 情况 A: 剩余至少两位 (例如 "20") // Atoi("20") = 20 -> hex: 0x14
			val, _ := strconv.Atoi(cleanTs[i : i+2])
			result = append(result, byte(val))
		} else { // 情况 B: 只剩最后一位 (例如 "3") // 根据示例 123 -> 12, 30 (0x0c, 0x1e)，最后一位需 * 10
			val, _ := strconv.Atoi(cleanTs[i : i+1])
			result = append(result, byte(val*10))
		}
	}
	byLen := int16(len(result))
	if byLen%2 != 0 {
		result = append(result, 0x00)
	}
	return result, byLen
}
