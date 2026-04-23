// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package gbase8s

import (
	"context"
	"database/sql/driver"
	"testing"
	"time"
)

// --- newConnector 测试 ---

// TestNewConnector_NotNil 验证 newConnector 返回非 nil 的 connector。
func TestNewConnector_NotNil(t *testing.T) {
	t.Parallel()

	cfg := &Config{}
	c := newConnector(cfg)

	if c == nil {
		t.Fatal("newConnector() returned nil")
	}
}

// TestNewConnector_CfgStored 验证 newConnector 正确保存了传入的 Config 指针。
func TestNewConnector_CfgStored(t *testing.T) {
	t.Parallel()

	cfg := &Config{}
	c := newConnector(cfg)

	if c.cfg != cfg {
		t.Errorf("newConnector() cfg = %p, want %p", c.cfg, cfg)
	}
}

// TestNewConnector_NilCfg 验证传入 nil Config 时，newConnector 仍能正常返回（不 panic）。
func TestNewConnector_NilCfg(t *testing.T) {
	t.Parallel()

	defer func() {
		if r := recover(); r != nil {
			t.Errorf("newConnector(nil) panicked: %v", r)
		}
	}()

	c := newConnector(nil)
	if c == nil {
		t.Fatal("newConnector(nil) returned nil")
	}
}

// --- Driver() 测试 ---

// TestConnector_Driver_NotNil 验证 Driver() 返回非 nil 的 driver.Driver。
func TestConnector_Driver_NotNil(t *testing.T) {
	t.Parallel()

	c := newConnector(&Config{})
	d := c.Driver()

	if d == nil {
		t.Fatal("Driver() returned nil")
	}
}

// TestConnector_Driver_IsGbase8sDriver 验证 Driver() 返回的是 *Gbase8sDriver 类型。
func TestConnector_Driver_IsGbase8sDriver(t *testing.T) {
	t.Parallel()

	c := newConnector(&Config{})
	d := c.Driver()

	if _, ok := d.(*Gbase8sDriver); !ok {
		t.Errorf("Driver() type = %T, want *Gbase8sDriver", d)
	}
}

// TestConnector_Driver_ImplementsDriverInterface 验证返回值实现了 driver.Driver 接口。
func TestConnector_Driver_ImplementsDriverInterface(t *testing.T) {
	t.Parallel()

	c := newConnector(&Config{})
	var _ driver.Driver = c.Driver() // 编译期接口断言
}

// --- Connect() 测试 ---

// TestConnector_Connect_CanceledContext 验证当 ctx 已取消时，Connect 返回错误而非挂起。
func TestConnector_Connect_CanceledContext(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithCancel(context.Background())
	cancel() // 预先取消

	c := newConnector(&Config{})
	conn, err := c.Connect(ctx)

	if err == nil {
		_ = conn.Close()
		t.Error("Connect() with canceled context: expected error, got nil")
	}
	if conn != nil {
		t.Error("Connect() with canceled context: expected nil conn, got non-nil")
	}
}

// TestConnector_Connect_DeadlineExceeded 验证连接超时时 Connect 返回错误。
func TestConnector_Connect_DeadlineExceeded(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Nanosecond)
	defer cancel()

	// 等待超时生效
	time.Sleep(1 * time.Millisecond)

	c := newConnector(&Config{})
	conn, err := c.Connect(ctx)

	if err == nil {
		_ = conn.Close()
		t.Error("Connect() with expired deadline: expected error, got nil")
	}
}

// TestConnector_Connect_NoRealDB 验证在无真实数据库时 Connect 返回错误（不 panic）。
func TestConnector_Connect_NoRealDB(t *testing.T) {
	t.Parallel()

	defer func() {
		if r := recover(); r != nil {
			t.Errorf("Connect() panicked: %v", r)
		}
	}()

	c := newConnector(&Config{})
	conn, err := c.Connect(context.Background())

	// 无真实 DB，预期返回 err；若意外成功则关闭连接并跳过
	if err == nil {
		t.Skip("Connect() succeeded (real DB available); skipping unit-level error path test")
		_ = conn.Close()
	}
	if conn != nil {
		t.Error("Connect() returned non-nil conn alongside non-nil error")
	}
}

// TestConnector_Connect_ReturnsBothNilOrConnAndErr 验证 Connect 满足"要么 conn 非 nil 且 err 为 nil，
// 要么 conn 为 nil 且 err 非 nil"的约定（符合 driver.Connector 接口语义）。
func TestConnector_Connect_ContractConnOrErr(t *testing.T) {
	t.Parallel()

	c := newConnector(&Config{})
	conn, err := c.Connect(context.Background())

	bothNil := conn == nil && err == nil
	bothNonNil := conn != nil && err != nil

	if bothNil || bothNonNil {
		t.Errorf("Connect() must return (conn, nil) or (nil, err); got conn=%v err=%v", conn, err)
	}

	if conn != nil {
		_ = conn.Close()
	}
}
