// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package transport

import (
	"bytes"
	"encoding/binary"
	"testing"
)

// ========== WriteUShort ==========
func TestWriteUShort(t *testing.T) {
	tests := []struct {
		name string
		v    uint16
		want []byte
	}{
		{"正常值", 0x1234, []byte{0x12, 0x34}},
		{"最小值", 0, []byte{0x00, 0x00}},
		{"最大值", 0xFFFF, []byte{0xFF, 0xFF}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			buf := new(bytes.Buffer)
			if err := WriteUShort(buf, tc.v); err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(buf.Bytes(), tc.want) {
				t.Errorf("case:us got %x, want %x", buf.Bytes(), tc.want)
			}
		})
	}
}

// ========== WriteUInt ==========
func TestWriteUInt(t *testing.T) {
	tests := []struct {
		name string
		v    uint32
		want []byte
	}{
		{"正常值", 0x12345678, []byte{0x12, 0x34, 0x56, 0x78}},
		{"最小值", 0, []byte{0x00, 0x00, 0x00, 0x00}},
		{"最大值", 0xFFFFFFFF, []byte{0xFF, 0xFF, 0xFF, 0xFF}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			buf := new(bytes.Buffer)
			if err := WriteUInt(buf, tc.v); err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(buf.Bytes(), tc.want) {
				t.Errorf("case:uint got %x, want %x", buf.Bytes(), tc.want)
			}
		})
	}
}

// ========== WriteULong ==========
func TestWriteULong(t *testing.T) {
	tests := []struct {
		name string
		v    uint64
		want []byte
	}{
		{"正常值", 0x1234567890ABCDEF, []byte{0x12, 0x34, 0x56, 0x78, 0x90, 0xAB, 0xCD, 0xEF}},
		{"最小值", 0, []byte{0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00}},
		{"最大值", 0xFFFFFFFFFFFFFFFF, []byte{0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			buf := new(bytes.Buffer)
			if err := WriteULong(buf, tc.v); err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(buf.Bytes(), tc.want) {
				t.Errorf("case:ul got %x, want %x", buf.Bytes(), tc.want)
			}
		})
	}
}

// ========== WriteShort ==========
func TestWriteShort(t *testing.T) {
	tests := []struct {
		name string
		v    int16
		want []byte
	}{
		{"正数", 0x1234, []byte{0x12, 0x34}},
		{"零", 0, []byte{0x00, 0x00}},
		{"负数", -1, []byte{0xFF, 0xFF}},
		{"最小负数", -32768, []byte{0x80, 0x00}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			buf := new(bytes.Buffer)
			if err := WriteShort(buf, tc.v); err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(buf.Bytes(), tc.want) {
				t.Errorf("case:sh got %x, want %x", buf.Bytes(), tc.want)
			}
		})
	}
}

// ========== WriteInt ==========
func TestWriteInt(t *testing.T) {
	tests := []struct {
		name string
		v    int32
		want []byte
	}{
		{"正数", 0x12345678, []byte{0x12, 0x34, 0x56, 0x78}},
		{"零", 0, []byte{0x00, 0x00, 0x00, 0x00}},
		{"负数", -1, []byte{0xFF, 0xFF, 0xFF, 0xFF}},
		{"最小负数", -2147483648, []byte{0x80, 0x00, 0x00, 0x00}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			buf := new(bytes.Buffer)
			if err := WriteInt(buf, tc.v); err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(buf.Bytes(), tc.want) {
				t.Errorf("case:int got %x, want %x", buf.Bytes(), tc.want)
			}
		})
	}
}

// ========== WriteLong ==========
func TestWriteLong(t *testing.T) {
	tests := []struct {
		name string
		v    int64
		want []byte
	}{
		{"正数", 0x1234567890ABCDEF, []byte{0x12, 0x34, 0x56, 0x78, 0x90, 0xAB, 0xCD, 0xEF}},
		{"零", 0, []byte{0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00}},
		{"负数", -1, []byte{0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			buf := new(bytes.Buffer)
			if err := WriteLong(buf, tc.v); err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(buf.Bytes(), tc.want) {
				t.Errorf("case:wl got %x, want %x", buf.Bytes(), tc.want)
			}
		})
	}
}

// ========== WriteInt64AsGbInt8 ==========
func TestWriteInt64AsGbInt8(t *testing.T) {
	tests := []struct {
		name  string
		value int64
		want  []byte
	}{
		{
			name:  "零值",
			value: 0,
			want:  assembleGbInt8(1, 0, 0), // sign=1, 不区分正负
		},
		{
			name:  "正数_小值",
			value: 42,
			want:  assembleGbInt8(1, 42, 0),
		},
		{
			name:  "正数_超过32位",
			value: 0x1234567890,
			want:  assembleGbInt8(1, 0x34567890, 0x12),
		},
		{
			name:  "负数_小值",
			value: -42,
			want:  assembleGbInt8(-1, 42, 0),
		},
		{
			name:  "负数_超过32位",
			value: -0x1234567890,
			want:  assembleGbInt8(-1, 0x34567890, 0x12),
		},
		{
			name:  "最大值",
			value: 0x7FFFFFFFFFFFFFFF,
			want:  assembleGbInt8(1, 0xFFFFFFFF, 0x7FFFFFFF),
		},
		{
			name:  "最小值",
			value: -0x8000000000000000,
			want:  assembleGbInt8(-1, 0x00000000, 0x80000000),
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			buf := new(bytes.Buffer)
			if err := WriteInt64AsGbInt8(buf, tc.value); err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(buf.Bytes(), tc.want) {
				t.Errorf("case:int8 \n got:  %x\n want: %x", buf.Bytes(), tc.want)
			}
		})
	}
}

// assembleGbInt8 辅助构造期望的 GbInt8 字节序列: sign(2B) + data0(4B) + data1(4B)
func assembleGbInt8(sign int16, data0, data1 uint32) []byte {
	buf := new(bytes.Buffer)
	binary.Write(buf, binary.BigEndian, sign)
	binary.Write(buf, binary.BigEndian, data0)
	binary.Write(buf, binary.BigEndian, data1)
	return buf.Bytes()
}

// ========== WriteByte ==========
func TestWriteByte(t *testing.T) {
	tests := []struct {
		name string
		v    byte
		want []byte
	}{
		{"正常值", 0xAB, []byte{0xAB}},
		{"零", 0x00, []byte{0x00}},
		{"最大值", 0xFF, []byte{0xFF}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			buf := new(bytes.Buffer)
			if err := WriteByte(buf, tc.v); err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(buf.Bytes(), tc.want) {
				t.Errorf("case:wb got %x, want %x", buf.Bytes(), tc.want)
			}
		})
	}
}

// ========== WriteBytes ==========
func TestWriteBytes(t *testing.T) {
	tests := []struct {
		name string
		v    []byte
		want []byte
	}{
		{"正常数据", []byte{0x01, 0x02, 0x03}, []byte{0x01, 0x02, 0x03}},
		{"空数据", []byte{}, []byte{}},
		{"nil数据", nil, []byte{}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			buf := new(bytes.Buffer)
			n, err := WriteBytes(buf, tc.v)
			if err != nil {
				t.Fatal(err)
			}
			if n != len(tc.v) {
				t.Errorf("n = %d, want %d", n, len(tc.v))
			}
			if !bytes.Equal(buf.Bytes(), tc.want) {
				t.Errorf("case:by got %x, want %x", buf.Bytes(), tc.want)
			}
		})
	}
}

// ========== WriteFixedStr ==========
func TestWriteFixedStr(t *testing.T) {
	tests := []struct {
		name     string
		s        string
		fixedLen int
		want     []byte
	}{
		{"字符串小于定长", "hi", 5, []byte{'h', 'i', 0x00, 0x00, 0x00}},
		{"字符串等于定长", "hello", 5, []byte{'h', 'e', 'l', 'l', 'o'}},
		{"空字符串", "", 3, []byte{0x00, 0x00, 0x00}},
		{"定长为0", "abc", 0, []byte{}},
		{"字符串大于定长_截断", "abcdef", 3, []byte{'a', 'b', 'c'}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			buf := new(bytes.Buffer)
			if err := WriteFixedStr(buf, tc.s, tc.fixedLen); err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(buf.Bytes(), tc.want) {
				t.Errorf("case:fx got %x, want %x", buf.Bytes(), tc.want)
			}
		})
	}
}

// ========== WriteCLenStyleStr ==========
func TestWriteCLenStyleStr(t *testing.T) {
	tests := []struct {
		name string
		s    string
		want []byte
	}{
		{
			name: "正常字符串",
			s:    "hello",
			want: assembleCLenStyleStr("hello"),
		},
		{
			name: "空字符串",
			s:    "",
			want: assembleCLenStyleStr(""),
		},
		{
			name: "单字符",
			s:    "a",
			want: assembleCLenStyleStr("a"),
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			buf := new(bytes.Buffer)
			if err := WriteCLenStyleStr(buf, tc.s); err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(buf.Bytes(), tc.want) {
				t.Errorf("case:str \n got:  %x\n want: %x", buf.Bytes(), tc.want)
			}
		})
	}
}

// assembleCLenStyleStr 构造 C 风格字符串: 2字节长度(含\0) + 数据 + \0
func assembleCLenStyleStr(s string) []byte {
	data := append([]byte(s), nullByte)
	buf := new(bytes.Buffer)
	binary.Write(buf, binary.BigEndian, uint16(len(data)))
	buf.Write(data)
	return buf.Bytes()
}

// ========== WritePadLenBlkStr ==========
func TestWritePadLenBlkStr(t *testing.T) {
	tests := []struct {
		name string
		s    string
		want []byte
	}{
		{
			name: "偶数长度_无需补齐",
			s:    "abcd",
			want: assemblePadLenBlkStr(false, "abcd"),
		},
		{
			name: "奇数长度_补齐",
			s:    "abc",
			want: assemblePadLenBlkStr(false, "abc"),
		},
		{
			name: "空字符串",
			s:    "",
			want: assemblePadLenBlkStr(false, ""),
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			buf := new(bytes.Buffer)
			if err := WritePadLenBlkStr(buf, tc.s); err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(buf.Bytes(), tc.want) {
				t.Errorf("case:blkstr \n got:  %x\n want: %x", buf.Bytes(), tc.want)
			}
		})
	}
}

// ========== WritePad4LenBlkStr ==========
func TestWritePad4LenBlkStr(t *testing.T) {
	tests := []struct {
		name string
		s    string
		want []byte
	}{
		{
			name: "偶数长度_无需补齐",
			s:    "abcd",
			want: assemblePadLenBlkStr(true, "abcd"),
		},
		{
			name: "奇数长度_补齐",
			s:    "abc",
			want: assemblePadLenBlkStr(true, "abc"),
		},
		{
			name: "空字符串",
			s:    "",
			want: assemblePadLenBlkStr(true, ""),
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			buf := new(bytes.Buffer)
			if err := WritePad4LenBlkStr(buf, tc.s); err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(buf.Bytes(), tc.want) {
				t.Errorf("case:pad4blkstr \n got:  %x\n want: %x", buf.Bytes(), tc.want)
			}
		})
	}
}

// assemblePadLenBlkStr 构造补齐字符串:
// isBig=true  → 4字节长度 + 数据(奇数补\0)
// isBig=false → 2字节长度 + 数据(奇数补\0)
func assemblePadLenBlkStr(isBig bool, s string) []byte {
	data := []byte(s)
	originLen := len(data)
	if originLen%2 == 1 {
		data = append(data, nullByte)
	}
	buf := new(bytes.Buffer)
	if isBig {
		binary.Write(buf, binary.BigEndian, uint32(originLen))
	} else {
		binary.Write(buf, binary.BigEndian, uint16(originLen))
	}
	buf.Write(data)
	return buf.Bytes()
}
