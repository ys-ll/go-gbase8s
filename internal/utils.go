package internal

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"strconv"
	"time"

	"github.com/maktub/go-gbase8s/internal/constants"
)

const (
	nullByte    byte = 0x00
	incomplete       = "INCOMPLETE SQTYPE"
	invalidData      = "INVALID DATA"
)

func WriteUShort(buf *bytes.Buffer, v uint16) error {
	return binary.Write(buf, binary.BigEndian, v)
}

func WriteUInt(buf *bytes.Buffer, v uint32) error {
	return binary.Write(buf, binary.BigEndian, v)
}

func WriteULong(buf *bytes.Buffer, v uint64) error {
	return binary.Write(buf, binary.BigEndian, v)
}

func WriteShort(buf *bytes.Buffer, v int16) error {
	return binary.Write(buf, binary.BigEndian, v)
}

func WriteInt(buf *bytes.Buffer, v int32) error {
	return binary.Write(buf, binary.BigEndian, v)
}

func WriteLong(buf *bytes.Buffer, v int64) error {
	return binary.Write(buf, binary.BigEndian, v)
}

func WriteByte(buf *bytes.Buffer, v byte) error {
	return buf.WriteByte(v)
}

func WriteBytes(buf *bytes.Buffer, v []byte) (int, error) {
	return buf.Write(v)
}

func WriteFixedStr(buf *bytes.Buffer, s string, fixedLen int) error {
	data := make([]byte, fixedLen)
	copy(data, s)
	_, err := buf.Write(data)
	return err
}

func WriteCLenStyleStr(buf *bytes.Buffer, s string) error {
	data := []byte(s)
	data = append(data, nullByte)
	if err := WriteUShort(buf, uint16(len(data))); err != nil {
		return err
	}
	_, err := buf.Write(data)
	return err
}

func WritePadLenBlkStr(buf *bytes.Buffer, s string) error {
	return writePadLenAndBlkStr(buf, s, false)
}

func WritePad4LenBlkStr(buf *bytes.Buffer, s string) error {
	return writePadLenAndBlkStr(buf, s, true)
}

func writePadLenAndBlkStr(buf *bytes.Buffer, s string, isBig bool) error {
	data := []byte(s)
	originLen := len(data)
	if isBig {
		if err := WriteUInt(buf, uint32(originLen)); err != nil {
			return err
		}
	} else {
		if err := WriteUShort(buf, uint16(originLen)); err != nil {
			return err
		}
	}
	if originLen%2 == 1 {
		data = append(data, nullByte)
	}
	_, err := buf.Write(data)
	return err
}

func GetSqName(data []byte) string {
	if data == nil {
		return invalidData
	}
	if len(data) < 2 {
		return incomplete
	}
	pt := constants.ProtocolType(uint16(data[0])<<8 | uint16(data[1]))
	return pt.String()
}

func GetSqTypeName(t uint16) string {
	pt := constants.ProtocolType(t)
	return pt.String()
}

// -------------------------- to type begin --------------------------

// ToString 将任意类型转换为字符串
func ToString(val any) string {
	if val == nil {
		return ""
	}
	switch v := val.(type) {
	case string:
		return v
	case []byte:
		return string(v)
	case fmt.Stringer:
		return v.String()
	case bool:
		return strconv.FormatBool(v)
	case int, int8, int16, int32, int64:
		return fmt.Sprintf("%d", v)
	case uint, uint8, uint16, uint32, uint64:
		return fmt.Sprintf("%d", v)
	case float32, float64:
		return fmt.Sprintf("%v", v)
	default:
		return fmt.Sprintf("%v", v)
	}
}

// ToInt 将任意类型转换为 int
func ToInt(val any) (int, error) {
	if val == nil {
		return 0, fmt.Errorf("cannot convert nil to int")
	}
	switch v := val.(type) {
	case int:
		return v, nil
	case int8:
		return int(v), nil
	case int16:
		return int(v), nil
	case int32:
		return int(v), nil
	case int64:
		return int(v), nil
	case uint:
		return int(v), nil
	case uint8:
		return int(v), nil
	case uint16:
		return int(v), nil
	case uint32:
		return int(v), nil
	case uint64:
		return int(v), nil
	case float32:
		return int(v), nil
	case float64:
		return int(v), nil
	case bool:
		if v {
			return 1, nil
		}
		return 0, nil
	case string:
		return strconv.Atoi(v)
	default:
		return 0, fmt.Errorf("cannot convert %T to int", val)
	}
}

// ToInt16 将任意类型转换为 int16
func ToInt16(val any) (int16, error) {
	if val == nil {
		return 0, fmt.Errorf("cannot convert nil to int16")
	}
	switch v := val.(type) {
	case int16:
		return v, nil
	case int:
		return int16(v), nil
	case int8:
		return int16(v), nil
	case int32:
		return int16(v), nil
	case int64:
		return int16(v), nil
	case uint16:
		return int16(v), nil
	case uint8:
		return int16(v), nil
	case string:
		n, err := strconv.ParseInt(v, 10, 16)
		return int16(n), err
	default:
		return 0, fmt.Errorf("cannot convert %T to int16", val)
	}
}

// ToInt32 将任意类型转换为 int32
func ToInt32(val any) (int32, error) {
	if val == nil {
		return 0, fmt.Errorf("cannot convert nil to int32")
	}
	switch v := val.(type) {
	case int32:
		return v, nil
	case int:
		return int32(v), nil
	case int8:
		return int32(v), nil
	case int16:
		return int32(v), nil
	case int64:
		return int32(v), nil
	case uint32:
		return int32(v), nil
	case string:
		n, err := strconv.ParseInt(v, 10, 32)
		return int32(n), err
	default:
		return 0, fmt.Errorf("cannot convert %T to int32", val)
	}
}

// ToInt64 将任意类型转换为 int64
func ToInt64(val any) (int64, error) {
	if val == nil {
		return 0, fmt.Errorf("cannot convert nil to int64")
	}
	switch v := val.(type) {
	case int64:
		return v, nil
	case int:
		return int64(v), nil
	case int8:
		return int64(v), nil
	case int16:
		return int64(v), nil
	case int32:
		return int64(v), nil
	case uint:
		return int64(v), nil
	case uint32:
		return int64(v), nil
	case uint64:
		return int64(v), nil
	case float32:
		return int64(v), nil
	case float64:
		return int64(v), nil
	case string:
		return strconv.ParseInt(v, 10, 64)
	default:
		return 0, fmt.Errorf("cannot convert %T to int64", val)
	}
}

// ToUint32 将任意类型转换为 uint32
func ToUint32(val any) (uint32, error) {
	if val == nil {
		return 0, fmt.Errorf("cannot convert nil to uint32")
	}
	switch v := val.(type) {
	case uint32:
		return v, nil
	case int:
		if v < 0 {
			return 0, fmt.Errorf("cannot convert negative int to uint32")
		}
		return uint32(v), nil
	case int32:
		if v < 0 {
			return 0, fmt.Errorf("cannot convert negative int32 to uint32")
		}
		return uint32(v), nil
	case int64:
		if v < 0 {
			return 0, fmt.Errorf("cannot convert negative int64 to uint32")
		}
		return uint32(v), nil
	case uint:
		return uint32(v), nil
	case uint64:
		return uint32(v), nil
	case string:
		n, err := strconv.ParseUint(v, 10, 32)
		return uint32(n), err
	default:
		return 0, fmt.Errorf("cannot convert %T to uint32", val)
	}
}

// ToUint64 将任意类型转换为 uint64
func ToUint64(val any) (uint64, error) {
	if val == nil {
		return 0, fmt.Errorf("cannot convert nil to uint64")
	}
	switch v := val.(type) {
	case uint64:
		return v, nil
	case int:
		if v < 0 {
			return 0, fmt.Errorf("cannot convert negative int to uint64")
		}
		return uint64(v), nil
	case int64:
		if v < 0 {
			return 0, fmt.Errorf("cannot convert negative int64 to uint64")
		}
		return uint64(v), nil
	case uint:
		return uint64(v), nil
	case uint32:
		return uint64(v), nil
	case string:
		return strconv.ParseUint(v, 10, 64)
	default:
		return 0, fmt.Errorf("cannot convert %T to uint64", val)
	}
}

// ToFloat32 将任意类型转换为 float32
func ToFloat32(val any) (float32, error) {
	if val == nil {
		return 0, fmt.Errorf("cannot convert nil to float32")
	}
	switch v := val.(type) {
	case float32:
		return v, nil
	case float64:
		return float32(v), nil
	case int:
		return float32(v), nil
	case int32:
		return float32(v), nil
	case int64:
		return float32(v), nil
	case uint32:
		return float32(v), nil
	case string:
		n, err := strconv.ParseFloat(v, 32)
		return float32(n), err
	default:
		return 0, fmt.Errorf("cannot convert %T to float32", val)
	}
}

// ToFloat64 将任意类型转换为 float64
func ToFloat64(val any) (float64, error) {
	if val == nil {
		return 0, fmt.Errorf("cannot convert nil to float64")
	}
	switch v := val.(type) {
	case float64:
		return v, nil
	case float32:
		return float64(v), nil
	case int:
		return float64(v), nil
	case int32:
		return float64(v), nil
	case int64:
		return float64(v), nil
	case uint32:
		return float64(v), nil
	case uint64:
		return float64(v), nil
	case string:
		return strconv.ParseFloat(v, 64)
	default:
		return 0, fmt.Errorf("cannot convert %T to float64", val)
	}
}

// ToBool 将任意类型转换为 bool
func ToBool(val any) (bool, error) {
	if val == nil {
		return false, nil
	}
	switch v := val.(type) {
	case bool:
		return v, nil
	case int, int8, int16, int32, int64:
		return v != 0, nil
	case uint, uint8, uint16, uint32, uint64:
		return v != 0, nil
	case float32:
		return v != 0, nil
	case float64:
		return v != 0, nil
	case string:
		return strconv.ParseBool(v)
	default:
		return false, fmt.Errorf("cannot convert %T to bool", val)
	}
}

// ToBytes 将任意类型转换为 []byte
func ToBytes(val any) ([]byte, error) {
	if val == nil {
		return nil, nil
	}
	switch v := val.(type) {
	case []byte:
		return v, nil
	case string:
		return []byte(v), nil
	default:
		return []byte(ToString(val)), nil
	}
}

// ToTime 将任意类型转换为 time.Time
func ToTime(val any) (time.Time, error) {
	if val == nil {
		return time.Time{}, fmt.Errorf("cannot convert nil to time.Time")
	}
	switch v := val.(type) {
	case time.Time:
		return v, nil
	case string:
		// 尝试多种时间格式
		formats := []string{
			time.RFC3339,
			time.RFC3339Nano,
			"2006-01-02 15:04:05",
			"2006-01-02",
			"2006/01/02 15:04:05",
			"2006/01/02",
		}
		for _, format := range formats {
			if t, err := time.Parse(format, v); err == nil {
				return t, nil
			}
		}
		return time.Time{}, fmt.Errorf("cannot parse time from string: %s", v)
	case int64:
		// Unix 时间戳(秒)
		return time.Unix(v, 0), nil
	default:
		return time.Time{}, fmt.Errorf("cannot convert %T to time.Time", val)
	}
}

// ToStringSlice 将任意类型转换为 []string
func ToStringSlice(val any) ([]string, error) {
	if val == nil {
		return nil, nil
	}
	switch v := val.(type) {
	case []string:
		return v, nil
	case []any:
		result := make([]string, len(v))
		for i, item := range v {
			result[i] = ToString(item)
		}
		return result, nil
	default:
		return nil, fmt.Errorf("cannot convert %T to []string", val)
	}
}

// ToIntSlice 将任意类型转换为 []int
func ToIntSlice(val any) ([]int, error) {
	if val == nil {
		return nil, nil
	}
	switch v := val.(type) {
	case []int:
		return v, nil
	case []any:
		result := make([]int, len(v))
		for i, item := range v {
			n, err := ToInt(item)
			if err != nil {
				return nil, fmt.Errorf("cannot convert element %d: %w", i, err)
			}
			result[i] = n
		}
		return result, nil
	default:
		return nil, fmt.Errorf("cannot convert %T to []int", val)
	}
}

// MustToString 强制转换为 string,失败返回默认值
func MustToString(val any, defaultVal ...string) string {
	result := ToString(val)
	if result == "" && len(defaultVal) > 0 {
		return defaultVal[0]
	}
	return result
}

// MustToInt 强制转换为 int,失败返回默认值
func MustToInt(val any, defaultVal ...int) int {
	result, err := ToInt(val)
	if err != nil && len(defaultVal) > 0 {
		return defaultVal[0]
	}
	return result
}

// MustToBool 强制转换为 bool,失败返回默认值
func MustToBool(val any, defaultVal ...bool) bool {
	result, err := ToBool(val)
	if err != nil && len(defaultVal) > 0 {
		return defaultVal[0]
	}
	return result
}

// -------------------------- to type begin --------------------------
