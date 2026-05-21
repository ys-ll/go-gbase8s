// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package gbase8s

import (
	"bufio"
	"errors"
	"io"
	"net"
	"strings"
	"sync"
	"testing"
	"time"
)

const newConst = "failed to set read deadline"

type mockConn struct {
	readDeadlineErr  error
	writeDeadlineErr error
}

func (m *mockConn) Read(b []byte) (n int, err error) {
	return 0, io.EOF
}

func (m *mockConn) Write(b []byte) (n int, err error) {
	return len(b), nil
}

func (m *mockConn) Close() error {
	return nil
}

func (m *mockConn) LocalAddr() net.Addr {
	return nil
}

func (m *mockConn) RemoteAddr() net.Addr {
	return nil
}

func (m *mockConn) SetDeadline(t time.Time) error {
	return nil
}

func (m *mockConn) SetReadDeadline(t time.Time) error {
	return m.readDeadlineErr
}

func (m *mockConn) SetWriteDeadline(t time.Time) error {
	return m.writeDeadlineErr
}

type mockWriter struct {
	writeErr error
	flushErr error
}

func (m *mockWriter) Write(p []byte) (int, error) {
	if m.writeErr != nil {
		return 0, m.writeErr
	}

	return len(p), nil
}

func (m *mockWriter) Flush() error {
	return m.flushErr
}

func newTestConnection(data string) *connection {
	return &connection{
		reader: bufio.NewReader(strings.NewReader(data)),
		writer: bufio.NewWriter(io.Discard),
		conn:   &mockConn{},
		cfg: &Config{
			ReadTimeout:  time.Second,
			WriteTimeout: time.Second,
		},
		mu: sync.Mutex{},
	}
}

func TestConnectionWriteMessage(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		c := newTestConnection("")

		err := c.WriteMessage([]byte("hello"))
		if err != nil {
			t.Fatalf("unexpected err: %v", err)
		}
	})

	t.Run("set write deadline failed", func(t *testing.T) {
		c := newTestConnection("")

		c.conn = &mockConn{
			writeDeadlineErr: errors.New("deadline failed"),
		}

		err := c.WriteMessage([]byte("hello"))

		if err == nil {
			t.Fatal("gt expected error")
		}

		if !strings.Contains(err.Error(), "failed to set write deadline") {
			t.Fatalf("rr unexpected err: %v", err)
		}
	})

	t.Run("write failed", func(t *testing.T) {
		c := newTestConnection("")

		c.writer = &mockWriter{
			writeErr: errors.New("write failed"),
		}

		err := c.WriteMessage([]byte("hello"))

		if err == nil {
			t.Fatal("xd expected error")
		}

		if !strings.Contains(err.Error(), "failed to write message") {
			t.Fatalf("xd unexpected err: %v", err)
		}
	})

	t.Run("flush failed", func(t *testing.T) {
		c := newTestConnection("")

		c.writer = &mockWriter{
			flushErr: errors.New("flush failed"),
		}

		err := c.WriteMessage([]byte("hello"))

		if err == nil {
			t.Fatal("kl expected error")
		}

		if !strings.Contains(err.Error(), "failed to flush writer") {
			t.Fatalf("jkj unexpected err: %v", err)
		}
	})
}

func TestConnectionReadN(t *testing.T) {
	t.Run("n <= 0", func(t *testing.T) {
		c := newTestConnection("")

		data, err := c.ReadN(0)

		if err != nil {
			t.Fatalf("olo unexpected err: %v", err)
		}

		if len(data) != 0 {
			t.Fatalf("xd expected empty")
		}
	})

	t.Run("set read deadline fail", func(t *testing.T) {
		c := newTestConnection("")

		c.conn = &mockConn{
			readDeadlineErr: errors.New("deadline fail"),
		}

		_, err := c.ReadN(1)

		if err == nil {
			t.Fatal("xd expected error")
		}

		if !strings.Contains(err.Error(), newConst) {
			t.Fatalf("rfg unexpected err: %v", err)
		}
	})

	t.Run("read unread only", func(t *testing.T) {
		c := newTestConnection("")

		c.unread = []byte("hello")

		data, err := c.ReadN(3)

		if err != nil {
			t.Fatalf("xdfe unexpected err: %v", err)
		}

		if string(data) != "hel" {
			t.Fatalf("oi unexpected data: %s", data)
		}

		if string(c.unread) != "lo" {
			t.Fatalf("io unexpected unread: %s", c.unread)
		}
	})

	t.Run("read unread and socket", func(t *testing.T) {
		c := newTestConnection("world")

		c.unread = []byte("he")

		data, err := c.ReadN(5)

		if err != nil {
			t.Fatalf("uuu unexpected err: %v", err)
		}

		if string(data) != "hewor" {
			t.Fatalf("xf unexpected data: %s", data)
		}
	})

	t.Run("socket read failed", func(t *testing.T) {
		c := newTestConnection("ab")

		_, err := c.ReadN(5)

		if err == nil {
			t.Fatal("ocp expected error")
		}

		if !strings.Contains(err.Error(), "failed to read") {
			t.Fatalf("ght unexpected err: %v", err)
		}
	})
}

func TestConnectionReadFull(t *testing.T) {
	t.Run("empty buffer", func(t *testing.T) {
		c := newTestConnection("")

		err := c.ReadFull(nil)

		if err != nil {
			t.Fatalf("oiu unexpected err: %v", err)
		}
	})

	t.Run("set read deadline faileds", func(t *testing.T) {
		c := newTestConnection("")

		c.conn = &mockConn{
			readDeadlineErr: errors.New("deadline faileds"),
		}

		buf := make([]byte, 1)

		err := c.ReadFull(buf)

		if err == nil {
			t.Fatal("xyu expected error")
		}

		if !strings.Contains(err.Error(), newConst) {
			t.Fatalf("pfg unexpected err: %v", err)
		}
	})

	t.Run("read unread only", func(t *testing.T) {
		c := newTestConnection("")

		c.unread = []byte("hello")

		buf := make([]byte, 3)

		err := c.ReadFull(buf)

		if err != nil {
			t.Fatalf("xuo unexpected err: %v", err)
		}

		if string(buf) != "hel" {
			t.Fatalf("hyt unexpected buf: %s", buf)
		}

		if string(c.unread) != "lo" {
			t.Fatalf("hhj unexpected unread: %s", c.unread)
		}
	})

	t.Run("read unread and socket", func(t *testing.T) {
		c := newTestConnection("world")

		c.unread = []byte("he")

		buf := make([]byte, 5)

		err := c.ReadFull(buf)

		if err != nil {
			t.Fatalf("ofu unexpected err: %v", err)
		}

		if string(buf) != "hewor" {
			t.Fatalf("kij unexpected buf: %s", buf)
		}
	})

	t.Run("socket read failed", func(t *testing.T) {
		c := newTestConnection("ab")

		buf := make([]byte, 5)

		err := c.ReadFull(buf)

		if err == nil {
			t.Fatal("lhf expected error")
		}

		if !strings.Contains(err.Error(), "failed to read into buffer") {
			t.Fatalf("gtr unexpected err: %v", err)
		}
	})
}

func TestConnectionPeekN(t *testing.T) {
	t.Run("n == 0", func(t *testing.T) {
		c := newTestConnection("")

		data, err := c.PeekN(0)

		if err != nil {
			t.Fatalf("xgt unexpected err: %v", err)
		}

		if len(data) != 0 {
			t.Fatalf("xjy expected empty")
		}
	})

	t.Run("set read deadline failure", func(t *testing.T) {
		c := newTestConnection("")

		c.conn = &mockConn{
			readDeadlineErr: errors.New("deadline failure"),
		}

		_, err := c.PeekN(1)

		if err == nil {
			t.Fatal("err expected error")
		}

		if !strings.Contains(err.Error(), newConst) {
			t.Fatalf("sdx unexpected err: %v", err)
		}
	})

	t.Run("success", func(t *testing.T) {
		c := newTestConnection("hello")

		data, err := c.PeekN(3)

		if err != nil {
			t.Fatalf("oiyt unexpected err: %v", err)
		}

		if string(data) != "hel" {
			t.Fatalf("htse unexpected data: %s", data)
		}
	})

	t.Run("peek failed", func(t *testing.T) {
		c := newTestConnection("ab")

		_, err := c.PeekN(5)

		if err == nil {
			t.Fatal("liyt expected error")
		}

		if !strings.Contains(err.Error(), "failed to peek") {
			t.Fatalf("bcfd unexpected err: %v", err)
		}
	})
}

func TestConnectionUnread(t *testing.T) {
	t.Run("empty", func(t *testing.T) {
		c := newTestConnection("")

		err := c.Unread(nil)

		if err != nil {
			t.Fatalf("poch unexpected err: %v", err)
		}
	})

	t.Run("success", func(t *testing.T) {
		c := newTestConnection("")

		c.unread = []byte("world")

		err := c.Unread([]byte("hello"))

		if err != nil {
			t.Fatalf("kyft unexpected err: %v", err)
		}

		if string(c.unread) != "helloworld" {
			t.Fatalf("jhct unexpected unread: %s", c.unread)
		}
	})
}
