// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package util

import (
	"bytes"
	"encoding/binary"
	"testing"
)

// --- WriteUShort ---

func TestWriteUShort(t *testing.T) {
	buf := &bytes.Buffer{}
	if err := WriteUShort(buf, 0x1234); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	got := binary.BigEndian.Uint16(buf.Bytes())
	if got != 0x1234 {
		t.Errorf("got 0x%X, want 0x1234", got)
	}
}

func TestWriteUShort_Zero(t *testing.T) {
	buf := &bytes.Buffer{}
	_ = WriteUShort(buf, 0)
	if binary.BigEndian.Uint16(buf.Bytes()) != 0 {
		t.Error("expected 0")
	}
}

func TestWriteUShort_Max(t *testing.T) {
	buf := &bytes.Buffer{}
	_ = WriteUShort(buf, 0xFFFF)
	if binary.BigEndian.Uint16(buf.Bytes()) != 0xFFFF {
		t.Error("expected 0xFFFF")
	}
}

// --- WriteUInt ---

func TestWriteUInt(t *testing.T) {
	buf := &bytes.Buffer{}
	if err := WriteUInt(buf, 0x12345678); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if binary.BigEndian.Uint32(buf.Bytes()) != 0x12345678 {
		t.Errorf("got 0x%X", binary.BigEndian.Uint32(buf.Bytes()))
	}
}

func TestWriteUInt_Zero(t *testing.T) {
	buf := &bytes.Buffer{}
	_ = WriteUInt(buf, 0)
	if binary.BigEndian.Uint32(buf.Bytes()) != 0 {
		t.Error("expected 0")
	}
}

// --- WriteULong ---

func TestWriteULong(t *testing.T) {
	buf := &bytes.Buffer{}
	if err := WriteULong(buf, 0xDEADBEEFCAFEBABE); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if binary.BigEndian.Uint64(buf.Bytes()) != 0xDEADBEEFCAFEBABE {
		t.Error("value mismatch")
	}
}

func TestWriteULong_Zero(t *testing.T) {
	buf := &bytes.Buffer{}
	_ = WriteULong(buf, 0)
	if binary.BigEndian.Uint64(buf.Bytes()) != 0 {
		t.Error("expected 0")
	}
}

// --- WriteShort ---

func TestWriteShort_Positive(t *testing.T) {
	buf := &bytes.Buffer{}
	_ = WriteShort(buf, 100)
	got := int16(binary.BigEndian.Uint16(buf.Bytes()))
	if got != 100 {
		t.Errorf("got %d, want 100", got)
	}
}

func TestWriteShort_Negative(t *testing.T) {
	buf := &bytes.Buffer{}
	_ = WriteShort(buf, -1)
	got := int16(binary.BigEndian.Uint16(buf.Bytes()))
	if got != -1 {
		t.Errorf("got %d, want -1", got)
	}
}

func TestWriteShort_Zero(t *testing.T) {
	buf := &bytes.Buffer{}
	_ = WriteShort(buf, 0)
	if int16(binary.BigEndian.Uint16(buf.Bytes())) != 0 {
		t.Error("expected 0")
	}
}

// --- WriteInt ---

func TestWriteInt_Positive(t *testing.T) {
	buf := &bytes.Buffer{}
	_ = WriteInt(buf, 123456)
	got := int32(binary.BigEndian.Uint32(buf.Bytes()))
	if got != 123456 {
		t.Errorf("got %d, want 123456", got)
	}
}

func TestWriteInt_Negative(t *testing.T) {
	buf := &bytes.Buffer{}
	_ = WriteInt(buf, -99)
	got := int32(binary.BigEndian.Uint32(buf.Bytes()))
	if got != -99 {
		t.Errorf("got %d, want -99", got)
	}
}

// --- WriteLong ---

func TestWriteLong_Positive(t *testing.T) {
	buf := &bytes.Buffer{}
	_ = WriteLong(buf, 9876543210)
	got := int64(binary.BigEndian.Uint64(buf.Bytes()))
	if got != 9876543210 {
		t.Errorf("got %d", got)
	}
}

func TestWriteLong_Negative(t *testing.T) {
	buf := &bytes.Buffer{}
	_ = WriteLong(buf, -1)
	got := int64(binary.BigEndian.Uint64(buf.Bytes()))
	if got != -1 {
		t.Errorf("got %d, want -1", got)
	}
}

// --- WriteInt64AsGbInt8 ---

func readGbInt8(buf *bytes.Buffer) (sign int16, lo, hi uint32) {
	sign = int16(binary.BigEndian.Uint16(buf.Next(2)))
	lo = binary.BigEndian.Uint32(buf.Next(4))
	hi = binary.BigEndian.Uint32(buf.Next(4))
	return
}

func TestWriteInt64AsGbInt8_Zero(t *testing.T) {
	buf := &bytes.Buffer{}
	if err := WriteInt64AsGbInt8(buf, 0); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	sign, lo, hi := readGbInt8(buf)
	if sign != 1 || lo != 0 || hi != 0 {
		t.Errorf("sign=%d lo=%d hi=%d", sign, lo, hi)
	}
}

func TestWriteInt64AsGbInt8_Positive(t *testing.T) {
	buf := &bytes.Buffer{}
	_ = WriteInt64AsGbInt8(buf, 1)
	sign, lo, hi := readGbInt8(buf)
	if sign != 1 || lo != 1 || hi != 0 {
		t.Errorf("sign=%d lo=%d hi=%d", sign, lo, hi)
	}
}

func TestWriteInt64AsGbInt8_Negative(t *testing.T) {
	buf := &bytes.Buffer{}
	_ = WriteInt64AsGbInt8(buf, -1)
	sign, lo, hi := readGbInt8(buf)
	if sign != -1 || lo != 1 || hi != 0 {
		t.Errorf("sign=%d lo=%d hi=%d", sign, lo, hi)
	}
}

func TestWriteInt64AsGbInt8_LargePositive(t *testing.T) {
	// 值超过 uint32 范围，高位非 0
	val := int64(0x1_0000_0001)
	buf := &bytes.Buffer{}
	_ = WriteInt64AsGbInt8(buf, val)
	sign, lo, hi := readGbInt8(buf)
	if sign != 1 || lo != 1 || hi != 1 {
		t.Errorf("sign=%d lo=%d hi=%d", sign, lo, hi)
	}
}

func TestWriteInt64AsGbInt8_LargeNegative(t *testing.T) {
	val := int64(-0x1_0000_0001)
	buf := &bytes.Buffer{}
	_ = WriteInt64AsGbInt8(buf, val)
	sign, lo, hi := readGbInt8(buf)
	if sign != -1 || lo != 1 || hi != 1 {
		t.Errorf("sign=%d lo=%d hi=%d", sign, lo, hi)
	}
}

func TestWriteInt64AsGbInt8_Size(t *testing.T) {
	buf := &bytes.Buffer{}
	_ = WriteInt64AsGbInt8(buf, 42)
	if buf.Len() != 10 { // 2(sign) + 4(lo) + 4(hi)
		t.Errorf("expected 10 bytes, got %d", buf.Len())
	}
}

// --- WriteByte ---

func TestWriteByte(t *testing.T) {
	buf := &bytes.Buffer{}
	if err := WriteByte(buf, 0xAB); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if buf.Bytes()[0] != 0xAB {
		t.Errorf("got 0x%X, want 0xAB", buf.Bytes()[0])
	}
}

// --- WriteBytes ---

func TestWriteBytes(t *testing.T) {
	buf := &bytes.Buffer{}
	data := []byte{1, 2, 3}
	n, err := WriteBytes(buf, data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if n != 3 || !bytes.Equal(buf.Bytes(), data) {
		t.Errorf("got %v n=%d", buf.Bytes(), n)
	}
}

func TestWriteBytes_Empty(t *testing.T) {
	buf := &bytes.Buffer{}
	n, err := WriteBytes(buf, []byte{})
	if err != nil || n != 0 {
		t.Errorf("got n=%d err=%v", n, err)
	}
}

// --- WriteFixedStr ---

func TestWriteFixedStr_Shorter(t *testing.T) {
	buf := &bytes.Buffer{}
	_ = WriteFixedStr(buf, "hi", 5)
	b := buf.Bytes()
	if len(b) != 5 {
		t.Errorf("got len=%d, want 5", len(b))
	}
	if b[0] != 'h' || b[1] != 'i' || b[2] != 0 {
		t.Errorf("unexpected content: %v", b)
	}
}

func TestWriteFixedStr_Exact(t *testing.T) {
	buf := &bytes.Buffer{}
	_ = WriteFixedStr(buf, "hello", 5)
	if buf.String() != "hello" {
		t.Errorf("got %q", buf.String())
	}
}

func TestWriteFixedStr_Empty(t *testing.T) {
	buf := &bytes.Buffer{}
	_ = WriteFixedStr(buf, "", 4)
	if buf.Len() != 4 {
		t.Errorf("got len=%d, want 4", buf.Len())
	}
	for _, b := range buf.Bytes() {
		if b != 0 {
			t.Error("expected all zero bytes")
		}
	}
}

// --- WriteCLenStyleStr ---

func TestWriteCLenStyleStr_Normal(t *testing.T) {
	buf := &bytes.Buffer{}
	_ = WriteCLenStyleStr(buf, "ab")
	// 期望: 2字节长度(3=len("ab")+null) + "ab\x00"
	b := buf.Bytes()
	length := binary.BigEndian.Uint16(b[:2])
	if length != 3 {
		t.Errorf("length = %d, want 3", length)
	}
	if string(b[2:4]) != "ab" || b[4] != 0x00 {
		t.Errorf("content mismatch: %v", b[2:])
	}
}

func TestWriteCLenStyleStr_Empty(t *testing.T) {
	buf := &bytes.Buffer{}
	_ = WriteCLenStyleStr(buf, "")
	b := buf.Bytes()
	length := binary.BigEndian.Uint16(b[:2])
	if length != 1 { // 只有 null byte
		t.Errorf("length = %d, want 1", length)
	}
	if b[2] != 0x00 {
		t.Errorf("expected null byte, got 0x%X", b[2])
	}
}

// --- WritePadLenBlkStr (2字节长度前缀) ---

func TestWritePadLenBlkStr_Even(t *testing.T) {
	buf := &bytes.Buffer{}
	_ = WritePadLenBlkStr(buf, "abcd") // 4字节，偶数，无补齐
	b := buf.Bytes()
	length := binary.BigEndian.Uint16(b[:2])
	if length != 4 {
		t.Errorf("length = %d, want 4", length)
	}
	if string(b[2:6]) != "abcd" {
		t.Errorf("content = %q", string(b[2:]))
	}
	if len(b) != 6 {
		t.Errorf("total len = %d, want 6", len(b))
	}
}

func TestWritePadLenBlkStr_Odd(t *testing.T) {
	buf := &bytes.Buffer{}
	_ = WritePadLenBlkStr(buf, "abc") // 3字节，奇数，补一个 null
	b := buf.Bytes()
	length := binary.BigEndian.Uint16(b[:2])
	if length != 3 {
		t.Errorf("length = %d, want 3", length)
	}
	if len(b) != 6 { // 2(len) + 3(data) + 1(pad)
		t.Errorf("total len = %d, want 6", len(b))
	}
	if b[5] != 0x00 {
		t.Errorf("expected null pad byte, got 0x%X", b[5])
	}
}

func TestWritePadLenBlkStr_Empty(t *testing.T) {
	buf := &bytes.Buffer{}
	_ = WritePadLenBlkStr(buf, "")
	b := buf.Bytes()
	length := binary.BigEndian.Uint16(b[:2])
	if length != 0 {
		t.Errorf("length = %d, want 0", length)
	}
	if len(b) != 2 {
		t.Errorf("total len = %d, want 2", len(b))
	}
}

// --- WritePad4LenBlkStr (4字节长度前缀) ---

func TestWritePad4LenBlkStr_Even(t *testing.T) {
	buf := &bytes.Buffer{}
	_ = WritePad4LenBlkStr(buf, "abcd")
	b := buf.Bytes()
	length := binary.BigEndian.Uint32(b[:4])
	if length != 4 {
		t.Errorf("length = %d, want 4", length)
	}
	if string(b[4:8]) != "abcd" {
		t.Errorf("content = %q", string(b[4:]))
	}
}

func TestWritePad4LenBlkStr_Odd(t *testing.T) {
	buf := &bytes.Buffer{}
	_ = WritePad4LenBlkStr(buf, "abc")
	b := buf.Bytes()
	length := binary.BigEndian.Uint32(b[:4])
	if length != 3 {
		t.Errorf("length = %d, want 3", length)
	}
	if len(b) != 8 { // 4(len) + 3(data) + 1(pad)
		t.Errorf("total len = %d, want 8", len(b))
	}
	if b[7] != 0x00 {
		t.Errorf("expected null pad, got 0x%X", b[7])
	}
}

func TestWritePad4LenBlkStr_Empty(t *testing.T) {
	buf := &bytes.Buffer{}
	_ = WritePad4LenBlkStr(buf, "")
	b := buf.Bytes()
	length := binary.BigEndian.Uint32(b[:4])
	if length != 0 {
		t.Errorf("length = %d, want 0", length)
	}
	if len(b) != 4 {
		t.Errorf("total len = %d, want 4", len(b))
	}
}
