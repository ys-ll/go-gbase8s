// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package util

import (
	"encoding/binary"
	"errors"
	"testing"
)

// --- mock Transport ---

type mockTransport struct {
	data    []byte // 待读取的字节流
	readErr error  // ReadN 返回的错误
}

func (m *mockTransport) ReadN(n int) ([]byte, error) {
	if m.readErr != nil {
		return nil, m.readErr
	}
	if len(m.data) < n {
		return nil, errors.New("not enough data")
	}
	b := m.data[:n]
	m.data = m.data[n:]
	return b, nil
}

func (m *mockTransport) ReadFull(buf []byte) error     { return nil }
func (m *mockTransport) WriteMessage(msg []byte) error { return nil }
func (m *mockTransport) Close() error                  { return nil }
func (m *mockTransport) PeekN(n int) ([]byte, error)   { return nil, nil }
func (m *mockTransport) Unread(b []byte) error         { return nil }

// newMockWith2ByteLen 构造带 2 字节长度前缀的字节流（大端），并在末尾添加内容。
func newMockWith2ByteLen(content []byte) *mockTransport {
	// 长度字段
	lenBuf := make([]byte, 2)
	binary.BigEndian.PutUint16(lenBuf, uint16(len(content)))

	// 如果内容长度是奇数，payload 需要补一个 0 字节
	payload := content
	if len(content)%2 != 0 {
		payload = append(append([]byte{}, content...), 0)
	}

	data := append(lenBuf, payload...)
	return &mockTransport{data: data}
}

// newMockWith4ByteLen 构造带 4 字节长度前缀的字节流（大端）。
func newMockWith4ByteLen(content []byte) *mockTransport {
	lenBuf := make([]byte, 4)
	binary.BigEndian.PutUint32(lenBuf, uint32(len(content)))

	payload := content
	if len(content)%2 != 0 {
		payload = append(append([]byte{}, content...), 0)
	}

	data := append(lenBuf, payload...)
	return &mockTransport{data: data}
}

// --- ReadLengthPrefixedByte (isBig=false) ---

func TestReadLengthPrefixedByte_2Byte_Even(t *testing.T) {
	content := []byte("hello!") // 6 字节，偶数
	m := newMockWith2ByteLen(content)
	got, err := ReadLengthPrefixedByte(m, false)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if string(got) != "hello!" {
		t.Errorf("got %q, want hello!", string(got))
	}
}

func TestReadLengthPrefixedByte_2Byte_Odd(t *testing.T) {
	content := []byte("hello") // 5 字节，奇数，需要补齐
	m := newMockWith2ByteLen(content)
	got, err := ReadLengthPrefixedByte(m, false)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if string(got) != "hello" {
		t.Errorf("got %q, want hello", string(got))
	}
}

func TestReadLengthPrefixedByte_2Byte_Empty(t *testing.T) {
	content := []byte{}
	m := newMockWith2ByteLen(content)
	got, err := ReadLengthPrefixedByte(m, false)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(got) != 0 {
		t.Errorf("got %q, want empty", got)
	}
}

func TestReadLengthPrefixedByte_2Byte_ReadLenError(t *testing.T) {
	m := &mockTransport{readErr: errors.New("io error")}
	_, err := ReadLengthPrefixedByte(m, false)
	if err == nil {
		t.Error("expected error for ReadN failure on length")
	}
}

func TestReadLengthPrefixedByte_2Byte_ReadContentError(t *testing.T) {
	// 只提供长度字节，内容字节不足
	lenBuf := make([]byte, 2)
	binary.BigEndian.PutUint16(lenBuf, 4)
	m := &mockTransport{data: lenBuf} // 没有内容
	_, err := ReadLengthPrefixedByte(m, false)
	if err == nil {
		t.Error("expected error for ReadN failure on content")
	}
}

// --- ReadLengthPrefixedByte (isBig=true) ---

func TestReadLengthPrefixedByte_4Byte_Even(t *testing.T) {
	content := []byte("gbase8s!") // 8 字节
	m := newMockWith4ByteLen(content)
	got, err := ReadLengthPrefixedByte(m, true)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if string(got) != "gbase8s!" {
		t.Errorf("got %q, want gbase8s!", string(got))
	}
}

func TestReadLengthPrefixedByte_4Byte_Odd(t *testing.T) {
	content := []byte("odd") // 3 字节，奇数
	m := newMockWith4ByteLen(content)
	got, err := ReadLengthPrefixedByte(m, true)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if string(got) != "odd" {
		t.Errorf("got %q, want odd", string(got))
	}
}

func TestReadLengthPrefixedByte_4Byte_ReadLenError(t *testing.T) {
	m := &mockTransport{readErr: errors.New("io error")}
	_, err := ReadLengthPrefixedByte(m, true)
	if err == nil {
		t.Error("expected error for ReadN failure on length")
	}
}

func TestReadLengthPrefixedByte_4Byte_ReadContentError(t *testing.T) {
	lenBuf := make([]byte, 4)
	binary.BigEndian.PutUint32(lenBuf, 6)
	m := &mockTransport{data: lenBuf} // 没有内容
	_, err := ReadLengthPrefixedByte(m, true)
	if err == nil {
		t.Error("expected error for ReadN failure on content")
	}
}

// --- ReadLenPrefixedStringBy2 ---

func TestReadLenPrefixedStringBy2_Normal(t *testing.T) {
	content := []byte("hello")
	m := newMockWith2ByteLen(content)
	got, err := ReadLenPrefixedStringBy2(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "hello" {
		t.Errorf("got %q, want hello", got)
	}
}

func TestReadLenPrefixedStringBy2_Empty(t *testing.T) {
	m := newMockWith2ByteLen([]byte{})
	got, err := ReadLenPrefixedStringBy2(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "" {
		t.Errorf("got %q, want empty", got)
	}
}

func TestReadLenPrefixedStringBy2_Error(t *testing.T) {
	m := &mockTransport{readErr: errors.New("fail")}
	_, err := ReadLenPrefixedStringBy2(m)
	if err == nil {
		t.Error("expected error")
	}
}

// --- ReadLenPrefixedByteBy4 ---

func TestReadLenPrefixedByteBy4_Normal(t *testing.T) {
	content := []byte{0x01, 0x02, 0x03, 0x04}
	m := newMockWith4ByteLen(content)
	got, err := ReadLenPrefixedByteBy4(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(got) != 4 || got[0] != 0x01 {
		t.Errorf("got %v", got)
	}
}

func TestReadLenPrefixedByteBy4_Error(t *testing.T) {
	m := &mockTransport{readErr: errors.New("fail")}
	_, err := ReadLenPrefixedByteBy4(m)
	if err == nil {
		t.Error("expected error")
	}
}
