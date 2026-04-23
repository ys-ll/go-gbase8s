// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package gbase8s

import (
	"context"
	"database/sql/driver"
	"errors"
	"testing"

	"github.com/maktub/go-gbase8s/internal/util"
)

func newTestConn() *Connection {
	return &Connection{
		cfg:     &Config{},
		closech: make(chan struct{}),
	}
}

// --- error() ---

func TestConnection_Error_Open(t *testing.T) {
	c := newTestConn()
	if err := c.error(); err != nil {
		t.Errorf("expected nil, got %v", err)
	}
}

func TestConnection_Error_Closed(t *testing.T) {
	c := newTestConn()
	c.closed.Store(true)
	if err := c.error(); err != ErrInvalidConn {
		t.Errorf("got %v, want ErrInvalidConn", err)
	}
}

// --- cleanup() ---

func TestConnection_Cleanup_IdempotentDoubleClosed(t *testing.T) {
	c := newTestConn()
	c.cleanup()
	c.cleanup() // 不应 panic
}

func TestConnection_Cleanup_SetsClosed(t *testing.T) {
	c := newTestConn()
	c.cleanup()
	if !c.closed.Load() {
		t.Error("expected closed=true after cleanup")
	}
}

// --- markBadConn() ---

func TestConnection_MarkBadConn_NilReceiver(t *testing.T) {
	var c *Connection
	err := c.markBadConn(ErrInvalidConn)
	if err != ErrInvalidConn {
		t.Errorf("got %v, want original err", err)
	}
}

func TestConnection_MarkBadConn_DriverError_NotTimeout(t *testing.T) {
	c := &Connection{}

	// 构造 DriverError（非 timeout）
	err := &util.DriverError{
		Kind: util.KindIO, // 只要不是 KindTimeout 就行
	}

	ret := c.markBadConn(err)

	// 应该走 PublicError 分支
	expected := util.PublicError(err)
	if ret.Error() != expected.Error() {
		t.Fatalf("got %v, want %v", ret, expected)
	}
}

func TestConnection_MarkBadConn_DriverError_Timeout(t *testing.T) {
	c := &Connection{}

	err := &util.DriverError{
		Kind: util.KindTimeout,
	}

	ret := c.markBadConn(err)

	if ret != driver.ErrBadConn {
		t.Fatalf("got %v, want driver.ErrBadConn", ret)
	}
}

func TestConnection_MarkBadConn_NormalError(t *testing.T) {
	c := &Connection{}

	err := errors.New("normal error")

	ret := c.markBadConn(err)

	if ret != driver.ErrBadConn {
		t.Fatalf("got %v, want driver.ErrBadConn", ret)
	}
}

// --- Close() ---

func TestConnection_Close_AlreadyClosed(t *testing.T) {
	c := newTestConn()
	c.closed.Store(true)
	if err := c.Close(); err != nil {
		t.Errorf("expected nil for already-closed conn, got %v", err)
	}
}

// --- Ping() ---

func TestConnection_Ping_ClosedConn(t *testing.T) {
	c := newTestConn()
	c.closed.Store(true)
	err := c.Ping(context.Background())
	if err != driver.ErrBadConn {
		t.Errorf("got %v, want ErrBadConn", err)
	}
}

// --- Prepare() ---

func TestConnection_Prepare_ClosedConn(t *testing.T) {
	c := newTestConn()
	c.closed.Store(true)
	_, err := c.Prepare("SELECT 1")
	if err != driver.ErrBadConn {
		t.Errorf("got %v, want ErrBadConn", err)
	}
}

// --- PrepareContext() ---

func TestConnection_PrepareContext_ClosedConn(t *testing.T) {
	c := newTestConn()
	c.closed.Store(true)
	_, err := c.PrepareContext(context.Background(), "SELECT 1")
	if err != driver.ErrBadConn {
		t.Errorf("got %v, want ErrBadConn", err)
	}
}

// todo
func _TestConnection_PrepareContext_CanceledCtx(t *testing.T) {
	c := newTestConn()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := c.PrepareContext(ctx, "SELECT 1")
	if err == nil {
		t.Error("expected error for canceled context")
	}
}

// --- Begin() / begin() ---

func TestConnection_Begin_ClosedConn(t *testing.T) {
	c := newTestConn()
	c.closed.Store(true)
	_, err := c.Begin()
	if err != driver.ErrBadConn {
		t.Errorf("got %v, want ErrBadConn", err)
	}
}

// --- BeginTx() ---

func TestConnection_BeginTx_ClosedConn(t *testing.T) {
	c := newTestConn()
	c.closed.Store(true)
	_, err := c.BeginTx(context.Background(), driver.TxOptions{})
	if err != driver.ErrBadConn {
		t.Errorf("got %v, want ErrBadConn", err)
	}
}

// todo
func _TestConnection_BeginTx_CanceledCtx(t *testing.T) {
	c := newTestConn()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := c.BeginTx(ctx, driver.TxOptions{})
	if err == nil {
		t.Error("expected error for canceled context")
	}
}

// --- Exec() ---

func TestConnection_Exec_ClosedConn(t *testing.T) {
	c := newTestConn()
	c.closed.Store(true)
	_, err := c.Exec("SELECT 1", nil)
	if err != driver.ErrBadConn {
		t.Errorf("got %v, want ErrBadConn", err)
	}
}

func TestConnection_Exec_WithArgs_ReturnsErrSkip(t *testing.T) {
	c := newTestConn()
	_, err := c.Exec("SELECT ?", []driver.Value{"x"})
	if err != driver.ErrSkip {
		t.Errorf("got %v, want ErrSkip", err)
	}
}

// --- ExecContext() ---

func TestConnection_ExecContext_NamedParam_ReturnsError(t *testing.T) {
	c := newTestConn()
	_, err := c.ExecContext(context.Background(), "SELECT 1", []driver.NamedValue{
		{Name: "x", Value: 1},
	})
	if err == nil {
		t.Error("expected error for named param")
	}
}

// --- Query() ---

func TestConnection_Query_AlwaysErrSkip(t *testing.T) {
	c := newTestConn()
	_, err := c.Query("SELECT 1", nil)
	if err != driver.ErrSkip {
		t.Errorf("got %v, want ErrSkip", err)
	}
}

// --- QueryContext() ---

func TestConnection_QueryContext_NamedParam_ReturnsError(t *testing.T) {
	c := newTestConn()
	_, err := c.QueryContext(context.Background(), "SELECT 1", []driver.NamedValue{
		{Name: "x", Value: 1},
	})
	if err == nil {
		t.Error("expected error for named param")
	}
}

// --- ResetSession() ---

func TestConnection_ResetSession_AlwaysNil(t *testing.T) {
	c := newTestConn()
	if err := c.ResetSession(context.Background()); err != nil {
		t.Errorf("got %v, want nil", err)
	}
}

// --- IsValid() ---

func TestConnection_IsValid_AlwaysTrue(t *testing.T) {
	c := newTestConn()
	if !c.IsValid() {
		t.Error("expected true")
	}
}

// --- exec() ---

func TestConnection_exec_ClosedConn(t *testing.T) {
	c := newTestConn()
	c.closed.Store(true)
	err := c.exec("SET LOCK MODE TO WAIT 5")
	if err != driver.ErrBadConn {
		t.Errorf("got %v, want ErrBadConn", err)
	}
}

// --- connectWithContext() ---

func TestConnection_ConnectWithContext_CanceledCtx(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	c := newTestConn()
	c.cfg = &Config{Addr: "127.0.0.1:9999"}
	err := c.connectWithContext(ctx)
	if err == nil {
		t.Error("expected error for canceled context")
	}
}

func TestConnection_ConnectWithContext_BadAddr(t *testing.T) {
	c := newTestConn()
	c.cfg = &Config{Addr: "invalid-host:9999"}
	err := c.connectWithContext(context.Background())
	if err == nil {
		t.Error("expected error for bad address")
	}
}
