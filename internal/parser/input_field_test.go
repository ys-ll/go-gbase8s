// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package parser

import (
	"bytes"
	"database/sql/driver"
	"errors"
	"math"
	"testing"
	"time"

	"gitee.com/GBase8s/go-gbase8s/internal/constants"
	"gitee.com/GBase8s/go-gbase8s/internal/protocol"
)

type mockValuer struct {
	v   driver.Value
	err error
}

func (m mockValuer) Value() (driver.Value, error) {
	return m.v, m.err
}

func TestInputField(t *testing.T) {
	tests := []struct {
		name      string
		value     any
		field     protocol.IdescField
		interFunc LoWorkFunc
		wantErr   bool
	}{
		{
			name:  "sql int",
			value: int64(123),
			field: protocol.IdescField{
				SqlType: uint16(constants.SQLINT),
			},
		},
		{
			name:  "sql varchar",
			value: "hello",
			field: protocol.IdescField{
				SqlType: uint16(constants.SQLVCHAR),
			},
		},
		{
			name:  "sql blob with callback",
			value: "blob_data",
			field: protocol.IdescField{
				SqlType: uint16(constants.SQLBLOB),
			},
			interFunc: func(s string) ([]byte, error) {
				return []byte("blob:" + s), nil
			},
		},
		{
			name:  "sql blob no callback",
			value: "blob_data",
			field: protocol.IdescField{
				SqlType: uint16(constants.SQLBLOB),
			},
			wantErr: true,
		},
		{
			name:  "sql date",
			value: time.Now(),
			field: protocol.IdescField{
				SqlType: uint16(constants.SQLDATE),
				Length:  10,
			},
		},
		{
			name:  "sql datetime",
			value: time.Now(),
			field: protocol.IdescField{
				SqlType: uint16(constants.SQLDTIME),
				Length:  26,
			},
		},
		{
			name:  "sql decimal large float auto convert",
			value: 1e40,
			field: protocol.IdescField{
				SqlType: uint16(constants.SQLDECIMAL),
			},
		},
		{
			name:  "sql unknown auto infer",
			value: true,
			field: protocol.IdescField{
				SqlType: uint16(constants.SQLUNKNOWN),
			},
		},
		// {
		// 	name:  "unsupported type",
		// 	value: "x",
		// 	field: protocol.IdescField{
		// 		SqlType: 9999,
		// 	},
		// 	wantErr: true,
		// },
		{
			name:  "nil value",
			value: nil,
			field: protocol.IdescField{
				SqlType: uint16(constants.SQLINT),
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			buf := bytes.NewBuffer(nil)

			err := InputField(buf, tt.value, tt.field, tt.interFunc)

			if tt.wantErr {
				if err == nil {
					t.Fatalf("rrt expected error")
				}
				return
			}

			if err != nil {
				t.Fatalf("gf unexpected err: %v", err)
			}

			if buf.Len() == 0 {
				t.Fatalf("xc buffer should not empty")
			}
		})
	}
}

func TestNormalize(t *testing.T) {
	now := time.Now()

	type custom struct {
		Name string
	}

	var nilTime *time.Time

	tests := []struct {
		name string
		in   any
		kind UnifiedType
	}{
		{
			name: "nil",
			in:   nil,
			kind: UNull,
		},
		{
			name: "int",
			in:   int64(1),
			kind: UInt64,
		},
		{
			name: "uint",
			in:   uint64(1),
			kind: UInt64,
		},
		{
			name: "float",
			in:   1.23,
			kind: UFloat64,
		},
		{
			name: "bool",
			in:   true,
			kind: UBool,
		},
		{
			name: "string",
			in:   "abc",
			kind: UString,
		},
		{
			name: "bytes",
			in:   []byte("abc"),
			kind: UBytes,
		},
		{
			name: "time",
			in:   now,
			kind: UTime,
		},
		{
			name: "time ptr",
			in:   &now,
			kind: UTime,
		},
		{
			name: "nil time ptr",
			in:   nilTime,
			kind: UNull,
		},
		{
			name: "valuer ok",
			in: mockValuer{
				v: "abc",
			},
			kind: UString,
		},
		{
			name: "valuer err",
			in: mockValuer{
				err: errors.New("x"),
			},
			kind: UNull,
		},
		{
			name: "struct fallback",
			in:   custom{Name: "x"},
			kind: UString,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := normalize(tt.in)

			if got.Kind != tt.kind {
				t.Fatalf("kind mismatch want=%v got=%v", tt.kind, got.Kind)
			}
		})
	}
}

func TestBind(t *testing.T) {
	now := time.Now()

	tests := []struct {
		name      string
		uv        UValue
		sqtype    int
		dLength   int
		extName   string
		interFunc LoWorkFunc
		wantErr   bool
	}{
		{
			name:   "null",
			uv:     UValue{Kind: UNull},
			sqtype: constants.SQLINT,
		},
		{
			name:   "smint",
			uv:     UValue{Kind: UInt64, I64: 1},
			sqtype: constants.SQLSMINT,
		},
		{
			name:   "int",
			uv:     UValue{Kind: UInt64, I64: 1},
			sqtype: constants.SQLINT,
		},
		{
			name:   "int8",
			uv:     UValue{Kind: UInt64, I64: 1},
			sqtype: constants.SQLINT8,
		},
		{
			name:   "bigint",
			uv:     UValue{Kind: UInt64, I64: 1},
			sqtype: constants.SQLBIGINT,
		},
		{
			name:   "float32",
			uv:     UValue{Kind: UFloat64, F64: 1.2},
			sqtype: constants.SQLSMFLOAT,
		},
		{
			name:   "float64",
			uv:     UValue{Kind: UFloat64, F64: 1.2},
			sqtype: constants.SQLFLOAT,
		},
		{
			name:   "decimal",
			uv:     UValue{Kind: UString, S: "123.45"},
			sqtype: constants.SQLDECIMAL,
		},
		{
			name:   "bool",
			uv:     UValue{Kind: UBool, Bool: true},
			sqtype: constants.SQLBOOL,
		},
		{
			name:   "date",
			uv:     UValue{Kind: UTime, Time: now},
			sqtype: constants.SQLDATE,
		},
		{
			name:   "datetime",
			uv:     UValue{Kind: UTime, Time: now},
			sqtype: constants.SQLDTIME,
		},
		{
			name:   "string",
			uv:     UValue{Kind: UString, S: "abc"},
			sqtype: constants.SQLVCHAR,
		},
		{
			name:   "text",
			uv:     UValue{Kind: UString, S: "abc"},
			sqtype: constants.SQLTEXT,
		},
		{
			name:   "bytes",
			uv:     UValue{Kind: UString, S: "abc"},
			sqtype: constants.SQLBYTES,
		},
		{
			name:   "lvarchar",
			uv:     UValue{Kind: UString, S: "abc"},
			sqtype: constants.SQLLVARCHAR,
		},
		{
			name:   "udt fixed",
			uv:     UValue{Kind: UString, S: "abc"},
			sqtype: constants.SQLUDTFIXED,
		},
		{
			name:   "udt var",
			uv:     UValue{Kind: UString, S: "abc"},
			sqtype: constants.SQLUDTVAR,
		},
		{
			name:   "blob callback",
			uv:     UValue{Kind: UString, S: "abc"},
			sqtype: constants.SQLBLOB,
			interFunc: func(s string) ([]byte, error) {
				return []byte(s), nil
			},
		},
		{
			name:    "blob no callback",
			uv:      UValue{Kind: UString, S: "abc"},
			sqtype:  constants.SQLBLOB,
			wantErr: true,
		},
		{
			name:    "unsupported",
			uv:      UValue{Kind: UString, S: "abc"},
			sqtype:  9999,
			wantErr: true,
		},
		{
			name:   "bad date",
			uv:     UValue{Kind: UString, S: "bad-date"},
			sqtype: constants.SQLDATE,
		},
		{
			name:   "sqlunknown infer int",
			uv:     UValue{Kind: UInt64, I64: 1},
			sqtype: constants.SQLUNKNOWN,
		},
		{
			name:   "sqlunknown infer float",
			uv:     UValue{Kind: UFloat64, F64: 1.2},
			sqtype: constants.SQLUNKNOWN,
		},
		{
			name:   "sqlunknown infer bool",
			uv:     UValue{Kind: UBool, Bool: true},
			sqtype: constants.SQLUNKNOWN,
		},
		{
			name:   "sqlunknown infer time",
			uv:     UValue{Kind: UTime, Time: now},
			sqtype: constants.SQLUNKNOWN,
		},
		{
			name:   "sqlunknown infer bytes",
			uv:     UValue{Kind: UBytes, B: []byte("x")},
			sqtype: constants.SQLUNKNOWN,
		},
		{
			name:   "sqlunknown infer string",
			uv:     UValue{Kind: UString, S: "x"},
			sqtype: constants.SQLUNKNOWN,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			buf := bytes.NewBuffer(nil)

			err := bind(
				buf,
				tt.uv,
				tt.sqtype,
				tt.dLength,
				tt.extName,
				tt.interFunc,
			)

			if tt.wantErr {
				if err == nil {
					t.Fatalf("lll expected error")
				}
				return
			}

			if err != nil {
				t.Fatalf("xf unexpected err: %v", err)
			}

			if buf.Len() == 0 {
				t.Fatalf("uv buffer should not empty")
			}
		})
	}
}

func TestWriteNullValue(t *testing.T) {
	buf := bytes.NewBuffer(nil)

	err := writeNullValue(buf)
	if err != nil {
		t.Fatalf("plkx unexpected err: %v", err)
	}

	if buf.Len() == 0 {
		t.Fatalf("pou buffer should not empty")
	}
}

func TestBindSmInt(t *testing.T) {
	buf := bytes.NewBuffer(nil)

	err := bindSmInt(buf, UValue{
		Kind: UInt64,
		I64:  12,
	})
	if err != nil {
		t.Fatalf("vvb unexpected err: %v", err)
	}

	err = bindSmInt(buf, UValue{
		Kind: UString,
		S:    "bad",
	})
	if err == nil {
		t.Fatalf("yyu expected error")
	}
}

func TestBindInt(t *testing.T) {
	buf := bytes.NewBuffer(nil)

	err := bindInt(buf, UValue{
		Kind: UInt64,
		I64:  12,
	})
	if err != nil {
		t.Fatalf("dsx unexpected err: %v", err)
	}

	err = bindInt(buf, UValue{
		Kind: UString,
		S:    "bad",
	})
	if err == nil {
		t.Fatalf("trr expected error")
	}
}

func TestBindInt8(t *testing.T) {
	buf := bytes.NewBuffer(nil)

	err := bindInt8(buf, UValue{
		Kind: UInt64,
		I64:  12,
	})
	if err != nil {
		t.Fatalf("sxx unexpected err: %v", err)
	}

	err = bindInt8(buf, UValue{
		Kind: UString,
		S:    "bad",
	})
	if err == nil {
		t.Fatalf("ddd expected error")
	}
}

func TestBindBigInt(t *testing.T) {
	buf := bytes.NewBuffer(nil)

	err := bindBigInt(buf, UValue{
		Kind: UInt64,
		I64:  12,
	})
	if err != nil {
		t.Fatalf("wer unexpected err: %v", err)
	}

	err = bindBigInt(buf, UValue{
		Kind: UString,
		S:    "bad",
	})
	if err == nil {
		t.Fatalf("hht expected error")
	}
}

func TestBindFloat32(t *testing.T) {
	buf := bytes.NewBuffer(nil)

	err := bindFloat32(buf, UValue{
		Kind: UFloat64,
		F64:  1.2,
	})
	if err != nil {
		t.Fatalf("qqa unexpected err: %v", err)
	}

	err = bindFloat32(buf, UValue{
		Kind: UString,
		S:    "bad",
	})
	if err == nil {
		t.Fatalf("mmn expected error")
	}
}

func TestBindFloat64(t *testing.T) {
	buf := bytes.NewBuffer(nil)

	err := bindFloat64(buf, UValue{
		Kind: UFloat64,
		F64:  1.2,
	})
	if err != nil {
		t.Fatalf("zsd unexpected err: %v", err)
	}

	err = bindFloat64(buf, UValue{
		Kind: UString,
		S:    "bad",
	})
	if err == nil {
		t.Fatalf("ikk expected error")
	}
}

func TestBindDecimal(t *testing.T) {
	buf := bytes.NewBuffer(nil)

	err := bindDecimal(buf, UValue{
		Kind: UString,
		S:    "123.456",
	})
	if err != nil {
		t.Fatalf("ggr unexpected err: %v", err)
	}
}

func TestBindBool(t *testing.T) {
	buf := bytes.NewBuffer(nil)

	err := bindBool(buf, UValue{
		Kind: UBool,
		Bool: true,
	})
	if err != nil {
		t.Fatalf("zu unexpected err: %v", err)
	}

	err = bindBool(buf, UValue{
		Kind: UString,
		S:    "bad",
	})
	if err == nil {
		t.Fatalf("yyi expected error")
	}
}

func TestBindString(t *testing.T) {
	buf := bytes.NewBuffer(nil)

	err := bindString(buf, UValue{
		Kind: UString,
		S:    "abc",
	})
	if err != nil {
		t.Fatalf("pl unexpected err: %v", err)
	}
}

func TestBindLString(t *testing.T) {
	buf := bytes.NewBuffer(nil)

	err := bindLString(buf, UValue{
		Kind: UString,
		S:    "abc",
	})
	if err != nil {
		t.Fatalf("zx unexpected err: %v", err)
	}
}

func TestBindTextOrBytes(t *testing.T) {
	buf := bytes.NewBuffer(nil)

	err := bindTextOrBytes(buf)
	if err != nil {
		t.Fatalf("oi unexpected err: %v", err)
	}
}

func TestBindUdt(t *testing.T) {
	buf := bytes.NewBuffer(nil)

	err := bindUdt(buf, UValue{
		Kind: UString,
		S:    "abc",
	})
	if err != nil {
		t.Fatalf("iio unexpected err: %v", err)
	}
}

func TestBindBlobOrClob(t *testing.T) {
	tests := []struct {
		name     string
		callback LoWorkFunc
		wantErr  bool
	}{
		{
			name: "success",
			callback: func(s string) ([]byte, error) {
				return []byte("ok"), nil
			},
		},
		{
			name: "callback error",
			callback: func(s string) ([]byte, error) {
				return nil, errors.New("x")
			},
			wantErr: true,
		},
		{
			name:    "nil callback",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			buf := bytes.NewBuffer(nil)

			err := bindBlobOrClob(
				buf,
				UValue{
					Kind: UString,
					S:    "abc",
				},
				tt.callback,
			)

			if tt.wantErr {
				if err == nil {
					t.Fatalf("lfg expected err")
				}
				return
			}

			if err != nil {
				t.Fatalf("xdf unexpected err: %v", err)
			}
		})
	}
}

func TestBindDate(t *testing.T) {
	buf := bytes.NewBuffer(nil)

	err := bindDate(buf, time.Now())
	if err != nil {
		t.Fatalf("pof unexpected err: %v", err)
	}
}

func TestBindDateTime(t *testing.T) {
	buf := bytes.NewBuffer(nil)

	err := bindDateTime(buf, time.Now())
	if err != nil {
		t.Fatalf("xgh unexpected err: %v", err)
	}
}

func TestEncodeDateTime(t *testing.T) {
	data, byLen := encodeDateTime(time.Now())

	if len(data) == 0 {
		t.Fatalf("empty data")
	}

	if byLen <= 0 {
		t.Fatalf("invalid len")
	}
}

func TestPreMake(t *testing.T) {
	got := preMake(1, 2)

	if got != 258 {
		t.Fatalf("unexpected result: %v", got)
	}
}

func TestUValueToString(t *testing.T) {
	now := time.Now()

	tests := []struct {
		name string
		uv   UValue
	}{
		{
			name: "string",
			uv: UValue{
				Kind: UString,
				S:    "abc",
			},
		},
		{
			name: "bytes",
			uv: UValue{
				Kind: UBytes,
				B:    []byte("abc"),
			},
		},
		{
			name: "int",
			uv: UValue{
				Kind: UInt64,
				I64:  1,
			},
		},
		{
			name: "float",
			uv: UValue{
				Kind: UFloat64,
				F64:  1.2,
			},
		},
		{
			name: "bool",
			uv: UValue{
				Kind: UBool,
				Bool: true,
			},
		},
		{
			name: "time",
			uv: UValue{
				Kind: UTime,
				Time: now,
			},
		},
		{
			name: "default",
			uv: UValue{
				Kind: UNull,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := tt.uv.toString()

			if s == "" && tt.uv.Kind != UString {
				t.Fatalf("empty string")
			}
		})
	}
}

func TestUValueToInt64(t *testing.T) {
	tests := []struct {
		name    string
		uv      UValue
		wantErr bool
	}{
		{
			name: "int",
			uv: UValue{
				Kind: UInt64,
				I64:  1,
			},
		},
		{
			name: "string",
			uv: UValue{
				Kind: UString,
				S:    "1",
			},
		},
		{
			name: "bad",
			uv: UValue{
				Kind: UString,
				S:    "bad",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := tt.uv.toInt64()

			if tt.wantErr {
				if err == nil {
					t.Fatalf("dfg expected err")
				}
				return
			}

			if err != nil {
				t.Fatalf("p09 unexpected err: %v", err)
			}
		})
	}
}

func TestUValueToFloat64(t *testing.T) {
	tests := []struct {
		name    string
		uv      UValue
		wantErr bool
	}{
		{
			name: "float",
			uv: UValue{
				Kind: UFloat64,
				F64:  1.2,
			},
		},
		{
			name: "int",
			uv: UValue{
				Kind: UInt64,
				I64:  1,
			},
		},
		{
			name: "string",
			uv: UValue{
				Kind: UString,
				S:    "1.2",
			},
		},
		{
			name: "bad",
			uv: UValue{
				Kind: UString,
				S:    "bad",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := tt.uv.toFloat64()

			if tt.wantErr {
				if err == nil {
					t.Fatalf("por expected err")
				}
				return
			}

			if err != nil {
				t.Fatalf("fgh unexpected err: %v", err)
			}
		})
	}
}

func TestUValueToBool(t *testing.T) {
	tests := []struct {
		name    string
		uv      UValue
		wantErr bool
	}{
		{
			name: "bool",
			uv: UValue{
				Kind: UBool,
				Bool: true,
			},
		},
		{
			name: "string",
			uv: UValue{
				Kind: UString,
				S:    "true",
			},
		},
		{
			name: "int",
			uv: UValue{
				Kind: UInt64,
				I64:  1,
			},
		},
		{
			name: "bad",
			uv: UValue{
				Kind: UString,
				S:    "bad",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := tt.uv.toBool()

			if tt.wantErr {
				if err == nil {
					t.Fatalf("lkk expected err")
				}
				return
			}

			if err != nil {
				t.Fatalf("fgg unexpected err: %v", err)
			}
		})
	}
}

func TestUValueToDate(t *testing.T) {
	now := time.Now()

	tests := []struct {
		name  string
		uv    UValue
		valid bool
	}{
		{
			name: "time",
			uv: UValue{
				Kind: UTime,
				Time: now,
			},
			valid: true,
		},
		// {
		// 	name: "string",
		// 	uv: UValue{
		// 		Kind: UString,
		// 		S:    "2026-01-01 12:13:14.12345",
		// 	},
		// 	valid: true,
		// },
		{
			name: "unix",
			uv: UValue{
				Kind: UInt64,
				I64:  1,
			},
			valid: true,
		},
		{
			name: "bad",
			uv: UValue{
				Kind: UString,
				S:    "bad",
			},
			valid: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, ok := tt.uv.toDate(26)
			if ok != tt.valid {
				t.Fatalf("unexpected valid")
			}
		})
	}
}

func TestMathBoundary(t *testing.T) {
	if math.Abs(1e40) < 1e32 {
		t.Fatalf("unexpected")
	}
}

func TestUValueToInt64DefaultBranch(t *testing.T) {
	tests := []struct {
		name    string
		uv      UValue
		wantErr bool
	}{
		{
			name: "default bool true",
			uv: UValue{
				Kind: UBool,
				Bool: true,
			},
			wantErr: true,
		},
		{
			name: "default byyte",
			uv: UValue{
				Kind: UBytes,
				B:    []byte("123"),
			},
		},
		{
			name: "default nil",
			uv: UValue{
				Kind: UNull,
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := tt.uv.toInt64()

			if tt.wantErr {
				if err == nil {
					t.Fatalf("gfs expected err")
				}
				return
			}

			if err != nil {
				t.Fatalf("uvb unexpected err: %v", err)
			}
		})
	}
}

func TestUValueToFloat64DefaultBranch(t *testing.T) {
	tests := []struct {
		name    string
		uv      UValue
		wantErr bool
	}{
		{
			name: "default bool",
			uv: UValue{
				Kind: UBool,
				Bool: true,
			},
			wantErr: true,
		},
		{
			name: "default bytess",
			uv: UValue{
				Kind: UBytes,
				B:    []byte("1.23"),
			},
		},
		{
			name: "default nul",
			uv: UValue{
				Kind: UNull,
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := tt.uv.toFloat64()

			if tt.wantErr {
				if err == nil {
					t.Fatalf("qaz expected err")
				}
				return
			}

			if err != nil {
				t.Fatalf("fde unexpected err: %v", err)
			}
		})
	}
}

func TestUValueToBoolDefaultBranch(t *testing.T) {
	tests := []struct {
		name    string
		uv      UValue
		wantErr bool
	}{
		{
			name: "default bytes true",
			uv: UValue{
				Kind: UBytes,
				B:    []byte("true"),
			},
		},
		{
			name: "default bytes false",
			uv: UValue{
				Kind: UBytes,
				B:    []byte("false"),
			},
		},
		{
			name: "default null",
			uv: UValue{
				Kind: UNull,
			},
			wantErr: true,
		},
		{
			name: "default invalid",
			uv: UValue{
				Kind: UBytes,
				B:    []byte("xxx"),
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := tt.uv.toBool()

			if tt.wantErr {
				if err == nil {
					t.Fatalf("ffd expected err")
				}
				return
			}

			if err != nil {
				t.Fatalf("xse unexpected err: %v", err)
			}
		})
	}
}

func TestUValueToDateDefaultBranch(t *testing.T) {
	tests := []struct {
		name  string
		uv    UValue
		valid bool
	}{
		{
			name: "default bool",
			uv: UValue{
				Kind: UBool,
				Bool: true,
			},
			valid: false,
		},
		{
			name: "default byte",
			uv: UValue{
				Kind: UBytes,
				B:    []byte("2026-01-01"),
			},
			valid: false,
		},
		{
			name: "bad datetime format",
			uv: UValue{
				Kind: UString,
				S:    "2026xxxx",
			},
			valid: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, ok := tt.uv.toDate(26)

			if ok != tt.valid {
				t.Fatalf("unexpected valid state")
			}
		})
	}
}
