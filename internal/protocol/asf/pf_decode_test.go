// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package asf

import (
	"bytes"
	"encoding/binary"
	"errors"
	"io"
	"testing"
	"time"
)

type mockPdTransport struct {
	data    []byte
	readErr error
	offset  int
}

func (m *mockPdTransport) Write(b []byte) (int, error)   { return 0, nil }
func (m *mockPdTransport) WriteMessage(msg []byte) error { return nil }
func (m *mockPdTransport) ReadFull(buf []byte) error     { return nil }
func (m *mockPdTransport) Close() error                  { return nil }
func (m *mockPdTransport) PeekN(n int) ([]byte, error)   { return make([]byte, n), nil }
func (m *mockPdTransport) Unread(b []byte) error         { return nil }
func (m *mockPdTransport) Location() *time.Location      { return time.UTC }
func (m *mockPdTransport) IsClosed() bool                { return false }

func (m *mockPdTransport) Read(p []byte) (n int, err error) {
	if m.readErr != nil {
		return 0, m.readErr
	}
	if m.offset >= len(m.data) {
		return 0, io.EOF
	}
	n = copy(p, m.data[m.offset:])
	m.offset += n
	return n, nil
}

func (m *mockPdTransport) ReadN(n int) ([]byte, error) {
	if m.readErr != nil {
		return nil, m.readErr
	}
	if m.offset+n > len(m.data) {
		return nil, io.EOF
	}
	res := m.data[m.offset : m.offset+n]
	m.offset += n
	return res, nil
}

func buildStr(s string) []byte {
	var buf bytes.Buffer
	_ = binary.Write(&buf, binary.BigEndian, uint16(len(s)))
	buf.WriteString(s)
	return buf.Bytes()
}

func TestPFGetStrVal(t *testing.T) {
	p := &PF{}

	t.Run("success", func(t *testing.T) {
		var buf bytes.Buffer

		_ = binary.Write(&buf, binary.BigEndian, uint16(5))
		buf.WriteString("hello")

		conn := &mockPdTransport{
			data: buf.Bytes(),
		}

		val, err := p.getStrVal(conn)
		if err != nil {
			t.Fatalf("unexpected err: %v", err)
		}

		if val != "hello" {
			t.Fatalf("unexpected value: %s", val)
		}
	})

	t.Run("read length failed", func(t *testing.T) {
		conn := &mockPdTransport{
			readErr: errors.New("read len err"),
		}

		_, err := p.getStrVal(conn)
		if err == nil {
			t.Fatal("case:read length expected error")
		}
	})

	t.Run("read data failed", func(t *testing.T) {
		var buf bytes.Buffer

		_ = binary.Write(&buf, binary.BigEndian, uint16(10))
		buf.WriteString("abc")

		conn := &mockPdTransport{
			data: buf.Bytes(),
		}

		_, err := p.getStrVal(conn)
		if err == nil {
			t.Fatal("case:read data expected error")
		}
	})
}

func TestPFDecodeResp(t *testing.T) {
	p := &PF{}

	buildValidResp := func() []byte {
		var buf bytes.Buffer

		// assoc + ascBinary + protLevel
		_ = binary.Write(&buf, binary.BigEndian, uint16(1))
		_ = binary.Write(&buf, binary.BigEndian, uint16(2))
		_ = binary.Write(&buf, binary.BigEndian, uint32(3))

		// fltType
		buf.Write(buildStr("flt"))

		// ascBparms
		_ = binary.Write(&buf, binary.BigEndian, uint16(4))

		// applType fixed 12
		applType := make([]byte, FixedBlk12)
		copy(applType, []byte("go-test"))
		buf.Write(applType)

		// applVersion/applSerial/applName
		buf.Write(buildStr("1.0"))
		buf.Write(buildStr("serial"))
		buf.Write(buildStr("app"))

		// cap1 cap2 cap3
		_ = binary.Write(&buf, binary.BigEndian, uint32(11))
		_ = binary.Write(&buf, binary.BigEndian, uint32(22))
		_ = binary.Write(&buf, binary.BigEndian, uint32(33))

		// userType userID userPwd
		_ = binary.Write(&buf, binary.BigEndian, uint16(1))
		_ = binary.Write(&buf, binary.BigEndian, uint16(2))
		_ = binary.Write(&buf, binary.BigEndian, uint16(3))

		// sqlProt fixed8
		sqlProt := make([]byte, FixedBlk8)
		copy(sqlProt, []byte("sql"))
		buf.Write(sqlProt)

		_ = binary.Write(&buf, binary.BigEndian, uint32(100))

		// netProt fixed8
		netProt := make([]byte, FixedBlk8)
		copy(netProt, []byte("net"))
		buf.Write(netProt)

		_ = binary.Write(&buf, binary.BigEndian, uint32(200))

		// init response 16
		_ = binary.Write(&buf, binary.BigEndian, uint16(9))

		exception := make([]byte, 6)
		copy(exception, []byte("EXC"))
		buf.Write(exception)

		_ = binary.Write(&buf, binary.BigEndian, uint16(10))
		_ = binary.Write(&buf, binary.BigEndian, uint16(11))
		_ = binary.Write(&buf, binary.BigEndian, uint16(12))
		_ = binary.Write(&buf, binary.BigEndian, uint16(0)) // numErr

		// pinfo 14
		_ = binary.Write(&buf, binary.BigEndian, uint16(13))
		_ = binary.Write(&buf, binary.BigEndian, uint32(14))
		_ = binary.Write(&buf, binary.BigEndian, uint32(15))
		_ = binary.Write(&buf, binary.BigEndian, uint32(16))

		// nodename ctty cwd
		buf.Write(buildStr("node"))
		buf.Write(buildStr("tty"))
		buf.Write(buildStr("/tmp"))

		// umask
		_ = binary.Write(&buf, binary.BigEndian, uint16(17))
		_ = binary.Write(&buf, binary.BigEndian, uint16(4))
		_ = binary.Write(&buf, binary.BigEndian, uint32(18))

		// misc60
		_ = binary.Write(&buf, binary.BigEndian, uint16(19))
		_ = binary.Write(&buf, binary.BigEndian, uint16(20))
		_ = binary.Write(&buf, binary.BigEndian, uint32(21))
		_ = binary.Write(&buf, binary.BigEndian, uint32(22))

		// program
		buf.Write(buildStr("program"))

		// eof
		_ = binary.Write(&buf, binary.BigEndian, uint16(23))

		return buf.Bytes()
	}

	t.Run("success", func(t *testing.T) {
		conn := &mockPdTransport{
			data: buildValidResp(),
		}

		resp, err := p.DecodeResp(conn)
		if err != nil {
			t.Fatalf("unexpected err: %v", err)
		}

		if resp.Assoc != 1 {
			t.Fatalf("unexpected assoc")
		}

		if resp.ProtLevel != 3 {
			t.Fatalf("unexpected prot level")
		}

		if resp.FltType != "flt" {
			t.Fatalf("unexpected flt type")
		}

		if resp.Cap1 != 11 || resp.Cap2 != 22 || resp.Cap3 != 33 {
			t.Fatalf("unexpected cap values")
		}

		if resp.Program != "program" {
			t.Fatalf("unexpected program")
		}

		if resp.AscEof != 23 {
			t.Fatalf("unexpected eof")
		}
	})

	t.Run("read header failed", func(t *testing.T) {
		conn := &mockPdTransport{
			readErr: errors.New("header err"),
		}

		_, err := p.DecodeResp(conn)
		if err == nil {
			t.Fatal("case:read header expected error")
		}
	})

	t.Run("fltType failed", func(t *testing.T) {
		conn := &mockPdTransport{
			data: []byte{0, 1, 0, 2, 0, 0, 0, 3},
		}

		_, err := p.DecodeResp(conn)
		if err == nil {
			t.Fatal("case:fltType expected error")
		}
	})

	t.Run("server returned error", func(t *testing.T) {
		data := buildValidResp()

		// init response numErr offset
		// 粗暴修改最后两个字节为 1
		// 这里直接搜索连续的 warnings+numErr
		idx := bytes.Index(data, []byte{
			0, 12, // warnings
			0, 0, // numErr
		})

		if idx == -1 {
			t.Fatal("failed to locate numErr")
		}

		data[idx+2] = 0
		data[idx+3] = 1

		conn := &mockPdTransport{
			data: data,
		}

		_, err := p.DecodeResp(conn)
		if err == nil {
			t.Fatal("case:server expected error")
		}

	})

	t.Run("program read failed", func(t *testing.T) {
		data := buildValidResp()

		// 截断 program
		data = data[:len(data)-5]

		conn := &mockPdTransport{
			data: data,
		}

		_, err := p.DecodeResp(conn)
		if err == nil {
			t.Fatal("case:program expected error")
		}
	})

	t.Run("eof read failed", func(t *testing.T) {
		data := buildValidResp()

		// 删除最后 eof
		data = data[:len(data)-2]

		conn := &mockPdTransport{
			data: data,
		}

		_, err := p.DecodeResp(conn)
		if err == nil {
			t.Fatal("case:eof read expected error")
		}
	})
}
