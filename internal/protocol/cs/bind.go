package cs

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"math"
	"reflect"
	"time"

	"github.com/maktub/go-gbase8s/internal"
	"github.com/maktub/go-gbase8s/internal/constants"
)

type bindMessage struct {
	sqType constants.ProtocolType
	shCnt  uint16
	args   []any
}

func NewBindMsg(args []any) *bindMessage {
	return &bindMessage{
		sqType: constants.SQ_BIND,
		shCnt:  uint16(len(args)),
		args:   args,
	}
}

func (b *bindMessage) EncodeMsg() []byte {
	if len(b.args) == 0 {
		return nil
	}
	var buf bytes.Buffer
	internal.WriteUShort(&buf, uint16(b.sqType))
	internal.WriteUShort(&buf, uint16(b.shCnt))
	if b.shCnt > 0 {
		b.printvalues(&buf)
	}
	return buf.Bytes()
}

// printvalues
func (b *bindMessage) printvalues(buf *bytes.Buffer) error {
	for i := 0; i < int(b.shCnt); i++ {
		value := b.args[i]
		v := reflect.ValueOf(value)
		if !v.IsValid() {
			return fmt.Errorf("invalid value")
		}

		switch v.Kind() {
		// === Integer types ===
		case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
			val := v.Int()
			internal.WriteUShort(buf, constants.SQLBIGINT)
			// uscapable todo 复杂类型若干字段
			internal.WriteUShort(buf, uint16(0)) // indicator
			//internal.WriteUShort(buf, uint16(0)) // precision
			internal.WriteUShort(buf, 0x1300) //  precision 19 digits
			internal.WriteLong(buf, val)
		case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
			val := v.Uint()
			internal.WriteUShort(buf, constants.SQLBIGINT)
			// uscapable todo 复杂类型若干字段
			internal.WriteUShort(buf, uint16(0)) // indicator
			internal.WriteUShort(buf, 0x1300)    // precision 19 digits
			internal.WriteLong(buf, int64(val))

		// === Float ===
		case reflect.Float32:
			f := float32(v.Float())
			internal.WriteUShort(buf, constants.SQLSMFLOAT)
			// uscapable todo 复杂类型若干字段
			internal.WriteUShort(buf, uint16(0)) // indicator
			internal.WriteUShort(buf, 0x1000)    //  precision arbitrary
			bits := math.Float32bits(f)
			if err := binary.Write(buf, binary.BigEndian, bits); err != nil {
				return err
			}
		case reflect.Float64:
			f := v.Float()
			internal.WriteUShort(buf, constants.SQLFLOAT)
			// uscapable todo 复杂类型若干字段
			internal.WriteUShort(buf, uint16(0)) // indicator
			internal.WriteUShort(buf, 0x1400)    // precision arbitrary
			bits := math.Float64bits(f)
			if err := binary.Write(buf, binary.BigEndian, bits); err != nil {
				return err
			}

		// === Boolean ===
		case reflect.Bool:
			bv := v.Bool()
			internal.WriteUShort(buf, constants.SQLBOOL)
			// uscapable todo 复杂类型若干字段此处要补充  记得要补充
			internal.WriteUShort(buf, uint16(0)) // indicator
			internal.WriteUShort(buf, uint16(0)) //  precision

			var boolByte string
			if bv {
				boolByte = "1"
			} else {
				boolByte = "0"
			}
			internal.WritePad4LenBlkStr(buf, boolByte) // todo

		// === time.Time ===
		case reflect.Struct:
			if t, ok := value.(time.Time); ok {
				internal.WriteUShort(buf, constants.SQLDATE)
				// uscapable todo 复杂类型若干字段
				internal.WriteUShort(buf, uint16(0)) // todo indicator todo
				internal.WriteUShort(buf, uint16(0)) //  precision
				internal.WriteLong(buf, t.Unix())    //todo
				//binary.BigEndian.PutUint64(buf, math.Float64bits(f)) todo
			} else {
				// 其它 struct 按字符串处理
				str := fmt.Sprintf("%v", value)
				internal.WriteUShort(buf, constants.SQLCHAR)
				internal.WriteUShort(buf, 0)
				internal.WriteUShort(buf, 0)
				internal.WritePadLenBlkStr(buf, str)
			}
		// === String ===
		case reflect.String:
			str := v.String()
			internal.WriteUShort(buf, constants.SQLCHAR)
			// uscapable todo 复杂类型若干字段
			internal.WriteUShort(buf, uint16(0)) //  indicator
			internal.WriteUShort(buf, uint16(0)) //  precision
			internal.WritePadLenBlkStr(buf, str)
		default:
			str := fmt.Sprintf("%v", value)
			internal.WriteUShort(buf, constants.SQLCHAR)
			internal.WriteUShort(buf, uint16(0)) //  indicator
			internal.WriteUShort(buf, uint16(0)) //  precision
			internal.WritePadLenBlkStr(buf, str)
		}
	}
	return nil
}
