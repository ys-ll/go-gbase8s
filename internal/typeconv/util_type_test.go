// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package typeconv

import (
	"reflect"
	"testing"
	"time"

	"gitee.com/GBase8s/go-gbase8s/internal/constants"
)

// TestMaskNoNull 覆盖：裸类型码原样返回、叠加 SQLNONULL 标志位后能被正确剥离。
func TestMaskNoNull(t *testing.T) {
	t.Run("bare base type is unchanged", func(t *testing.T) {
		if got := MaskNoNull(constants.SQLCHAR); got != constants.SQLCHAR {
			t.Errorf("MaskNoNull(SQLCHAR) = %d, want %d", got, constants.SQLCHAR)
		}
	})

	// 假设：SQLNONULL 标志位包含在 SQLTYPEMASK 需要剥离的范围内，
	// 这是根据函数名 MaskNoNull 及其在 DescribeType 里 "t & SQLNONULL" 的用法推断的，
	// 未直接核对 constants 包里的数值定义，建议你确认后再信任这条用例。
	t.Run("SQLNONULL flag is stripped", func(t *testing.T) {
		flagged := constants.SQLCHAR | constants.SQLNONULL
		if got := MaskNoNull(flagged); got != constants.SQLCHAR {
			t.Errorf("MaskNoNull(SQLCHAR|SQLNONULL) = %d, want %d", got, constants.SQLCHAR)
		}
	})
}

// TestIsUDTType 覆盖：UDTVAR/UDTFIXED 判定为 true，普通类型判定为 false。
func TestIsUDTType(t *testing.T) {
	cases := []struct {
		name string
		in   uint16
		want bool
	}{
		{"SQLUDTVAR is UDT", constants.SQLUDTVAR, true},
		{"SQLUDTFIXED is UDT", constants.SQLUDTFIXED, true},
		{"SQLCHAR is not UDT", constants.SQLCHAR, false},
		{"SQLINT is not UDT", constants.SQLINT, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := IsUDTType(c.in); got != c.want {
				t.Errorf("IsUDTType(%d) = %v, want %v", c.in, got, c.want)
			}
		})
	}
}

// TestISSQLTYPE 覆盖：下界（SQLCHAR 本身应有效）、明显越界的超大值。
// 未对上界 SQLMAXTYPES 做精确边界测试，因为不掌握其具体数值，
// 只验证一个远超合理协议类型码范围的数字必然判定为 false。
func TestISSQLTYPE(t *testing.T) {
	t.Run("SQLCHAR (documented lower bound) is valid", func(t *testing.T) {
		if !ISSQLTYPE(constants.SQLCHAR) {
			t.Errorf("ISSQLTYPE(SQLCHAR) = false, want true")
		}
	})

	t.Run("absurdly large value is out of range", func(t *testing.T) {
		if ISSQLTYPE(65000) {
			t.Errorf("ISSQLTYPE(65000) = true, want false")
		}
	})
}

// TestIsSimpleType 覆盖：普通标量类型判定为 simple，
// 需要携带 extname/exttype 的扩展类型（LVARCHAR）判定为 not simple，
// 以及 SQLDISTINCT 标志位能让原本 simple 的类型被强制判为 not simple。
//
// "SQLLVARCHAR 是 not-simple 类型" 这一断言并非凭空猜测，
// 而是参照你此前贴出的 bind() 实现里的实际用法：
//
//	if !typeconv.IsSimpleType(sqtype) { // 特殊类型的 extname exttype 统一处理
//
// LVARCHAR/UDT 系列在编码时确实会走 extname 分支，因此这里假定其判定为 false 是安全的。
func TestIsSimpleType(t *testing.T) {
	t.Run("SQLINT is simple", func(t *testing.T) {
		if !IsSimpleType(constants.SQLINT) {
			t.Errorf("IsSimpleType(SQLINT) = false, want true")
		}
	})

	t.Run("SQLBIGINT is simple (explicit case in source)", func(t *testing.T) {
		if !IsSimpleType(constants.SQLBIGINT) {
			t.Errorf("IsSimpleType(SQLBIGINT) = false, want true")
		}
	})

	t.Run("SQLLVARCHAR is not simple", func(t *testing.T) {
		if IsSimpleType(constants.SQLLVARCHAR) {
			t.Errorf("IsSimpleType(SQLLVARCHAR) = true, want false")
		}
	})

	t.Run("SQLDISTINCT flag forces not-simple even for otherwise-simple base type", func(t *testing.T) {
		distinctInt := constants.SQLINT | constants.SQLDISTINCT
		if IsSimpleType(uint16(distinctInt)) {
			t.Errorf("IsSimpleType(SQLINT|SQLDISTINCT) = true, want false")
		}
	})
}

// TestDescribeType 覆盖：已知类型名称查表、未收录类型的 UNKNOWN 兜底格式、
// nullable 标志位的正确解析。
func TestDescribeType(t *testing.T) {
	t.Run("known type returns mapped name, nullable by default", func(t *testing.T) {
		name, nullable := DescribeType(constants.SQLCHAR)
		if name != "CHAR" {
			t.Errorf("DescribeType(SQLCHAR) name = %q, want %q", name, "CHAR")
		}
		if !nullable {
			t.Errorf("DescribeType(SQLCHAR) nullable = false, want true (no SQLNONULL bit set)")
		}
	})

	t.Run("SQLNONULL flag flips nullable to false", func(t *testing.T) {
		_, nullable := DescribeType(constants.SQLCHAR | constants.SQLNONULL)
		if nullable {
			t.Errorf("DescribeType(SQLCHAR|SQLNONULL) nullable = true, want false")
		}
	})

}

// TestFormatTypeNullable 覆盖：拼接格式是否为 "TYPE, NULLABLE/NOTNULL"。
func TestFormatTypeNullable(t *testing.T) {
	t.Run("nullable type", func(t *testing.T) {
		got := FormatTypeNullable(constants.SQLCHAR)
		want := "CHAR, NULLABLE"
		if got != want {
			t.Errorf("FormatTypeNullable(SQLCHAR) = %q, want %q", got, want)
		}
	})

	t.Run("not-null type", func(t *testing.T) {
		got := FormatTypeNullable(constants.SQLCHAR | constants.SQLNONULL)
		want := "CHAR, NOTNULL"
		if got != want {
			t.Errorf("FormatTypeNullable(SQLCHAR|SQLNONULL) = %q, want %q", got, want)
		}
	})
}

// TestResolveScanType 覆盖：字符串族、整数族、浮点族、bool、bytes、以及
// SQLDATE/SQLDTIME 在 parseTime 开关下的两种行为。
//
// 注意：本测试按当前源码字面行为编写，包括已知的疑点——
// SQLDECIMAL/SQLMONEY 目前声明为 string 类型，这与 ParseField 实际解析出的
// []byte 类型是否一致，此前已经讨论过需要你确认，这里仅做"现状快照"式验证，
// 不代表这个现状本身是正确的设计。
func TestResolveScanType(t *testing.T) {
	strType := reflect.TypeOf("")
	int64Type := reflect.TypeOf(int64(0))
	float64Type := reflect.TypeOf(float64(0))
	boolType := reflect.TypeOf(false)
	bytesType := reflect.TypeOf([]byte{})
	timeType := reflect.TypeOf(time.Time{})

	cases := []struct {
		name      string
		sqlType   uint16
		parseTime bool
		want      reflect.Type
	}{
		{"SQLCHAR -> string", constants.SQLCHAR, false, strType},
		{"SQLVCHAR -> string", constants.SQLVCHAR, false, strType},
		{"SQLLVARCHAR -> string", constants.SQLLVARCHAR, false, strType},
		{"SQLTEXT -> string", constants.SQLTEXT, false, strType},
		{"SQLINT -> int64", constants.SQLINT, false, int64Type},
		{"SQLBIGSERIAL -> int64", constants.SQLBIGSERIAL, false, int64Type},
		{"SQLFLOAT -> float64", constants.SQLFLOAT, false, float64Type},
		{"SQLDECIMAL -> string (current behavior, see doc comment)", constants.SQLDECIMAL, false, strType},
		{"SQLBOOL -> bool", constants.SQLBOOL, false, boolType},
		{"SQLBYTES -> []byte", constants.SQLBYTES, false, bytesType},
		{"SQLINTERVAL -> string", constants.SQLINTERVAL, false, strType},
		{"unrecognized type falls back to []byte", 65000, false, bytesType},
		{"SQLDATE without parseTime -> string", constants.SQLDATE, false, strType},
		{"SQLDATE with parseTime -> time.Time", constants.SQLDATE, true, timeType},
		{"SQLDTIME without parseTime -> string", constants.SQLDTIME, false, strType},
		{"SQLDTIME with parseTime -> time.Time", constants.SQLDTIME, true, timeType},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := ResolveScanType(c.sqlType, c.parseTime)
			if got != c.want {
				t.Errorf("ResolveScanType(%d, parseTime=%v) = %v, want %v", c.sqlType, c.parseTime, got, c.want)
			}
		})
	}
}

// TestDecodeDecimalPrecisionScale 覆盖：非 DECIMAL/MONEY 类型直接返回 ok=false，
// DECIMAL/MONEY 类型下正确透传 DecodePrecisionCode 的解码结果。
//
// 这里没有独立核实 DecodePrecisionCode 本身的编解码正确性（那是另一个函数的职责，
// 且未在本文件中给出实现），而是交叉验证 DecodeDecimalPrecisionScale 对它的调用
// 与直接调用 DecodePrecisionCode 结果一致，确保类型分发（switch）本身没有写错。
func TestDecodeDecimalPrecisionScale(t *testing.T) {
	t.Run("non-decimal type returns ok=false", func(t *testing.T) {
		p, s, ok := DecodeDecimalPrecisionScale(constants.SQLINT, 0)
		if ok {
			t.Errorf("DecodeDecimalPrecisionScale(SQLINT) ok = true, want false")
		}
		if p != 0 || s != 0 {
			t.Errorf("DecodeDecimalPrecisionScale(SQLINT) = (%d, %d), want (0, 0)", p, s)
		}
	})

	t.Run("SQLDECIMAL delegates to DecodePrecisionCode", func(t *testing.T) {
		const declen = 0x0A02 // 任取一个样本值，含义无需知晓，只需与直接调用结果比对
		wantP, wantS := DecodePrecisionCode(declen)

		gotP, gotS, ok := DecodeDecimalPrecisionScale(constants.SQLDECIMAL, declen)
		if !ok {
			t.Fatalf("DecodeDecimalPrecisionScale(SQLDECIMAL) ok = false, want true")
		}
		if gotP != int64(wantP) || gotS != int64(wantS) {
			t.Errorf("DecodeDecimalPrecisionScale(SQLDECIMAL, %#x) = (%d, %d), want (%d, %d)",
				declen, gotP, gotS, wantP, wantS)
		}
	})

	t.Run("SQLMONEY delegates to DecodePrecisionCode", func(t *testing.T) {
		const declen = 0x0500
		wantP, wantS := DecodePrecisionCode(declen)

		gotP, gotS, ok := DecodeDecimalPrecisionScale(constants.SQLMONEY, declen)
		if !ok {
			t.Fatalf("DecodeDecimalPrecisionScale(SQLMONEY) ok = false, want true")
		}
		if gotP != int64(wantP) || gotS != int64(wantS) {
			t.Errorf("DecodeDecimalPrecisionScale(SQLMONEY, %#x) = (%d, %d), want (%d, %d)",
				declen, gotP, gotS, wantP, wantS)
		}
	})
}
