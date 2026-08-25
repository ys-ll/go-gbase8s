// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package transport

import (
	"encoding/binary"
	"errors"
	"testing"
	"time"
)

// mockTransport 模拟 Transport 接口，用于注入测试场景
type mockTransport struct {
	readNFunc    func(n int) ([]byte, error)
	readFullFunc func(buf []byte) error
	peekNFunc    func(n int) ([]byte, error)
	unreadFunc   func(b []byte) error
	writeMsgFunc func(msg []byte) error
	closeFunc    func() error
	locationFunc func() *time.Location
	isClosedFunc func() bool
}

var newhel = "hello!"

func (m *mockTransport) WriteMessage(msg []byte) error {
	if m.writeMsgFunc != nil {
		return m.writeMsgFunc(msg)
	}
	return nil
}
func (m *mockTransport) ReadN(n int) ([]byte, error) {
	if m.readNFunc != nil {
		return m.readNFunc(n)
	}
	return nil, nil
}
func (m *mockTransport) ReadFull(buf []byte) error {
	if m.readFullFunc != nil {
		return m.readFullFunc(buf)
	}
	return nil
}
func (m *mockTransport) Close() error {
	if m.closeFunc != nil {
		return m.closeFunc()
	}
	return nil
}
func (m *mockTransport) PeekN(n int) ([]byte, error) {
	if m.peekNFunc != nil {
		return m.peekNFunc(n)
	}
	return nil, nil
}
func (m *mockTransport) Unread(b []byte) error {
	if m.unreadFunc != nil {
		return m.unreadFunc(b)
	}
	return nil
}
func (m *mockTransport) Location() *time.Location {
	if m.locationFunc != nil {
		return m.locationFunc()
	}
	return time.UTC
}
func (m *mockTransport) IsClosed() bool {
	if m.isClosedFunc != nil {
		return m.isClosedFunc()
	}
	return false
}

// ---- 辅助函数：构造各种字节序列 ----
func makeLen2(length uint16) []byte {
	buf := make([]byte, 2)
	binary.BigEndian.PutUint16(buf, length)
	return buf
}
func makeLen4(length uint32) []byte {
	buf := make([]byte, 4)
	binary.BigEndian.PutUint32(buf, length)
	return buf
}

// ---- 核心测试函数 ----

func TestReadLengthPrefixedByte(t *testing.T) {
	tests := []struct {
		name       string
		isBig      bool
		readNCalls []struct {
			n    int
			data []byte
			err  error
		}
		wantBytes []byte
		wantErr   bool
	}{
		// ============ isBig = true (4字节长度) ============
		{
			name:  "big_偶数长度_成功",
			isBig: true,
			readNCalls: []struct {
				n    int
				data []byte
				err  error
			}{
				{4, makeLen4(6), nil},    // 长度为6
				{6, []byte(newhel), nil}, // 对齐长度为6（偶数，无需补齐）
			},
			wantBytes: []byte(newhel),
		},
		{
			name:  "big_奇数长度_补齐对齐",
			isBig: true,
			readNCalls: []struct {
				n    int
				data []byte
				err  error
			}{
				{4, makeLen4(7), nil},       // 长度为7（奇数）
				{8, []byte("hello!!"), nil}, // 对齐长度为8，末尾多读一个字节
			},
			wantBytes: []byte("hello!!")[:7], // 只返回前7个有效字节
		},
		{
			name:  "big_长度为0",
			isBig: true,
			readNCalls: []struct {
				n    int
				data []byte
				err  error
			}{
				{4, makeLen4(0), nil},
				{0, []byte{}, nil},
			},
			wantBytes: []byte{},
		},
		{
			name:  "big_读取长度失败",
			isBig: true,
			readNCalls: []struct {
				n    int
				data []byte
				err  error
			}{
				{4, nil, errors.New("conn broken")},
			},
			wantErr: true,
		},
		{
			name:  "big_读取内容失败",
			isBig: true,
			readNCalls: []struct {
				n    int
				data []byte
				err  error
			}{
				{4, makeLen4(10), nil},
				{10, nil, errors.New("timeout")},
			},
			wantErr: true,
		},

		// ============ isBig = false (2字节长度) ============
		{
			name:  "small_偶数长度_成功",
			isBig: false,
			readNCalls: []struct {
				n    int
				data []byte
				err  error
			}{
				{2, makeLen2(4), nil},
				{4, []byte("data"), nil},
			},
			wantBytes: []byte("data"),
		},
		{
			name:  "small_奇数长度_补齐对齐",
			isBig: false,
			readNCalls: []struct {
				n    int
				data []byte
				err  error
			}{
				{2, makeLen2(5), nil},
				{6, []byte(newhel), nil}, // 对齐到6
			},
			wantBytes: []byte(newhel)[:5],
		},
		{
			name:  "small_读取长度失败",
			isBig: false,
			readNCalls: []struct {
				n    int
				data []byte
				err  error
			}{
				{2, nil, errors.New("eof")},
			},
			wantErr: true,
		},
		{
			name:  "small_读取内容失败",
			isBig: false,
			readNCalls: []struct {
				n    int
				data []byte
				err  error
			}{
				{2, makeLen2(3), nil},
				{4, nil, errors.New("reset")},
			},
			wantErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			callIdx := 0
			mock := &mockTransport{
				readNFunc: func(n int) ([]byte, error) {
					if callIdx >= len(tc.readNCalls) {
						t.Fatalf("unexpected ReadN call #%d", callIdx)
					}
					call := tc.readNCalls[callIdx]
					if n != call.n {
						t.Errorf("ReadN arg: want %d, got %d", call.n, n)
					}
					callIdx++
					return call.data, call.err
				},
			}

			got, err := readLengthPrefixedByte(mock, tc.isBig)
			if tc.wantErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if string(got) != string(tc.wantBytes) {
				t.Errorf("bytes mismatch:\n got:  %v\n want: %v", got, tc.wantBytes)
			}
		})
	}
}

// ---- 高层封装函数的表格测试 ----

func TestReadLenPrefixedStringBy2(t *testing.T) {

	tests := []struct {
		name    string
		data    []byte
		want    string
		wantErr bool
	}{
		{"普通字符串", append(makeLen2(5), []byte(newhel)[:5]...), "hello", false},
		{"空字符串", append(makeLen2(0), []byte{}...), "", false},
		{"奇数长度补齐", append(makeLen2(3), []byte("abc!")...), "abc", false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			pos := 0
			conn := &mockTransport{
				readNFunc: func(n int) ([]byte, error) {
					chunk := tc.data[pos : pos+n]
					pos += n
					return chunk, nil
				},
			}
			got, err := ReadLenPrefixedStringBy2(conn)
			if tc.wantErr {
				if err == nil {
					t.Fatal("expected error")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestReadLenPrefixedByteBy4(t *testing.T) {
	tests := []struct {
		name    string
		data    []byte
		want    []byte
		wantErr bool
	}{
		{"普通字节流", append(makeLen4(6), []byte("gbase!")...), []byte("gbase!"), false},
		{"空字节流", append(makeLen4(0), []byte{}...), []byte{}, false},
		{"奇数补齐", append(makeLen4(3), []byte("123!")...), []byte("123"), false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			pos := 0
			conn := &mockTransport{
				readNFunc: func(n int) ([]byte, error) {
					chunk := tc.data[pos : pos+n]
					pos += n
					return chunk, nil
				},
			}
			got, err := ReadLenPrefixedByteBy4(conn)
			if tc.wantErr {
				if err == nil {
					t.Fatal("expected error")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if string(got) != string(tc.want) {
				t.Errorf("got %v, want %v", got, tc.want)
			}
		})
	}
}
