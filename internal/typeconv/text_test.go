// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package typeconv

import (
	"encoding/binary"
	"testing"

	"gitee.com/GBase8s/go-gbase8s/internal/constants"
)

// sampleTBlob 构造一个每个字段值都互不相同的 TBlob，
// 方便在断言时能精确定位到"到底是哪个字段被编码到了错误的偏移量"。
func sampleTBlob() *TBlob {
	return &TBlob{
		TbFlags:     0x0102,
		TbFd:        0x0304,
		TbSockid:    0x0506,
		TbPadding:   0x0708,
		TbColoff:    0x090A0B0C,
		TbTblspace:  0x0D0E0F10,
		TbStart:     0x11121314,
		TbEnd:       0x15161718,
		TbSize:      0x191A1B1C,
		TbAddr:      0x1D1E1F20,
		TbFamily:    0x21222324,
		TbVolume:    0x25262728,
		TbMedium:    0x292A,
		TbBstamp:    0x2B2C,
		TbReserved1: 0x2D2E2F30,
		TbReserved2: 0x31323334,
		TbReserved3: 0x35363738,
		TbReserved4: 0x393A3B3C,
		TbReserved5: 0x3D3E3F40,
	}
}

// TestEncodeText 校验每个字段是否被写到了文档注释里声明的偏移量上，
// 而不仅仅是"能编码出正确长度的字节"。
func TestEncodeText(t *testing.T) {
	tb := sampleTBlob()
	got := EncodeText(tb)

	if len(got) != constants.SIZTEXT {
		t.Fatalf("EncodeText() length = %d, want %d", len(got), constants.SIZTEXT)
	}

	cases := []struct {
		name   string
		offset int
		width  int // 2 or 4
		want   int64
	}{
		{"TbFd", 0, 2, int64(tb.TbFd)},
		{"TbPadding", 2, 2, int64(tb.TbPadding)},
		{"TbColoff", 4, 4, int64(tb.TbColoff)},
		{"TbTblspace", 8, 4, int64(tb.TbTblspace)},
		{"TbStart", 12, 4, int64(tb.TbStart)},
		{"TbEnd", 16, 4, int64(tb.TbEnd)},
		{"TbSize", 20, 4, int64(tb.TbSize)},
		{"TbAddr", 24, 4, int64(tb.TbAddr)},
		{"TbFamily", 28, 4, int64(tb.TbFamily)},
		{"TbVolume", 32, 4, int64(tb.TbVolume)},
		{"TbMedium", 36, 2, int64(tb.TbMedium)},
		{"TbBstamp", 38, 2, int64(tb.TbBstamp)},
		{"TbSockid", 40, 2, int64(tb.TbSockid)},
		{"TbFlags", 42, 2, int64(tb.TbFlags)},
		{"TbReserved1", 44, 4, int64(tb.TbReserved1)},
		{"TbReserved2", 48, 4, int64(tb.TbReserved2)},
		{"TbReserved3", 52, 4, int64(tb.TbReserved3)},
		{"TbReserved4", 56, 4, int64(tb.TbReserved4)},
		{"TbReserved5", 60, 4, int64(tb.TbReserved5)},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var got64 int64
			switch c.width {
			case 2:
				got64 = int64(int16(binary.BigEndian.Uint16(got[c.offset : c.offset+2])))
			case 4:
				got64 = int64(int32(binary.BigEndian.Uint32(got[c.offset : c.offset+4])))
			}
			if got64 != c.want {
				t.Errorf("field %s at offset %d = 0x%X, want 0x%X", c.name, c.offset, got64, c.want)
			}
		})
	}
}

// TestDecodeText 覆盖：正常解码、字段顺序与 Encode 对称、数据过短报错、
// 数据超长时仍能正确解码(实现里没有做上界截断)。
func TestDecodeText(t *testing.T) {
	t.Run("round trip matches original struct", func(t *testing.T) {
		want := sampleTBlob()
		encoded := EncodeText(want)

		got, err := DecodeText(encoded)
		if err != nil {
			t.Fatalf("DecodeText() unexpected error: %v", err)
		}
		if *got != *want {
			t.Errorf("DecodeText() round-trip mismatch\n got  = %+v\n want = %+v", *got, *want)
		}
	})

	t.Run("data too short returns error", func(t *testing.T) {
		short := make([]byte, constants.SIZTEXT-1)
		got, err := DecodeText(short)
		if err == nil {
			t.Fatalf("DecodeText() expected error for truncated data, got nil (val=%+v)", got)
		}
		if got != nil {
			t.Errorf("DecodeText() expected nil result on error, got %+v", got)
		}
	})

	t.Run("empty data returns error", func(t *testing.T) {
		got, err := DecodeText(nil)
		if err == nil {
			t.Fatalf("DecodeText() expected error for empty data, got nil (val=%+v)", got)
		}
	})

	t.Run("extra trailing bytes are ignored", func(t *testing.T) {
		want := sampleTBlob()
		encoded := EncodeText(want)
		padded := append(encoded, 0xFF, 0xFF, 0xFF) // 模拟数据后面还跟着无关字节

		got, err := DecodeText(padded)
		if err != nil {
			t.Fatalf("DecodeText() unexpected error with trailing bytes: %v", err)
		}
		if *got != *want {
			t.Errorf("DecodeText() with trailing bytes mismatch\n got  = %+v\n want = %+v", *got, *want)
		}
	})
}

// TestTBlob_IsNull 覆盖：flags 为 0（非 NULL）、精确置位 TEXT_NULL（NULL）、
// TEXT_NULL 位与其他无关位同时置位仍判定为 NULL（验证是按位与而非相等比较）。
func TestTBlob_IsNull(t *testing.T) {
	cases := []struct {
		name  string
		flags int16
		want  bool
	}{
		{"zero flags is not null", 0, false},
		{"exact TEXT_NULL flag is null", constants.TEXT_NULL, true},
		{
			name:  "TEXT_NULL combined with unrelated bit is still null",
			flags: constants.TEXT_NULL | 0x4000,
			want:  true,
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			tb := &TBlob{TbFlags: c.flags}
			if got := tb.IsNull(); got != c.want {
				t.Errorf("IsNull() with flags=0x%X = %v, want %v", c.flags, got, c.want)
			}
		})
	}
}
