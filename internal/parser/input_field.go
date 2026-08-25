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
	"time"

	"gitee.com/GBase8s/go-gbase8s/internal/constants"
	"gitee.com/GBase8s/go-gbase8s/internal/protocol"
	"gitee.com/GBase8s/go-gbase8s/internal/transport"
	"gitee.com/GBase8s/go-gbase8s/internal/typeconv"
	"gitee.com/GBase8s/go-gbase8s/internal/util"
)

type valueKind int

const (
	kindNull valueKind = iota
	kindInt
	kindFloat
	kindString
	kindBytes
	kindBool
	kindTime
)
const (
	indicatorNull    = -1 // 值为 NULL 的 indicator
	indicatorNotNull = 0  // 值非 NULL 的 indicator

	zeroPrecision     = 0      // 无精度信息时的占位值
	smintPrecision    = 0x0500 // encodePrecisionField(5, 0) smint 最大 5 位
	intPrecision      = 0x0A00 // encodePrecisionField(10, 0) int 最大 10 位
	bigintPrecision   = 0x1300 // encodePrecisionField(19, 0) bigint 最大 5 位
	datePrecision     = 0x0A00 // encodePrecisionField(10, 0) smint 最大 10 位 yyyymmdd （天数 int 存储）
	datetimePrecision = 0x130f // encodePrecisionField(19, 15) smint 最大 19 15 位 yyyymmddhh:mm:ss.ffffff
)

type LoEncodeFunc func(string) ([]byte, error)
type LoDecodeFunc func([]byte) ([]byte, error)

type bindValue struct {
	kind     valueKind
	intVal   int64
	floatVal float64
	strVal   string
	bytesVal []byte
	boolVal  bool
	timeVal  time.Time
}

func InputField(buf *bytes.Buffer, value any, field protocol.IdescField, loc *time.Location, callbackFunc LoEncodeFunc) error {
	bv, err := normalize(value)
	if err != nil {
		return err
	}
	sqtype := typeconv.MaskNoNull(field.SqlType)
	return bind(buf, bv, sqtype, int(field.Length), field.ExtInfo, loc, callbackFunc)
}

// 将任意 Go 值转换为统一类型
func normalize(v any) (bindValue, error) {
	if util.IsNilValue(v) {
		return bindValue{kind: kindNull}, nil
	}
	// 优先 driver.Valuer
	if valuer, ok := v.(driver.Valuer); ok {
		driverVal, err := valuer.Value()
		if err != nil {
			return bindValue{}, util.WrapError("normalize", util.KindInvalidArg, "driver.Valuer.Value() returned an error", err)
		}
		return normalize(driverVal)
	}
	rv := reflect.ValueOf(v)
	for rv.Kind() == reflect.Pointer {
		if rv.IsNil() {
			return bindValue{kind: kindNull}, nil
		}
		rv = rv.Elem()
	}

	switch rv.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return bindValue{kind: kindInt, intVal: rv.Int()}, nil
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return bindValue{kind: kindInt, intVal: int64(rv.Uint())}, nil
	case reflect.Float32, reflect.Float64:
		return bindValue{kind: kindFloat, floatVal: rv.Float()}, nil
	case reflect.Bool:
		return bindValue{kind: kindBool, boolVal: rv.Bool()}, nil
	case reflect.String:
		return bindValue{kind: kindString, strVal: rv.String()}, nil
	case reflect.Slice:
		if rv.Type().Elem().Kind() == reflect.Uint8 {
			return bindValue{kind: kindBytes, bytesVal: rv.Bytes()}, nil
		}
	case reflect.Struct:
		timeType := reflect.TypeOf(time.Time{})
		if rv.Type().ConvertibleTo(timeType) {
			t := rv.Convert(timeType).Interface().(time.Time)
			return bindValue{kind: kindTime, timeVal: t}, nil
		}
	}
	return bindValue{}, util.NewErrorf("normalize", util.KindInvalidArg, "unsupported driver.Value type %T (%v): only int/uint/float/bool/string/[]byte/time.Time and driver.Valuer are accepted", v, v)
}

func bind(buf *bytes.Buffer, bv bindValue, sqtype uint16, fieldLen int, extInfo protocol.DescExtInfo,
	loc *time.Location, callbackFunc LoEncodeFunc) error {
	if bv.kind == kindNull {
		return writeNullValue(buf)
	}

	if sqtype == constants.SQLUNKNOWN {
		sqtype, extInfo = resolveDynamicType(bv.kind, extInfo)
	}
	usqtype := uint16(sqtype)

	switch sqtype {
	case constants.SQLSMINT, constants.SQLTINYINT:
		return bindSmInt(buf, bv, usqtype)
	case constants.SQLINT, constants.SQLSERIAL, constants.SQLMDINT:
		return bindInt(buf, bv, usqtype)
	case constants.SQLINT8, constants.SQLSERIAL8:
		return bindInt8(buf, bv, usqtype)
	case constants.SQLBIGINT, constants.SQLBIGSERIAL, constants.SQLBIGINTUNS:
		return bindBigInt(buf, bv, usqtype)
	case constants.SQLSMFLOAT:
		return bindFloat32(buf, bv, usqtype)
	case constants.SQLFLOAT:
		return bindFloat64(buf, bv, usqtype)
	case constants.SQLMONEY, constants.SQLDECIMAL:
		return bindDecimal(buf, bv, usqtype, fieldLen)
	case constants.SQLDATE:
		return bindDate(buf, bv, usqtype, loc)
	case constants.SQLDTIME, constants.SQLINTERVAL, constants.SQLTIMESTAMP:
		return bindDateTime(buf, bv, usqtype, loc)
	case constants.SQLCHAR, constants.SQLNCHAR,
		constants.SQLVCHAR, constants.SQLNVCHAR,
		constants.SQLVCHAR2, constants.SQLNVCHAR2:
		return bindString(buf, bv, usqtype)
	case constants.SQLTEXT, constants.SQLBYTES:
		return bindText(buf, usqtype)
	case constants.SQLUDTVAR, constants.SQLUDTFIXED:
		return bindUDT(buf, bv, extInfo, callbackFunc)
	case constants.SQLSENDRECV: // 自己虚拟 lo
		return bindSendRecv(buf, bv, extInfo)
	default:
		return util.NewErrorf("bind_input_field", util.KindInternal, "unsupported SQL type %d for field", sqtype)
	}
}

// 写入 NULL
func writeNullValue(buf *bytes.Buffer) error {
	transport.WriteUShort(buf, constants.SQLNULL)
	transport.WriteShort(buf, indicatorNull)
	transport.WriteShort(buf, zeroPrecision)
	return nil
}

func bindSmInt(buf *bytes.Buffer, bv bindValue, sqtype uint16) error {
	val, err := bv.toInt64()
	if err != nil {
		return util.WrapError("bind_smint", util.KindInvalidArg, "failed to convert value to integer(smint)", err)
	}
	transport.WriteUShort(buf, sqtype)
	transport.WriteShort(buf, indicatorNotNull)
	transport.WriteUShort(buf, smintPrecision)
	transport.WriteShort(buf, int16(val))
	return nil
}

func bindInt(buf *bytes.Buffer, bv bindValue, sqtype uint16) error {
	val, err := bv.toInt64()
	if err != nil {
		return util.WrapError("bind_int", util.KindInvalidArg, "failed to convert value to integer(int)", err)
	}
	transport.WriteUShort(buf, sqtype)
	transport.WriteShort(buf, indicatorNotNull)
	transport.WriteUShort(buf, intPrecision)
	transport.WriteInt(buf, int32(val))
	return nil
}

func bindInt8(buf *bytes.Buffer, bv bindValue, sqtype uint16) error {
	val, err := bv.toInt64()
	if err != nil {
		return util.WrapError("bind_bigint", util.KindInvalidArg, "failed to convert value to integer(int8)", err)
	}
	transport.WriteUShort(buf, sqtype)
	transport.WriteShort(buf, indicatorNotNull)
	transport.WriteUShort(buf, bigintPrecision)
	transport.WriteBytes(buf, typeconv.EncodeInt8(val))
	return nil
}

func bindBigInt(buf *bytes.Buffer, bv bindValue, sqtype uint16) error {
	val, err := bv.toInt64()
	if err != nil {
		return util.WrapError("bind_bigint", util.KindInvalidArg, "failed to convert value to integer(bigint)", err)
	}
	transport.WriteUShort(buf, sqtype)
	transport.WriteShort(buf, indicatorNotNull)
	transport.WriteUShort(buf, bigintPrecision)
	transport.WriteLong(buf, val)
	return nil
}

func bindFloat32(buf *bytes.Buffer, bv bindValue, sqtype uint16) error {
	val, err := bv.toFloat64()
	if err != nil {
		return util.WrapError("bind_float32", util.KindInvalidArg, "failed to convert value to float64(32)", err)
	}
	transport.WriteUShort(buf, sqtype)
	transport.WriteShort(buf, indicatorNotNull)
	transport.WriteUShort(buf, zeroPrecision)
	transport.WriteUInt(buf, math.Float32bits(float32(val)))
	return nil
}

func bindFloat64(buf *bytes.Buffer, bv bindValue, sqtype uint16) error {
	val, err := bv.toFloat64()
	if err != nil {
		return util.WrapError("bind_float64", util.KindInvalidArg, "failed to convert value to float64", err)
	}
	transport.WriteUShort(buf, sqtype)
	transport.WriteShort(buf, indicatorNotNull)
	transport.WriteUShort(buf, zeroPrecision)
	transport.WriteULong(buf, math.Float64bits(val))
	return nil
}

func bindDecimal(buf *bytes.Buffer, bv bindValue, sqtype uint16, fieldLen int) error {
	s := bv.toString()
	precision, scale := typeconv.DecodePrecisionCode(uint16(fieldLen))
	byLen, byData, err := typeconv.DecimalEncode(s)
	if err != nil {
		return util.WrapError("bind_decimal", util.KindInvalidArg,
			fmt.Sprintf("failed to encode decimal value %q (precision=%d, scale=%d)", s, precision, scale), err)
	}
	transport.WriteUShort(buf, sqtype)
	transport.WriteShort(buf, indicatorNotNull)
	transport.WriteUShort(buf, encodePrecisionField(precision, scale))
	transport.WriteShort(buf, byLen)
	transport.WriteBytes(buf, byData)
	return nil
}

func bindDate(buf *bytes.Buffer, bv bindValue, sqtype uint16, loc *time.Location) error {
	switch bv.kind {
	case kindTime:
		t := bv.timeVal.In(loc)
		transport.WriteUShort(buf, sqtype)
		transport.WriteShort(buf, indicatorNotNull)
		transport.WriteUShort(buf, datePrecision)
		transport.WriteInt(buf, typeconv.DateEncode(t))
		return nil
	case kindString:
		return bindString(buf, bv, constants.SQLCHAR)
	default:
		return util.NewErrorf("bind_date", util.KindInvalidArg, "unsupported date type %v", bv.kind)
	}
}

func bindDateTime(buf *bytes.Buffer, bv bindValue, sqtype uint16, loc *time.Location) error {
	switch bv.kind {
	case kindTime: // 时间类型 统一 全部按照 datetime5 处理 统一逻辑
		t := bv.timeVal.In(loc)
		byLen, byData, _ := typeconv.DTimeEncode(t)
		transport.WriteUShort(buf, sqtype)
		transport.WriteShort(buf, indicatorNotNull)
		transport.WriteUShort(buf, datetimePrecision)
		transport.WriteShort(buf, byLen)
		transport.WriteBytes(buf, byData)
		return nil
	case kindString:
		return bindString(buf, bv, constants.SQLCHAR)
	default:
		return util.NewErrorf("bind_date", util.KindInvalidArg, "unsupported date type %v", bv.kind)
	}
}

func bindString(buf *bytes.Buffer, bv bindValue, sqtype uint16) error {
	s := bv.toString()
	transport.WriteUShort(buf, sqtype)
	transport.WriteShort(buf, indicatorNotNull)
	transport.WriteUShort(buf, zeroPrecision)
	transport.WritePadLenBlkStr(buf, s)
	return nil
}

func bindText(buf *bytes.Buffer, sqtype uint16) error {
	transport.WriteUShort(buf, sqtype)
	transport.WriteShort(buf, indicatorNotNull)
	transport.WriteUShort(buf, zeroPrecision)
	transport.WriteBytes(buf, typeconv.EncodeText(&typeconv.TBlob{}))
	return nil
}

func bindUDT(buf *bytes.Buffer, bv bindValue, extInfo protocol.DescExtInfo, callbackFunc LoEncodeFunc) error {
	switch extInfo.ExtID {
	case constants.XID_LVARCHAR, constants.XID_JSON, constants.XID_BSON, constants.XID_CLOB2, constants.XID_RAW, constants.XID_VARBINARY:
		transport.WriteUShort(buf, constants.SQLLVARCHAR)
		transport.WritePadLenBlkStr(buf, extInfo.OwnerName)
		transport.WritePadLenBlkStr(buf, extInfo.ExtTypeName)
		transport.WriteShort(buf, indicatorNotNull)
		transport.WriteUShort(buf, zeroPrecision)
		s := bv.toString()
		transport.WritePad4LenBlkStr(buf, s)
		return nil
	case constants.XID_BOOLEAN:
		b, err := bv.toBool()
		if err != nil {
			return util.WrapError("bind_bool", util.KindInvalidArg, "failed to convert value to boolean", err)
		}
		transport.WriteUShort(buf, constants.SQLBOOL)
		transport.WritePadLenBlkStr(buf, extInfo.OwnerName)
		transport.WritePadLenBlkStr(buf, extInfo.ExtTypeName)
		transport.WriteShort(buf, indicatorNotNull)
		transport.WriteUShort(buf, zeroPrecision)
		transport.WriteInt(buf, constants.SIZBOOL) // length
		if b {
			transport.WriteByte(buf, 0x01)
		} else {
			transport.WriteByte(buf, 0x00)
		}
		transport.WriteByte(buf, 0x00)
		return nil
	case constants.XID_BLOB, constants.XID_CLOB:
		transport.WriteUShort(buf, constants.SQLSENDRECV)
		transport.WritePadLenBlkStr(buf, extInfo.OwnerName)
		transport.WritePadLenBlkStr(buf, extInfo.ExtTypeName)
		transport.WriteUShort(buf, indicatorNotNull)
		transport.WriteUShort(buf, zeroPrecision)
		if callbackFunc != nil { // 使用全局回调函数处理 BLOB/CLOB
			data, err := callbackFunc(bv.toString())
			if err != nil {
				return err
			}
			transport.WritePad4LenBlkStr(buf, string(data))
		} else {
			return util.NewErrorf("bind_blob", util.KindInvalidArg, "no blob handler set for BLOB/CLOB type")

		}
		return nil
	default:
		return util.NewErrorf("bind_udt_var", util.KindInvalidArg, "unsupported UDT type %v", extInfo.ExtID)
	}
}

func bindSendRecv(buf *bytes.Buffer, bv bindValue, extInfo protocol.DescExtInfo) error {
	switch extInfo.ExtID {
	case constants.XID_IFX_LO_SPEC, constants.XID_IFX_LO_STAT, constants.XID_BLOB, constants.XID_CLOB:
		extName := "ifx_lo_spec"
		switch extInfo.ExtID {
		case constants.XID_IFX_LO_STAT:
			extName = "ifx_lo_stat"
		case constants.XID_BLOB, constants.XID_CLOB:
			extName = "blob"
		}
		transport.WriteUShort(buf, constants.SQLSENDRECV)
		transport.WritePadLenBlkStr(buf, "")
		transport.WritePadLenBlkStr(buf, extName)
		transport.WriteShort(buf, indicatorNotNull)
		transport.WriteUShort(buf, zeroPrecision)
		s := bv.toString()
		transport.WritePad4LenBlkStr(buf, s)
		return nil
	default:
		return util.NewErrorf("bind_udt_var", util.KindInvalidArg, "unsupported UDT type %v", extInfo.ExtID)
	}
}

// ---------
// encodePrecisionField packs precision and scale into uint16.
// Example:
//
//	precision=10, scale=2 => 0x0A02
func encodePrecisionField(precision int, scale int) uint16 {
	return uint16(precision)<<8 | uint16(scale)
}

func resolveDynamicType(kind valueKind, extInfo protocol.DescExtInfo) (uint16, protocol.DescExtInfo) {
	switch kind {
	case kindInt:
		return constants.SQLBIGINT, extInfo
	case kindFloat:
		return constants.SQLFLOAT, extInfo
	case kindBool:
		return constants.SQLUDTVAR, protocol.DescExtInfo{
			ExtID:       constants.XID_BOOLEAN,
			OwnerName:   "gbasedbt",
			ExtTypeName: "boolean",
		}
	case kindTime:
		return constants.SQLDTIME, extInfo
	case kindBytes:
		return constants.SQLBYTES, extInfo
	default:
		return constants.SQLVCHAR, extInfo
	}
}

func (bv bindValue) toString() string {
	switch bv.kind {
	case kindString:
		return bv.strVal
	case kindBytes:
		return string(bv.bytesVal)
	case kindInt:
		return strconv.FormatInt(bv.intVal, 10)
	case kindFloat:
		return strconv.FormatFloat(bv.floatVal, 'f', -1, 64)
	case kindBool:
		return strconv.FormatBool(bv.boolVal)
	case kindTime:
		return bv.timeVal.Format(constants.LayoutDt5)
	default:
		return ""
	}
}

func (bv bindValue) toInt64() (int64, error) {
	switch bv.kind {
	case kindInt:
		return bv.intVal, nil
	case kindString:
		return strconv.ParseInt(bv.strVal, 10, 64)
	case kindBytes:
		return strconv.ParseInt(string(bv.bytesVal), 10, 64)
	default:
		return 0, fmt.Errorf("cannot convert %v to int64", bv.kind)
	}
}

func (bv bindValue) toFloat64() (float64, error) {
	switch bv.kind {
	case kindFloat:
		return bv.floatVal, nil
	case kindInt:
		return float64(bv.intVal), nil
	case kindString:
		return strconv.ParseFloat(bv.strVal, 64)
	case kindBytes:
		return strconv.ParseFloat(string(bv.bytesVal), 64)
	default:
		return 0, fmt.Errorf("cannot convert %v to float64", bv.kind)
	}
}

func (bv bindValue) toBool() (bool, error) {
	switch bv.kind {
	case kindBool:
		return bv.boolVal, nil
	case kindInt:
		return bv.intVal != 0, nil
	case kindString:
		return strconv.ParseBool(bv.strVal)
	case kindBytes:
		return strconv.ParseBool(string(bv.bytesVal))
	default:
		return false, fmt.Errorf("cannot convert %v to bool", bv.kind)
	}
}
