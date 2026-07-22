// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package parser

import (
	"bytes"
	"database/sql/driver"
	"fmt"
	"math"
	"reflect"
	"strconv"
	"strings"
	"time"

	"gitee.com/GBase8s/go-gbase8s/internal/constants"
	"gitee.com/GBase8s/go-gbase8s/internal/protocol"
	"gitee.com/GBase8s/go-gbase8s/internal/transport"
	"gitee.com/GBase8s/go-gbase8s/internal/typeconv"
	"gitee.com/GBase8s/go-gbase8s/internal/util"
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

	indicatorNull    = -1 // value  null
	indicatorNotNull = 0  //value not null
	precision0       = 0
)

type LoWorkFunc func(string) ([]byte, error)
type LoRWorkFunc func([]byte) ([]byte, error)

type UValue struct {
	Kind UnifiedType
	I64  int64
	F64  float64
	S    string
	B    []byte
	Bool bool
	Time time.Time
}

func InputField(buf *bytes.Buffer, value any, field protocol.IdescField, interFunc LoWorkFunc) error {
	uv := normalize(value)
	var sqtype int
	sqtype = typeconv.UdtConv(int(field.SqlType), field.ExtInfo.ExtID)
	if sqtype == int(field.SqlType) {
		sqtype = typeconv.MASKNONULL(int(field.SqlType))
	}
	extName := field.ExtInfo.ExtTypeName
	dLength := int(field.Length)
	return bind(buf, uv, sqtype, dLength, extName, interFunc)
}

// 将任意 Go 值转换为统一类型
func normalize(v any) UValue {
	if v == nil {
		return UValue{Kind: UNull}
	}
	// 优先 driver.Valuer
	if valuer, ok := v.(driver.Valuer); ok {
		rv := reflect.ValueOf(v)
		if rv.Kind() == reflect.Pointer && rv.IsNil() {
			return UValue{Kind: UNull}
		}
		driverVal, err := valuer.Value()
		if err != nil {
			return UValue{Kind: UNull}
		}
		return normalize(driverVal)
	}
	rv := reflect.ValueOf(v)
	for rv.Kind() == reflect.Pointer {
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

func bind(buf *bytes.Buffer, uv UValue, sqtype, dLength int, extName string, interFunc LoWorkFunc) error {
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
			sqtype = constants.SQLVCHAR
		}
	}
	var tt time.Time
	if sqtype == constants.SQLDATE || sqtype == constants.SQLDTIME {
		var isDate bool
		tt, isDate = uv.toDate(dLength)
		if !isDate {
			return writeNullValue(buf)
		}
	}
	if sqtype == constants.SQLDECIMAL && uv.Kind == UFloat64 {
		av := math.Abs(uv.F64)
		if av != 0 && (av >= 1e32 || av < 1e-31) {
			sqtype = constants.SQLFLOAT
		}
	}

	// 以下逻辑须统一处理
	if sqtype == constants.SQLBLOB || sqtype == constants.SQLCLOB {
		transport.WriteUShort(buf, constants.SQLSENDRECV)
		transport.WritePadLenBlkStr(buf, "gbasedbt")
		transport.WritePadLenBlkStr(buf, extName)
		return bindBlobOrClob(buf, uv, interFunc)
	}

	transport.WriteUShort(buf, uint16(sqtype))
	if !typeconv.IsSimpleType(sqtype) { // 特殊类型的 extname exttype 统一处理
		transport.WritePadLenBlkStr(buf, "gbasedbt")
		transport.WritePadLenBlkStr(buf, extName)
	}
	transport.WriteShort(buf, indicatorNotNull)
	switch sqtype {
	case constants.SQLSMINT:
		return bindSmInt(buf, uv)
	case constants.SQLINT, constants.SQLSERIAL:
		return bindInt(buf, uv)
	case constants.SQLINT8, constants.SQLSERIAL8:
		return bindInt8(buf, uv)
	case constants.SQLBIGINT, constants.SQLBIGSERIAL:
		return bindBigInt(buf, uv)
	case constants.SQLSMFLOAT:
		return bindFloat32(buf, uv)
	case constants.SQLFLOAT:
		return bindFloat64(buf, uv)
	case constants.SQLMONEY, constants.SQLDECIMAL:
		return bindDecimal(buf, uv)
	case constants.SQLBOOL:
		return bindBool(buf, uv)
	case constants.SQLDATE:
		return bindDate(buf, tt)
	case constants.SQLDTIME: // constants.SQLINTERVAL 为实现
		return bindDateTime(buf, tt)
	case constants.SQLCHAR, constants.SQLNCHAR,
		constants.SQLVCHAR, constants.SQLNVCHAR,
		constants.SQLVCHAR2, constants.SQLNVCHAR2:
		return bindString(buf, uv)
	case constants.SQLTEXT, constants.SQLBYTES:
		return bindTextOrBytes(buf)
	case constants.SQLLVARCHAR: // SQLLVARCHAR( bson, json)
		return bindLString(buf, uv)
	case constants.SQLUDTFIXED:
		return bindUdt(buf, uv)
	case constants.SQLUDTVAR, constants.SQLSENDRECV: // 转换类型 虚拟
		return bindUdt(buf, uv)
	default:
		return util.NewErrorf("bind_input_field", util.KindInternal, "unsupported SQL type %d for field", sqtype)
	}
}

// 写入 NULL
func writeNullValue(buf *bytes.Buffer) error {
	transport.WriteUShort(buf, constants.SQLNULL)
	transport.WriteShort(buf, indicatorNull)
	transport.WriteShort(buf, precision0)
	return nil
}

func bindSmInt(buf *bytes.Buffer, uv UValue) error {
	val, err := uv.toInt64()
	if err != nil {
		return util.WrapError("bind_smint", util.KindInvalidArg, "failed to convert value to integer(smint)", err)
	}
	transport.WriteUShort(buf, preMake(5, 0))
	transport.WriteShort(buf, int16(val))
	return nil
}

func bindInt(buf *bytes.Buffer, uv UValue) error {
	val, err := uv.toInt64()
	if err != nil {
		return util.WrapError("bind_int", util.KindInvalidArg, "failed to convert value to integer(int)", err)
	}
	transport.WriteUShort(buf, preMake(10, 0))
	transport.WriteInt(buf, int32(val))
	return nil
}

func bindInt8(buf *bytes.Buffer, uv UValue) error {
	val, err := uv.toInt64()
	if err != nil {
		return util.WrapError("bind_bigint", util.KindInvalidArg, "failed to convert value to integer(int8)", err)
	}
	transport.WriteUShort(buf, preMake(19, 0))
	transport.WriteInt64AsGbInt8(buf, val)
	return nil
}
func bindBigInt(buf *bytes.Buffer, uv UValue) error {
	val, err := uv.toInt64()
	if err != nil {
		return util.WrapError("bind_bigint", util.KindInvalidArg, "failed to convert value to integer(bigint)", err)
	}
	transport.WriteUShort(buf, preMake(19, 0))
	transport.WriteLong(buf, val)
	return nil
}

func bindFloat32(buf *bytes.Buffer, uv UValue) error {
	val, err := uv.toFloat64()
	if err != nil {
		return util.WrapError("bind_float32", util.KindInvalidArg, "failed to convert value to float64(32)", err)
	}
	transport.WriteUShort(buf, precision0)
	transport.WriteUInt(buf, math.Float32bits(float32(val)))
	return nil
}

func bindFloat64(buf *bytes.Buffer, uv UValue) error {
	val, err := uv.toFloat64()
	if err != nil {
		return util.WrapError("bind_float64", util.KindInvalidArg, "failed to convert value to float64", err)
	}
	transport.WriteUShort(buf, precision0)
	transport.WriteULong(buf, math.Float64bits(val))
	return nil
}
func bindDecimal(buf *bytes.Buffer, uv UValue) error {
	s := uv.toString()
	dec := typeconv.NewDecimalByStr(s)
	prec, scale := dec.ToPrec()
	transport.WriteUShort(buf, preMake(uint8(prec), uint8(scale))) // 0x130f
	byLen, byData := dec.ToByte()
	transport.WriteShort(buf, byLen)
	transport.WriteBytes(buf, byData)
	if byLen%2 != 0 {
		transport.WriteByte(buf, 0x00)
	}
	return nil
}

func bindBool(buf *bytes.Buffer, uv UValue) error {
	b, err := uv.toBool()
	if err != nil {
		return util.WrapError("bind_bool", util.KindInvalidArg, "failed to convert value to boolean", err)
	}
	transport.WriteUShort(buf, precision0)
	transport.WriteInt(buf, 1) // length
	if b {
		transport.WriteBytes(buf, []byte{0x01, 0x00})
	} else {
		transport.WriteBytes(buf, []byte{0x00, 0x00})
	}
	return nil
}

func bindString(buf *bytes.Buffer, uv UValue) error {
	s := uv.toString()
	transport.WriteUShort(buf, precision0)
	transport.WritePadLenBlkStr(buf, s)
	return nil
}

func bindLString(buf *bytes.Buffer, uv UValue) error {
	s := uv.toString()
	transport.WriteUShort(buf, precision0)
	transport.WritePad4LenBlkStr(buf, s)
	return nil
}

func bindTextOrBytes(buf *bytes.Buffer) error {
	transport.WriteUShort(buf, precision0)
	tmpblob := typeconv.TBlob{}
	transport.WriteBytes(buf, tmpblob.Serialize())
	return nil
}

func bindUdt(buf *bytes.Buffer, uv UValue) error {
	bindLString(buf, uv)
	return nil
}

func bindBlobOrClob(buf *bytes.Buffer, uv UValue, callbackFunc LoWorkFunc) error {
	transport.WriteUShort(buf, indicatorNotNull)
	transport.WriteUShort(buf, precision0)
	if callbackFunc != nil { // 使用全局回调函数处理 BLOB/CLOB
		data, err := callbackFunc(uv.toString())
		if err != nil {
			return err
		}
		return transport.WritePad4LenBlkStr(buf, string(data))
	}
	return util.NewErrorf("bind_blob", util.KindInvalidArg, "no blob handler set for BLOB/CLOB type")
}

func bindDate(buf *bytes.Buffer, t time.Time) error {
	transport.WriteUShort(buf, preMake(10, 0))
	transport.WriteInt(buf, (typeconv.NewGDate()).DateToDays(t))
	return nil
}

// time.Time
func bindDateTime(buf *bytes.Buffer, t time.Time) error {
	transport.WriteUShort(buf, 0x130f) // 0x130f 精度8+6+5=21 小数5（10+5?）
	dtBytes, dtLen := encodeDateTime(t)
	transport.WriteShort(buf, dtLen)
	transport.WriteBytes(buf, dtBytes)
	return nil
}

func encodeDateTime(dt time.Time) ([]byte, int16) {
	ts := dt.Format(constants.LayoutDt5)
	digits := strings.ReplaceAll(ts, ".", "")
	buf := make([]byte, 0, 1+(len(digits)+1)/2)
	buf = append(buf, byte(0xC7)) // 整数(14)和小数(5)是固定  199 => 1100 0111 低 7 位 = 0x47 = 71 指数 = 71 - 64 = 7
	for i := 0; i < len(digits); i += 2 {
		if i+1 < len(digits) { // 情况 A: 剩余至少两位 (例如 "20") // Atoi("20") = 20 -> hex: 0x14
			hi := digits[i] - '0'
			lo := digits[i+1] - '0'
			buf = append(buf, hi*10+lo)
		} else { // 最后一位，右补 0 情况 B: 只剩最后一位("3") 根据示例 123 -> 12, 30 (0x0c, 0x1e)，最后一位需 * 10
			buf = append(buf, (digits[i]-'0')*10)
		}
	}
	byLen := int16(len(buf))
	if byLen%2 != 0 {
		buf = append(buf, 0x00)
	}
	return buf, byLen
}

func preMake(x, y uint8) uint16 {
	return (uint16(x) << 8) + uint16(y)
}

func (uv UValue) toString() string {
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
		return strconv.ParseInt(uv.toString(), 10, 64)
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
		return strconv.ParseFloat(uv.toString(), 64)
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
		return strconv.ParseBool(uv.toString())
	}
}

func (uv UValue) toDate(dLength int) (time.Time, bool) {
	switch uv.Kind {
	case UTime:
		return uv.Time, true
	case UString:
		t, err := typeconv.NewGDateTime(dLength).FillTemplate(uv.S)
		if err != nil {
			return time.Time{}, false
		}
		return t, true
	case UInt64:
		return time.Unix(uv.I64, 0), true
	default:
		return time.Time{}, false // 返回零值
	}
}
