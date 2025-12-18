package parser

import (
	"bytes"
	"database/sql/driver"
	"encoding/binary"
	"fmt"
	"math"
	"reflect"
	"strconv"
	"strings"
	"time"

	"github.com/maktub/go-gbase8s/internal/constants"
	"github.com/maktub/go-gbase8s/internal/protocol"
	"github.com/maktub/go-gbase8s/internal/util"
)

const (
	FloatPrecision    = 0x1400
	DateTimePrecision = 0x130f
	BoolTrueBytes     = "\x00\x00\x00\x01\x01\x00"
	BoolFalseBytes    = "\x00\x00\x00\x01\x00\x00"
)

type UnifiedType int

const (
	UNull UnifiedType = iota
	UInt64
	UFloat64
	UString
	UBytes
	UBool
	UTime
)

type UValue struct {
	Kind UnifiedType
	I64  int64
	F64  float64
	S    string
	B    []byte
	Bool bool
	Time time.Time
}

func InputField(buf *bytes.Buffer, value any, field protocol.IdescField) error {
	uv := normalize(value)
	var sqtype int
	sqtype = constants.UdtConv(int(field.SqlType), field.ExtInfo.ExtID)
	if sqtype == int(field.SqlType) {
		sqtype = constants.MASKNONULL(int(field.SqlType))
	}
	return bind(buf, uv, sqtype)
}

// 将任意 Go 值转换为统一类型
func normalize(v any) UValue {
	if v == nil {
		return UValue{Kind: UNull}
	}
	// 优先 driver.Valuer
	if valuer, ok := v.(driver.Valuer); ok {
		driverVal, err := valuer.Value()
		if err != nil {
			return UValue{Kind: UNull}
		}
		return normalize(driverVal)
	}
	rv := reflect.ValueOf(v)
	for rv.Kind() == reflect.Ptr {
		if rv.IsNil() {
			return UValue{Kind: UNull}
		}
		rv = rv.Elem()
	}

	switch rv.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return UValue{Kind: UInt64, I64: rv.Int()}
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return UValue{Kind: UInt64, I64: int64(rv.Uint())}
	case reflect.Float32, reflect.Float64:
		return UValue{Kind: UFloat64, F64: rv.Float()}
	case reflect.Bool:
		return UValue{Kind: UBool, Bool: rv.Bool()}
	case reflect.String:
		return UValue{Kind: UString, S: rv.String()}
	case reflect.Slice:
		if rv.Type().Elem().Kind() == reflect.Uint8 {
			return UValue{Kind: UBytes, B: rv.Bytes()}
		}
	case reflect.Struct:
		switch actual := v.(type) {
		case time.Time:
			return UValue{Kind: UTime, Time: actual}
		case *time.Time:
			if actual != nil {
				return UValue{Kind: UTime, Time: *actual}
			}
			return UValue{Kind: UNull}
		}
	}
	return UValue{Kind: UString, S: fmt.Sprintf("%v", v)}
}

func bind(buf *bytes.Buffer, uv UValue, sqtype int) error {
	if uv.Kind == UNull {
		return writeNullValue(buf)
	}
	if sqtype == constants.SQLUNKNOWN {
		switch uv.Kind {
		case UInt64:
			sqtype = constants.SQLBIGINT
		case UFloat64:
			sqtype = constants.SQLFLOAT
		case UBool:
			sqtype = constants.SQLBOOL
		case UTime:
			sqtype = constants.SQLDTIME
		case UBytes:
			sqtype = constants.SQLBYTES
		default:
			sqtype = constants.SQLCHAR
		}
	}
	switch sqtype {
	case constants.SQLSMINT, constants.SQLINT, constants.SQLSERIAL, constants.SQLBIGINT, constants.SQLBIGSERIAL,
		constants.SQLINT8, constants.SQLSERIAL8:
		return bindInt(buf, uv)
	case constants.SQLSMFLOAT, constants.SQLFLOAT:
		return bindFloat64(buf, uv)
	case constants.SQLMONEY, constants.SQLDECIMAL:
		return bindDecimal(buf, uv)
	case constants.SQLVCHAR, constants.SQLVCHAR2, constants.SQLNVCHAR, constants.SQLNVCHAR2,
		constants.SQLLVARCHAR, constants.SQLCHAR, constants.SQLNCHAR:
		return bindString(buf, uv)
	case constants.SQLTEXT, constants.SQLBYTES:
		return bindTextOrBytes(buf, uint16(sqtype))
	case constants.SQLBOOL:
		return bindBool(buf, uv)
	case constants.SQLDTIME, constants.SQLDATE:
		return bindDateTime(buf, uv)
	case constants.SQLINTERVAL:
		return bindDateTime(buf, uv)
	default:
		return util.Newf("bind_input_field", util.KindInternal, "unsupported SQL type %d for field", sqtype)
	}
}

// 写入 NULL
func writeNullValue(buf *bytes.Buffer) error {
	util.WriteUShort(buf, constants.SQLNULL)
	util.WriteShort(buf, constants.IndicatorNull)
	util.WriteShort(buf, constants.Precision0)
	return nil
}
func bindInt(buf *bytes.Buffer, uv UValue) error {
	val, err := uv.toInt64()
	if err != nil {
		return util.Wrap("bind_int", util.KindInvalidArg, "failed to convert value to integer", err)
	}
	util.WriteUShort(buf, constants.SQLBIGINT)
	util.WriteShort(buf, constants.IndicatorNotNull)
	util.WriteUShort(buf, preMake(19, 0))
	util.WriteLong(buf, val)
	return nil
}

func bindFloat64(buf *bytes.Buffer, uv UValue) error {
	val, err := uv.toFloat64()
	if err != nil {
		return util.Wrap("bind_float64", util.KindInvalidArg, "failed to convert value to float64", err)
	}
	util.WriteUShort(buf, constants.SQLFLOAT)
	util.WriteShort(buf, constants.IndicatorNotNull)
	util.WriteUShort(buf, FloatPrecision)
	bits := math.Float64bits(val)
	if err := binary.Write(buf, binary.BigEndian, bits); err != nil {
		return util.Wrap("bind_float64", util.KindIO, "failed to write float64 value", err)
	}
	return nil
}
func bindDecimal(buf *bytes.Buffer, uv UValue) error {
	return bindString(buf, uv)
}

func bindString(buf *bytes.Buffer, uv UValue) error {
	s := uv.String()
	util.WriteUShort(buf, constants.SQLCHAR)
	util.WriteShort(buf, constants.IndicatorNotNull)
	util.WriteShort(buf, constants.Precision0)
	util.WritePadLenBlkStr(buf, s)
	return nil
}

func bindTextOrBytes(buf *bytes.Buffer, t uint16) error {
	util.WriteUShort(buf, t)
	util.WriteShort(buf, constants.IndicatorNotNull)
	util.WriteShort(buf, constants.Precision0)
	tmpblob := tBlob{}
	util.WriteBytes(buf, tmpblob.Serialize())
	return nil
}

func bindBool(buf *bytes.Buffer, uv UValue) error {
	b, err := uv.toBool()
	if err != nil {
		return util.Wrap("bind_bool", util.KindInvalidArg, "failed to convert value to boolean", err)
	}
	util.WriteUShort(buf, constants.SQLBOOL)
	util.WritePadLenBlkStr(buf, "")
	util.WritePadLenBlkStr(buf, "")
	util.WriteShort(buf, constants.IndicatorNotNull)
	util.WriteShort(buf, constants.Precision0)
	if b {
		buf.WriteString(BoolTrueBytes)
	} else {
		buf.WriteString(BoolFalseBytes)
	}
	return nil
}

// time.Time
func bindDateTime(buf *bytes.Buffer, uv UValue) error {
	if uv.Kind != UTime {
		return bindString(buf, uv)
	}
	t := uv.Time
	util.WriteUShort(buf, constants.SQLDTIME)
	util.WriteShort(buf, constants.IndicatorNotNull)
	util.WriteUShort(buf, DateTimePrecision)
	dtBytes, dtLen := encodeDateTime(t)
	util.WriteShort(buf, dtLen)
	util.WriteBytes(buf, dtBytes)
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

func preMake(x, y uint8) uint16 {
	return (uint16(x) << 8) + uint16(y)
}

func (uv UValue) String() string {
	switch uv.Kind {
	case UString:
		return uv.S
	case UBytes:
		return string(uv.B)
	case UInt64:
		return strconv.FormatInt(uv.I64, 10)
	case UFloat64:
		return strconv.FormatFloat(uv.F64, 'f', -1, 64)
	case UBool:
		return strconv.FormatBool(uv.Bool)
	case UTime:
		return uv.Time.Format(constants.LayoutDt5)
	default:
		return fmt.Sprintf("%+v", uv)
	}
}

func (uv UValue) toInt64() (int64, error) {
	switch uv.Kind {
	case UInt64:
		return uv.I64, nil
	case UString:
		return strconv.ParseInt(uv.S, 10, 64)
	default:
		return strconv.ParseInt(uv.String(), 10, 64)
	}
}

func (uv UValue) toFloat64() (float64, error) {
	switch uv.Kind {
	case UFloat64:
		return uv.F64, nil
	case UInt64:
		return float64(uv.I64), nil
	case UString:
		return strconv.ParseFloat(uv.S, 64)
	default:
		return strconv.ParseFloat(uv.String(), 64)
	}
}

func (uv UValue) toBool() (bool, error) {
	switch uv.Kind {
	case UBool:
		return uv.Bool, nil
	case UString:
		return strconv.ParseBool(uv.S)
	case UInt64:
		return uv.I64 != 0, nil
	default:
		return strconv.ParseBool(uv.String())
	}
}
