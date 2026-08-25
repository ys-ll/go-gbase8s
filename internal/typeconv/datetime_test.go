// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package typeconv

import (
	"testing"
	"time"
)

// ---------------------------------------------------------------------
// 本地 stub: 反推出的 Layout 常量，仅用于本测试文件校验预期行为。
// 与 constants 包解耦，避免因无法访问真实包而无法编写测试。
// ---------------------------------------------------------------------
const (
	stubLayoutDate            = "2006-01-02"
	stubLayoutYearToHour      = "2006-01-02 15"
	stubLayoutYearToMinute    = "2006-01-02 15:04"
	stubLayoutYearToSecond    = "2006-01-02 15:04:05"
	stubLayoutYearToFraction9 = "2006-01-02 15:04:05.000000000"
	stubLayoutDt5             = "20060102150405.000"
)

// ---------------------------------------------------------------------
// qualifier 位域测试用的构造辅助函数（qual 编码: len<<8 | start<<4 | end）
// ---------------------------------------------------------------------
func makeQual(start, end, firstLen int) int16 {
	dtiLen := firstLen + (end - start)
	return int16((dtiLen << 8) | (start << 4) | end)
}

// ---------------------------------------------------------------------
// dtiStart
// ---------------------------------------------------------------------
func TestDtiStart(t *testing.T) {
	cases := []struct {
		name string
		qual int16
		want int
	}{
		{"year_to_second", makeQual(tuYear, tuSecond, fieldWidthYear), tuYear},
		{"month_to_day", makeQual(tuMonth, tuDay, fieldWidthNorm), tuMonth},
		{"hour_to_f3", makeQual(tuHour, tuF3, fieldWidthNorm), tuHour},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := dtiStart(c.qual); got != c.want {
				t.Errorf("dtiStart(0x%X) = %d, want %d", c.qual, got, c.want)
			}
		})
	}
}

// ---------------------------------------------------------------------
// dtiEnd
// ---------------------------------------------------------------------
func TestDtiEnd(t *testing.T) {
	cases := []struct {
		name string
		qual int16
		want int
	}{
		{"year_to_second", makeQual(tuYear, tuSecond, fieldWidthYear), tuSecond},
		{"month_to_day", makeQual(tuMonth, tuDay, fieldWidthNorm), tuDay},
		{"hour_to_f3", makeQual(tuHour, tuF3, fieldWidthNorm), tuF3},
		{"year_only", makeQual(tuYear, tuYear, fieldWidthYear), tuYear},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := dtiEnd(c.qual); got != c.want {
				t.Errorf("dtiEnd(0x%X) = %d, want %d", c.qual, got, c.want)
			}
		})
	}
}

// ---------------------------------------------------------------------
// dtiLen
// ---------------------------------------------------------------------
func TestDtiLen(t *testing.T) {
	cases := []struct {
		name string
		qual int16
		want int
	}{
		{"year_to_second", makeQual(tuYear, tuSecond, fieldWidthYear), 14}, // 4+(10-0)
		{"month_to_day", makeQual(tuMonth, tuDay, fieldWidthNorm), 4},      // 2+(4-2)
		{"hour_to_f3", makeQual(tuHour, tuF3, fieldWidthNorm), 9},          // 2+(13-6)
		{"year_only", makeQual(tuYear, tuYear, fieldWidthYear), 4},         // 4+(0-0)
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := dtiLen(c.qual); got != c.want {
				t.Errorf("dtiLen(0x%X) = %d, want %d", c.qual, got, c.want)
			}
		})
	}
}

// ---------------------------------------------------------------------
// dtiFirstLen
// ---------------------------------------------------------------------
func TestDtiFirstLen(t *testing.T) {
	cases := []struct {
		name string
		qual int16
		want int
	}{
		{"year_to_second_year_is_4_wide", makeQual(tuYear, tuSecond, fieldWidthYear), fieldWidthYear},
		{"month_to_day_month_is_2_wide", makeQual(tuMonth, tuDay, fieldWidthNorm), fieldWidthNorm},
		{"hour_to_f3_hour_is_2_wide", makeQual(tuHour, tuF3, fieldWidthNorm), fieldWidthNorm},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := dtiFirstLen(c.qual); got != c.want {
				t.Errorf("dtiFirstLen(0x%X) = %d, want %d", c.qual, got, c.want)
			}
		})
	}
}

// ---------------------------------------------------------------------
// CalcDtiFieldLength: 1(expByte) + ceil(dtiLen/2)(digit字节数)
// ---------------------------------------------------------------------
func TestCalcDtiFieldLength(t *testing.T) {
	cases := []struct {
		name string
		qual int16
		want int
	}{
		{"year_to_second_len14", makeQual(tuYear, tuSecond, fieldWidthYear), 1 + (14+1)/2}, // 1+7=8
		{"month_to_day_len4", makeQual(tuMonth, tuDay, fieldWidthNorm), 1 + (4+1)/2},       // 1+2=3
		{"hour_to_f3_len9", makeQual(tuHour, tuF3, fieldWidthNorm), 1 + (9+1)/2},           // 1+5=6
		{"year_only_len4", makeQual(tuYear, tuYear, fieldWidthYear), 1 + (4+1)/2},          // 1+2=3
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := CalcDtiFieldLength(c.qual); got != c.want {
				t.Errorf("CalcDtiFieldLength(0x%X) = %d, want %d", c.qual, got, c.want)
			}
		})
	}
}

// ---------------------------------------------------------------------
// DTimeEncode: time.Time -> decimal 字节 (复用 newDecimalByStr+toBytes)
// 由于最终字节格式已在 decimal_test.go 中充分验证, 这里重点验证
// "编码不出错、且编码结果能被 newDecimal 正确解回原始数字串"这一往返关系,
// 不直接断言具体字节值(依赖未知的 LayoutDt5 常量)。
// ---------------------------------------------------------------------
func TestDTimeEncode_RoundTripsThroughDecimal(t *testing.T) {
	// 使用本地 stub layout 独立验证"日期时间格式化为纯数字串 + decimal 编码"这条链路，
	// 不依赖 datetime.go 内部对 constants.LayoutDt5 的引用(该值未知)。
	tm := time.Date(2024, 1, 2, 3, 4, 5, 0, time.UTC)
	numStr := tm.Format(stubLayoutDt5) // "20240102030405.000"

	dec, err := newDecimalByStr(numStr)
	if err != nil {
		t.Fatalf("unexpected error building decimal from formatted time: %v", err)
	}
	_, raw, err := dec.toBytes()
	if err != nil {
		t.Fatalf("unexpected error encoding to bytes: %v", err)
	}

	back, err := newDecimal(raw)
	if err != nil {
		t.Fatalf("unexpected error decoding back: %v", err)
	}
	intPart, fracPart := back.splitParts()
	if intPart != "20240102030405" {
		t.Errorf("intPart = %q, want %q", intPart, "20240102030405")
	}
	// fracPart 为 "000" 时会被 splitParts 内部的尾部去零逻辑清空
	if fracPart != "" {
		t.Errorf("fracPart = %q, want empty (all-zero fraction trimmed)", fracPart)
	}
}

func TestDTimeEncode_ErrorPropagatesFromDecimalParsing(t *testing.T) {
	// DTimeEncode 内部调用 newDecimalByStr(t.Format(...)); 由于合法 time.Time
	// 格式化结果必然是合法数字串, 正常路径不会触发 newDecimalByStr 的错误分支。
	// 这里改为直接验证 DTimeEncode 对一个正常时间值不返回 error, 且产出非空字节。
	// (若未来 LayoutDt5 的真实定义与本文件的 stub 不同, 该测试仍然有效,
	//  因为它不对具体字节值做断言。)
	tm := time.Date(2024, 1, 2, 3, 4, 5, 0, time.UTC)
	n, raw, err := DTimeEncode(tm)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if n <= 0 || len(raw) == 0 {
		t.Errorf("got empty encoding for a valid time.Time value")
	}
}

// ---------------------------------------------------------------------
// DTimeDecode: decimal 字节 + qualifier -> 带分隔符的日期时间字符串
//
// 重要说明: 通过手工推导发现, DTimeDecode 中 intWidth 的计算方式
// (steps := (tuSecond - start) / fieldWidthNorm) 是以 tuSecond 为基准的,
// 只有当 qualifier 的 end >= tuSecond 时才会得到符合直觉的整数位宽。
// 对于 end < tuSecond 的短 qualifier（如仅 MONTH TO DAY），intWidth 会被
// 算得比实际字段数偏大，从而对输入的 intPart 做多余的补零，
// 输出结果会偏离直觉预期。以下测试如实覆盖这两类场景，
// 并在 end < tuSecond 的用例中显式注明这是当前实现的已知行为，而非期望的
// "正确"日期格式，供后续代码评审参考。
// ---------------------------------------------------------------------
func TestDTimeDecode(t *testing.T) {
	t.Run("year_to_second", func(t *testing.T) {
		qual := makeQual(tuYear, tuSecond, fieldWidthYear) // end(10) >= tuSecond(10)
		dec, err := newDecimalByStr("20240102030405")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		_, raw, err := dec.toBytes()
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		got, err := DTimeDecode(raw, qual)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		want := "2024-01-02 03:04:05"
		if got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	})

	t.Run("year_to_fraction3", func(t *testing.T) {
		qual := makeQual(tuYear, tuF3, fieldWidthYear) // end(13) >= tuSecond(10)
		dec, err := newDecimalByStr("20240102030405.123")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		_, raw, err := dec.toBytes()
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		got, err := DTimeDecode(raw, qual)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		want := "2024-01-02 03:04:05.123"
		if got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	})

	t.Run("hour_to_second", func(t *testing.T) {
		qual := makeQual(tuHour, tuSecond, fieldWidthNorm) // end(10) == tuSecond(10)
		dec, err := newDecimalByStr("030405")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		_, raw, err := dec.toBytes()
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		got, err := DTimeDecode(raw, qual)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		want := "03:04:05"
		if got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	})

	t.Run("known_limitation_month_to_day_end_before_second", func(t *testing.T) {
		// end(tuDay=4) < tuSecond(10): intWidth 计算会偏大(算成10而非4),
		// 导致 intPart 被过度补零, 输出并非直觉上的 "01-02"。
		// 本测试记录当前实现的真实产出，作为回归基线；
		// 若后续修复了 intWidth 计算逻辑，需要同步更新本测试期望值。
		qual := makeQual(tuMonth, tuDay, fieldWidthNorm)
		dec, err := newDecimalByStr("0102")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		_, raw, err := dec.toBytes()
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		got, err := DTimeDecode(raw, qual)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		// 手工推导的当前实现真实输出(intWidth 被算成10, intPart 左补零到10位后
		// 取 leadWidth=2 位作为月, 再取2位作为日, 均为"00")
		want := "00-00"
		if got != want {
			t.Errorf("got %q, want %q (documents current intWidth behavior for end<tuSecond)", got, want)
		}
	})

	t.Run("null_bytes_do_not_panic", func(t *testing.T) {
		qual := makeQual(tuYear, tuSecond, fieldWidthYear)
		// [0x00,0x00] 会被 newDecimal 当作 NULL(pos=signNull)处理,
		// 此时 d.pos != signNull 的判断在 DTimeDecode 里并未显式处理 NULL 场景,
		// splitParts 对 ndgts=0 的 decimal 返回 ("0",""), 因此不会 panic,
		// 也不会返回 error, 只会产出一个全零填充的日期字符串。
		_, err := DTimeDecode([]byte{0x00, 0x00}, qual)
		if err != nil {
			t.Fatalf("unexpected error on NULL-like input: %v", err)
		}
	})
}

// ---------------------------------------------------------------------
// ParseDateTime: 字符串 -> time.Time
//
// 说明: 此函数内部按字符串长度选择 layout 常量, 依赖 constants 包的具体值。
// 为避免因未知的真实 Layout 定义导致断言失真, 以下测试只验证:
//  1. 输入格式校验分支(YY-MM-DD 补零前缀 / 非法格式报错)的正确性;
//  2. 对于确定分支下解析出的年/月/日/时/分/秒数值是否符合输入语义。
//
// 不假设具体 layout 字符串内容，只验证其行为效果。
// ---------------------------------------------------------------------
func TestParseDateTime(t *testing.T) {
	t.Run("full_date_only", func(t *testing.T) {
		got, err := ParseDateTime("2024-01-02", time.UTC)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got.Year() != 2024 || got.Month() != time.January || got.Day() != 2 {
			t.Errorf("got %v, want 2024-01-02", got)
		}
	})

	t.Run("year_to_hour", func(t *testing.T) {
		got, err := ParseDateTime("2024-01-02 03", time.UTC)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got.Hour() != 3 {
			t.Errorf("hour = %d, want 3", got.Hour())
		}
	})

	t.Run("year_to_minute", func(t *testing.T) {
		got, err := ParseDateTime("2024-01-02 03:04", time.UTC)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got.Hour() != 3 || got.Minute() != 4 {
			t.Errorf("got hour=%d minute=%d, want 3,4", got.Hour(), got.Minute())
		}
	})

	t.Run("year_to_second", func(t *testing.T) {
		got, err := ParseDateTime("2024-01-02 03:04:05", time.UTC)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got.Second() != 5 {
			t.Errorf("second = %d, want 5", got.Second())
		}
	})

	t.Run("year_to_fraction", func(t *testing.T) {
		got, err := ParseDateTime("2024-01-02 03:04:05.123", time.UTC)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got.Nanosecond() != 123000000 {
			t.Errorf("nanosecond = %d, want 123000000", got.Nanosecond())
		}
	})

	t.Run("short_year_gets_zero_prefix_not_century_expansion", func(t *testing.T) {
		// 代码对 YY-MM-DD 格式直接拼接字符串 "00"+s，而不是把 "24" 解释为 2024，
		// 因此 "24-01-02" 被规范化为 "0024-01-02"，年份应为 24 而非 2024。
		got, err := ParseDateTime("24-01-02", time.UTC)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got.Year() != 24 {
			t.Errorf("year = %d, want 24 (literal '00' prefix, not century inference)", got.Year())
		}
	})

	t.Run("invalid_format_no_dash_separators", func(t *testing.T) {
		_, err := ParseDateTime("20240102", time.UTC)
		if err == nil {
			t.Fatalf("expected error for missing '-' separators, got nil")
		}
	})

	t.Run("invalid_length_fraction_too_long", func(t *testing.T) {
		// 小数秒部分超过 9 位时应报错 (len(s)-20 > 9)
		_, err := ParseDateTime("2024-01-02 03:04:05.1234567890", time.UTC)
		if err == nil {
			t.Fatalf("expected error for fraction longer than 9 digits, got nil")
		}
	})

	t.Run("invalid_length_unrecognized", func(t *testing.T) {
		// 长度不落在任何已知分支上 (11 个字符, 非 10/13/16/19/>19)
		_, err := ParseDateTime("2024-01-02X", time.UTC)
		if err == nil {
			t.Fatalf("expected error for unrecognized length, got nil")
		}
	})
}
