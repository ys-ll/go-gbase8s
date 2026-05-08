// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package gbase8s

import (
	"bufio"
	"errors"
	"io"
	"net"
	"testing"
	"time"
)

// 辅助函数：创建一个测试用的 connection 实例以及与之相连的对端连接
// 返回: *connection (客户端), net.Conn (对端，用于模拟服务端), 清理函数
func newTestConnection(t *testing.T) (*connection, net.Conn, func()) {
	_ = t
	client, server := net.Pipe()
	cfg := &Config{
		ReadTimeout:  500 * time.Millisecond,
		WriteTimeout: 500 * time.Millisecond,
	}
	conn := &connection{
		conn:   client,
		reader: bufio.NewReader(client),
		writer: bufio.NewWriter(client),
		cfg:    cfg,
		unread: nil,
	}
	cleanup := func() {
		client.Close()
		server.Close()
	}
	return conn, server, cleanup
}

// 测试 WriteMessage 成功发送
func TestWriteMessage_Success(t *testing.T) {
	conn, server, cleanup := newTestConnection(t)
	defer cleanup()

	msg := []byte("hello world")
	errCh := make(chan error, 1)
	go func() {
		// 从对端读取数据并验证
		buf := make([]byte, len(msg))
		_, err := io.ReadFull(server, buf)
		if err != nil {
			errCh <- err
			return
		}
		if string(buf) != string(msg) {
			errCh <- errors.New("data mismatch")
			return
		}
		errCh <- nil
	}()

	err := conn.WriteMessage(msg)
	if err != nil {
		t.Fatalf("WriteMessage failed: %v", err)
	}
	if err := <-errCh; err != nil {
		t.Fatalf("server read error: %v", err)
	}
}

// 测试 WriteMessage 写超时
func TestWriteMessage_Timeout(t *testing.T) {
	conn, server, cleanup := newTestConnection(t)
	defer cleanup()
	// 设置极短的写超时，并且对端不读取，导致写入阻塞超时
	conn.cfg.WriteTimeout = 1 * time.Millisecond
	msg := []byte("hello")

	// 不启动 goroutine 读取 server，写入会阻塞直到超时
	err := conn.WriteMessage(msg)
	if err == nil {
		t.Fatal("expected timeout error, got nil")
	}
	// 清理 server 上的挂起数据，避免 goroutine 泄漏
	go io.Copy(io.Discard, server)
}

// 测试 WriteMessage 底层写错误（模拟连接关闭）
func TestWriteMessage_WriteError(t *testing.T) {
	conn, server, cleanup := newTestConnection(t)
	// 立即关闭 server，使 client 写入失败
	server.Close()
	defer cleanup()

	msg := []byte("hello")
	err := conn.WriteMessage(msg)
	if err == nil {
		t.Fatal("expected write error, got nil")
	}
}

// 测试 ReadN 基本功能（无 unread 数据）
func TestReadN_Basic(t *testing.T) {
	conn, server, cleanup := newTestConnection(t)
	defer cleanup()

	data := []byte("abcdefghij")
	// 预写入数据到对端
	go func() {
		_, err := server.Write(data)
		if err != nil {
			t.Errorf("server write error: %v", err)
		}
	}()

	// 读取 5 个字节
	n := 5
	result, err := conn.ReadN(n)
	if err != nil {
		t.Fatalf("ReadN failed: %v", err)
	}
	if string(result) != string(data[:n]) {
		t.Errorf("expected %q, got %q", data[:n], result)
	}

	// 读取剩余字节
	remaining := len(data) - n
	result2, err := conn.ReadN(remaining)
	if err != nil {
		t.Fatalf("ReadN second call failed: %v", err)
	}
	if string(result2) != string(data[n:]) {
		t.Errorf("expected %q, got %q", data[n:], result2)
	}
}

// 测试 ReadN 与 Unread 交互
func TestReadN_WithUnread(t *testing.T) {
	conn, server, cleanup := newTestConnection(t)
	defer cleanup()

	// 先退回一些数据
	unreadData := []byte("xyz")
	err := conn.Unread(unreadData)
	if err != nil {
		t.Fatalf("Unread failed: %v", err)
	}

	// 再从对端写入一些数据
	serverData := []byte("abcde")
	go func() {
		_, err := server.Write(serverData)
		if err != nil {
			t.Errorf("server write error: %v", err)
		}
	}()

	// 读取 5 个字节，应该先读到 unread 中的 3 个，再读到 server 的前 2 个
	result, err := conn.ReadN(5)
	if err != nil {
		t.Fatalf("ReadN failed: %v", err)
	}
	expected := "xyzab"
	if string(result) != expected {
		t.Errorf("expected %q, got %q", expected, result)
	}

	// 再读剩余 server 数据
	result2, err := conn.ReadN(3) // server 还有 "cde"
	if err != nil {
		t.Fatalf("ReadN second call failed: %v", err)
	}
	if string(result2) != "cde" {
		t.Errorf("expected %q, got %q", "cde", result2)
	}
}

// 测试 ReadN 参数 n <= 0
func TestReadN_ZeroOrNegative(t *testing.T) {
	conn, _, cleanup := newTestConnection(t)
	defer cleanup()

	result, err := conn.ReadN(0)
	if err != nil {
		t.Fatalf("ReadN(0) failed: %v", err)
	}
	if len(result) != 0 {
		t.Errorf("expected empty slice, got %v", result)
	}

	result, err = conn.ReadN(-5)
	if err != nil {
		t.Fatalf("ReadN(-5) failed: %v", err)
	}
	if len(result) != 0 {
		t.Errorf("expected empty slice, got %v", result)
	}
}

// 测试 ReadN 读取错误（连接关闭）
func TestReadN_Error(t *testing.T) {
	conn, server, cleanup := newTestConnection(t)
	server.Close() // 关闭对端，导致读取失败
	defer cleanup()

	_, err := conn.ReadN(10)
	if err == nil {
		t.Fatal("expected read error, got nil")
	}
}

// 测试 ReadN 超时
func TestReadN_Timeout(t *testing.T) {
	conn, _, cleanup := newTestConnection(t)
	defer cleanup()
	conn.cfg.ReadTimeout = 10 * time.Millisecond

	// 没有对端写入数据，读取应该超时
	_, err := conn.ReadN(100)
	if err == nil {
		t.Fatal("expected timeout error, got nil")
	}
}

// 测试 ReadFull 基本功能（无 unread）
func TestReadFull_Basic(t *testing.T) {
	conn, server, cleanup := newTestConnection(t)
	defer cleanup()

	data := []byte("hello world")
	go func() {
		_, err := server.Write(data)
		if err != nil {
			t.Errorf("server write error: %v", err)
		}
	}()

	buf := make([]byte, len(data))
	err := conn.ReadFull(buf)
	if err != nil {
		t.Fatalf("ReadFull failed: %v", err)
	}
	if string(buf) != string(data) {
		t.Errorf("expected %q, got %q", data, buf)
	}
}

// 测试 ReadFull 与 Unread 交互
func TestReadFull_WithUnread(t *testing.T) {
	conn, server, cleanup := newTestConnection(t)
	defer cleanup()

	unreadData := []byte("pre")
	err := conn.Unread(unreadData)
	if err != nil {
		t.Fatalf("Unread failed: %v", err)
	}

	serverData := []byte("fixed")
	go func() {
		_, err := server.Write(serverData)
		if err != nil {
			t.Errorf("server write error: %v", err)
		}
	}()

	buf := make([]byte, len(unreadData)+len(serverData))
	err = conn.ReadFull(buf)
	if err != nil {
		t.Fatalf("ReadFull failed: %v", err)
	}
	expected := "prefixed"
	if string(buf) != expected {
		t.Errorf("expected %q, got %q", expected, buf)
	}
}

// 测试 ReadFull 空缓冲区
func TestReadFull_EmptyBuffer(t *testing.T) {
	conn, _, cleanup := newTestConnection(t)
	defer cleanup()

	err := conn.ReadFull([]byte{})
	if err != nil {
		t.Fatalf("ReadFull with empty buffer failed: %v", err)
	}
}

// 测试 ReadFull 读取错误
func TestReadFull_Error(t *testing.T) {
	conn, server, cleanup := newTestConnection(t)
	server.Close()
	defer cleanup()

	buf := make([]byte, 10)
	err := conn.ReadFull(buf)
	if err == nil {
		t.Fatal("expected read error, got nil")
	}
}

// 测试 ReadFull 超时
func TestReadFull_Timeout(t *testing.T) {
	conn, _, cleanup := newTestConnection(t)
	defer cleanup()
	conn.cfg.ReadTimeout = 10 * time.Millisecond

	buf := make([]byte, 100)
	err := conn.ReadFull(buf)
	if err == nil {
		t.Fatal("expected timeout error, got nil")
	}
}

// 测试 PeekN 基本功能
func TestPeekN_Basic(t *testing.T) {
	conn, server, cleanup := newTestConnection(t)
	defer cleanup()

	data := []byte("peek me")
	go func() {
		_, err := server.Write(data)
		if err != nil {
			t.Errorf("server write error: %v", err)
		}
	}()

	// 等待数据到达
	time.Sleep(50 * time.Millisecond)

	peeked, err := conn.PeekN(4)
	if err != nil {
		t.Fatalf("PeekN failed: %v", err)
	}
	if string(peeked) != "peek" {
		t.Errorf("expected %q, got %q", "peek", peeked)
	}

	// 再次 Peek 应该看到相同数据（未被消耗）
	peeked2, err := conn.PeekN(4)
	if err != nil {
		t.Fatalf("second PeekN failed: %v", err)
	}
	if string(peeked2) != "peek" {
		t.Errorf("expected %q, got %q", "peek", peeked2)
	}

	// 实际读取数据，验证 Peek 没有消耗
	readBuf := make([]byte, len(data))
	err = conn.ReadFull(readBuf)
	if err != nil {
		t.Fatalf("ReadFull failed: %v", err)
	}
	if string(readBuf) != string(data) {
		t.Errorf("expected %q, got %q", data, readBuf)
	}
}

// 测试 PeekN 参数 n=0
func TestPeekN_Zero(t *testing.T) {
	conn, _, cleanup := newTestConnection(t)
	defer cleanup()

	peeked, err := conn.PeekN(0)
	if err != nil {
		t.Fatalf("PeekN(0) failed: %v", err)
	}
	if len(peeked) != 0 {
		t.Errorf("expected empty slice, got %v", peeked)
	}
}

// 测试 PeekN 错误（peek 超过可用数据）
func TestPeekN_Error(t *testing.T) {
	conn, server, cleanup := newTestConnection(t)
	defer cleanup()

	// 只写入少量数据
	go func() {
		_, err := server.Write([]byte("small"))
		if err != nil {
			t.Errorf("server write error: %v", err)
		}
	}()

	time.Sleep(50 * time.Millisecond)

	// 尝试 peek 更多字节，应该返回错误（bufio.Reader 会返回 ErrBufferFull 或 EOF）
	_, err := conn.PeekN(100)
	if err == nil {
		t.Fatal("expected peek error, got nil")
	}
}

// 测试 Unread 基本功能
func TestUnread_Basic(t *testing.T) {
	conn, _, cleanup := newTestConnection(t)
	defer cleanup()

	data := []byte("back")
	err := conn.Unread(data)
	if err != nil {
		t.Fatalf("Unread failed: %v", err)
	}

	// 读取应该返回退回的数据
	read, err := conn.ReadN(len(data))
	if err != nil {
		t.Fatalf("ReadN after Unread failed: %v", err)
	}
	if string(read) != string(data) {
		t.Errorf("expected %q, got %q", data, read)
	}
}

// 测试多次 Unread，顺序应为 LIFO? 注意代码中 unread = append(b, c.unread...)，所以新退回的数据在前面。
func TestUnread_Multiple(t *testing.T) {
	conn, _, cleanup := newTestConnection(t)
	defer cleanup()

	err := conn.Unread([]byte("first"))
	if err != nil {
		t.Fatalf("first Unread failed: %v", err)
	}
	err = conn.Unread([]byte("second"))
	if err != nil {
		t.Fatalf("second Unread failed: %v", err)
	}

	// 预期读取顺序：second 在前，first 在后
	read, err := conn.ReadN(11) // "second" + "first" = 6+5=11? 实际 "second" 6字节，"first" 5字节
	if err != nil {
		t.Fatalf("ReadN after multiple Unread failed: %v", err)
	}
	expected := "secondfirst"
	if string(read) != expected {
		t.Errorf("expected %q, got %q", expected, read)
	}
}

// 测试 Unread 空切片或 nil
func TestUnread_Empty(t *testing.T) {
	conn, _, cleanup := newTestConnection(t)
	defer cleanup()

	err := conn.Unread([]byte{})
	if err != nil {
		t.Fatalf("Unread with empty slice failed: %v", err)
	}
	err = conn.Unread(nil)
	if err != nil {
		t.Fatalf("Unread with nil failed: %v", err)
	}
}
