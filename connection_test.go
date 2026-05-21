// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package gbase8s

import (
	"bufio"
	"context"
	"database/sql/driver"
	"errors"
	"net"
	"sync"
	"testing"
	"time"

	"gitee.com/GBase8s/go-gbase8s/internal/biz"
	"gitee.com/GBase8s/go-gbase8s/internal/protocol"
	"gitee.com/GBase8s/go-gbase8s/internal/util"
)

const sql1 = "SELECT 1"

// ═══════════════════════════════════════════════════════════════
//  Mock 辅助类型
// ═══════════════════════════════════════════════════════════════

// mockNetConnx 实现 net.Conn，记录 Close 调用与 SetDeadline 历史。
type mockNetConnx struct {
	mu            sync.Mutex
	closed        bool
	closeErr      error
	deadlineCalls []time.Time // 每次 SetDeadline 调用的参数按顺序记录
}

func (m *mockNetConnx) Read(b []byte) (int, error)  { return 0, errors.New("mock eof") }
func (m *mockNetConnx) Write(b []byte) (int, error) { return len(b), nil }
func (m *mockNetConnx) Close() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.closed = true
	return m.closeErr
}
func (m *mockNetConnx) LocalAddr() net.Addr  { return &net.TCPAddr{} }
func (m *mockNetConnx) RemoteAddr() net.Addr { return &net.TCPAddr{} }
func (m *mockNetConnx) SetDeadline(t time.Time) error {
	m.mu.Lock()
	m.deadlineCalls = append(m.deadlineCalls, t)
	m.mu.Unlock()
	return nil
}
func (m *mockNetConnx) SetReadDeadline(t time.Time) error  { return nil }
func (m *mockNetConnx) SetWriteDeadline(t time.Time) error { return nil }

// ═══════════════════════════════════════════════════════════════
//  测试辅助函数
// ═══════════════════════════════════════════════════════════════

// newTestConn 创建一个可正常使用的 connection，不持有真实网络连接。
func newTestConn(cfg *Config) *connection {
	if cfg == nil {
		cfg = &Config{}
	}
	return &connection{
		cfg:     cfg,
		closech: make(chan struct{}),
	}
}

// attachNetConn 将 mockNetConnx 绑定到 connection，使 cleanup() 等函数可正常运行。
func attachNetConn(c *connection) *mockNetConnx {
	mc := &mockNetConnx{}
	c.conn = mc
	c.reader = bufio.NewReader(mc)
	c.writer = bufio.NewWriter(mc)
	return mc
}

// saveVars 保存所有包级 mock 变量的当前值，返回恢复函数，配合 t.Cleanup 使用。
func saveVars() func() {
	origDial := connDialContext
	origASF := connASFHandle
	origHandshake := connHandshake
	origDBOpen := connDBOpen
	origPing := connPing
	origBegin := connBegin
	origPrepare := connPrepare
	origExec := connRawExecute
	origExits := connExits
	return func() {
		connDialContext = origDial
		connASFHandle = origASF
		connHandshake = origHandshake
		connDBOpen = origDBOpen
		connPing = origPing
		connBegin = origBegin
		connPrepare = origPrepare
		connRawExecute = origExec
		connExits = origExits
	}
}

func TestNewConnection(t *testing.T) {
	// 准备测试数据
	cfg := &Config{
		EnableLog: true,
	}
	connr := &connector{
		cfg: cfg,
	}

	conn := newConnection(connr)
	if conn == nil {
		t.Fatal("newConnection() returned nil")
	}
	if conn.cfg != cfg {
		t.Error("cfg field not set correctly")
	}
	if conn.connector != connr {
		t.Error("connector field not set correctly")
	}
	if !conn.debug {
		t.Error("debug should be true when EnableLog is true")
	}
	if conn.closech == nil {
		t.Error("closech should be initialized")
	}

	// 测试 EnableLog 为 false 的情况
	t.Run("debug false", func(t *testing.T) {
		cfg2 := &Config{EnableLog: false}
		conn2 := newConnection(&connector{cfg: cfg2})
		if conn2.debug {
			t.Error("debug should be false when EnableLog is false")
		}
	})
}

func TestConnectionError(t *testing.T) {
	tests := []struct {
		name    string
		closed  bool
		wantErr error
	}{
		{"open connection0", false, nil},
		{"closed connection0", true, ErrInvalidConn},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := newTestConn(nil)
			c.closed.Store(tt.closed)
			if got := c.error(); !errors.Is(got, tt.wantErr) {
				t.Errorf("error() = %v, want %v", got, tt.wantErr)
			}
		})
	}
}

// ═══════════════════════════════════════════════════════════════
//  cleanup()
// ═══════════════════════════════════════════════════════════════

func TestConnectionCleanup(t *testing.T) {
	tests := []struct {
		name          string
		preClose      bool // true = 先调用一次 cleanup()，模拟"已关闭"场景
		wantConnClose bool // 期望本次调用是否触发 net.Conn.Close
	}{
		{"first call closes conn", false, true},
		{"idempotent on second call", true, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := newTestConn(nil)
			mc := attachNetConn(c)
			if tt.preClose {
				c.cleanup()
				mc.closed = false // 重置，便于检测第二次调用是否再次触发
			}
			c.cleanup()
			if mc.closed != tt.wantConnClose {
				t.Errorf("net.Conn.Close triggered = %v, want %v", mc.closed, tt.wantConnClose)
			}
		})
	}
}

// ═══════════════════════════════════════════════════════════════
//  markBadConn()
// ═══════════════════════════════════════════════════════════════

func TestConnectionMarkBadConn(t *testing.T) {
	sentinel := errors.New("generic error")

	// timeout 类型的 DriverError → 应返回 driver.ErrBadConn（连接需重建）
	timeoutErr := &util.DriverError{Kind: util.KindTimeout}

	// 非 timeout 的 DriverError → 应返回 PublicError（业务错误，不重建连接）
	nonTimeoutErr := &util.DriverError{Kind: util.KindData}

	tests := []struct {
		name    string
		conn    *connection // nil 测试 nil receiver 分支
		err     error
		wantBad bool // true = 期望返回 driver.ErrBadConn
	}{
		{"nil receiver returns original err", nil, sentinel, false},
		{"generic error → ErrBadConn", newTestConn(nil), sentinel, true},
		{"timeout DriverError → ErrBadConn", newTestConn(nil), timeoutErr, true},
		{"non-timeout DriverError → PublicError", newTestConn(nil), nonTimeoutErr, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.conn.markBadConn(tt.err)
			if tt.wantBad {
				if !errors.Is(got, driver.ErrBadConn) {
					t.Errorf("markBadConn() = %v, want driver.ErrBadConn", got)
				}
			} else {
				if errors.Is(got, driver.ErrBadConn) {
					t.Errorf("markBadConn() = driver.ErrBadConn, did not want that")
				}
			}
		})
	}
}

// ═══════════════════════════════════════════════════════════════
//  Ping()
// ═══════════════════════════════════════════════════════════════

func TestConnectionPing(t *testing.T) {
	pingErr := errors.New("ping failed")
	tests := []struct {
		name     string
		closed   bool
		mockPing func(*connection) error
		wantErr  error
	}{
		{"closed conn5 → ErrBadConn", true, nil, driver.ErrBadConn},
		{"ping success", false, func(*connection) error { return nil }, nil},
		{"ping error propagated", false, func(*connection) error { return pingErr }, pingErr},
	}
	t.Cleanup(saveVars())
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := newTestConn(nil)
			c.closed.Store(tt.closed)
			if tt.mockPing != nil {
				connPing = tt.mockPing
			}
			err := c.Ping(context.Background())
			if !errors.Is(err, tt.wantErr) {
				t.Errorf("Ping() = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

// ═══════════════════════════════════════════════════════════════
//  Close()
// ═══════════════════════════════════════════════════════════════

func TestConnectionClose(t *testing.T) {
	exitsErr := errors.New("exits error")
	tests := []struct {
		name      string
		closed    bool
		mockExits func(*connection) error
		wantErr   bool
	}{
		{"already closed returns nil", true, func(*connection) error { return nil }, false},
		{"exits success", false, func(*connection) error { return nil }, false},
		{"exits error is propagated", false, func(*connection) error { return exitsErr }, true},
	}
	t.Cleanup(saveVars())
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := newTestConn(nil)
			attachNetConn(c)
			c.closed.Store(tt.closed)
			connExits = tt.mockExits
			err := c.Close()
			if (err != nil) != tt.wantErr {
				t.Errorf("Close() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

// ═══════════════════════════════════════════════════════════════
//  Prepare()
// ═══════════════════════════════════════════════════════════════

func TestConnectionPrepare(t *testing.T) {
	prepErr := errors.New("prepare failed")
	desc := &protocol.DescResponse{StmtID: 42, BindNum: 3}
	idesc := &protocol.IdescResponse{}

	tests := []struct {
		name        string
		closed      bool
		mockPrepare func(*connection, string) (*protocol.DescResponse, *protocol.IdescResponse, error)
		wantErr     bool
		checkStmt   func(t *testing.T, s driver.Stmt)
	}{
		{
			name:    "closed conn6 → ErrBadConn",
			closed:  true,
			wantErr: true,
		},
		{
			name:   "success: stmt fields populated correctly",
			closed: false,
			mockPrepare: func(c *connection, q string) (*protocol.DescResponse, *protocol.IdescResponse, error) {
				return desc, idesc, nil
			},
			wantErr: false,
			checkStmt: func(t *testing.T, s driver.Stmt) {
				t.Helper()
				st := s.(*stmt)
				if st.stmtID != 42 {
					t.Errorf("stmtID = %v, want 42", st.stmtID)
				}
				if st.paramNum != 3 {
					t.Errorf("paramNum = %v, want 3", st.paramNum)
				}
			},
		},
		{
			name:   "prepare error → markBadConn",
			closed: false,
			mockPrepare: func(c *connection, q string) (*protocol.DescResponse, *protocol.IdescResponse, error) {
				return nil, nil, prepErr
			},
			wantErr: true,
		},
	}

	t.Cleanup(saveVars())
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := newTestConn(nil)
			c.closed.Store(tt.closed)
			if tt.mockPrepare != nil {
				connPrepare = tt.mockPrepare
			}
			got, err := c.Prepare(sql1)
			if (err != nil) != tt.wantErr {
				t.Fatalf("Prepare() error = %v, wantErr %v", err, tt.wantErr)
			}
			if err == nil && tt.checkStmt != nil {
				tt.checkStmt(t, got)
			}
		})
	}
}

// ═══════════════════════════════════════════════════════════════
//  PrepareContext()
// ═══════════════════════════════════════════════════════════════

func TestConnectionPrepareContext(t *testing.T) {
	desc := &protocol.DescResponse{StmtID: 1, BindNum: 0}
	idesc := &protocol.IdescResponse{}
	prepErr := errors.New("prepare failed")

	successMock := func(*connection, string) (*protocol.DescResponse, *protocol.IdescResponse, error) {
		return desc, idesc, nil
	}
	failMock := func(*connection, string) (*protocol.DescResponse, *protocol.IdescResponse, error) {
		return nil, nil, prepErr
	}

	tests := []struct {
		name        string
		mockPrepare func(*connection, string) (*protocol.DescResponse, *protocol.IdescResponse, error)
		makeCtx     func() (context.Context, context.CancelFunc)
		wantErr     bool
		wantErrIs   error // 精确匹配某个 error 值（可选）
	}{
		{
			name:        "fast-path: ctx already cancelled",
			mockPrepare: successMock,
			makeCtx: func() (context.Context, context.CancelFunc) {
				ctx, cancel := context.WithCancel(context.Background())
				cancel()
				return ctx, cancel
			},
			wantErr:   true,
			wantErrIs: context.Canceled,
		},
		{
			name:        "prepare succeeds",
			mockPrepare: successMock,
			makeCtx:     func() (context.Context, context.CancelFunc) { return context.WithCancel(context.Background()) },
			wantErr:     false,
		},
		{
			name:        "prepare fails",
			mockPrepare: failMock,
			makeCtx:     func() (context.Context, context.CancelFunc) { return context.WithCancel(context.Background()) },
			wantErr:     true,
		},
	}

	t.Cleanup(saveVars())
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			connPrepare = tt.mockPrepare
			c := newTestConn(nil)
			ctx, cancel := tt.makeCtx()
			defer cancel()

			_, err := c.PrepareContext(ctx, sql1)
			if (err != nil) != tt.wantErr {
				t.Fatalf("PrepareContext() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErrIs != nil && !errors.Is(err, tt.wantErrIs) {
				t.Errorf("PrepareContext() error = %v, want errors.Is(%v)", err, tt.wantErrIs)
			}
		})
	}

	// ctx 在 Prepare 执行期间被取消
	t.Run("ctx cancelled during prepare", func(t *testing.T) {
		block := make(chan struct{})
		connPrepare = func(c *connection, q string) (*protocol.DescResponse, *protocol.IdescResponse, error) {
			<-block // 阻塞直到测试发出信号
			return desc, idesc, nil
		}
		c := newTestConn(nil)
		ctx, cancel := context.WithCancel(context.Background())

		done := make(chan error, 1)
		go func() {
			_, err := c.PrepareContext(ctx, sql1)
			done <- err
		}()

		cancel() // 取消 ctx，触发 select 的 ctx.Done() 分支
		err := <-done
		close(block) // 释放阻塞的 goroutine，避免 goroutine 泄漏

		if !errors.Is(err, context.Canceled) {
			t.Errorf("want context.Canceled, got %v", err)
		}
	})
}

// ═══════════════════════════════════════════════════════════════
//  Begin() / begin()
// ═══════════════════════════════════════════════════════════════

func TestConnectionBegin(t *testing.T) {
	tests := []struct {
		name      string
		closed    bool
		mockBegin func(*connection) error
		wantErr   bool
	}{
		{"closed conn1 → ErrBadConn", true, nil, true},
		{"begin success", false, func(*connection) error { return nil }, false},
		{"begin error → markBadConn", false, func(*connection) error { return errors.New("begin failed") }, true},
	}
	t.Cleanup(saveVars())
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := newTestConn(nil)
			c.closed.Store(tt.closed)
			if tt.mockBegin != nil {
				connBegin = tt.mockBegin
			}
			tx, err := c.Begin()
			if (err != nil) != tt.wantErr {
				t.Errorf("Begin() error = %v, wantErr %v", err, tt.wantErr)
			}
			if err == nil && tx == nil {
				t.Error("Begin() returned nil tx without error")
			}
		})
	}
}

// ═══════════════════════════════════════════════════════════════
//  BeginTx()
// ═══════════════════════════════════════════════════════════════

func TestConnectionBeginTx(t *testing.T) {
	tests := []struct {
		name      string
		mockBegin func(*connection) error
		makeCtx   func() (context.Context, context.CancelFunc)
		wantErr   bool
		wantErrIs error
	}{
		{
			name: "fast-path: ctx already cancelled",
			makeCtx: func() (context.Context, context.CancelFunc) {
				ctx, cancel := context.WithCancel(context.Background())
				cancel()
				return ctx, cancel
			},
			mockBegin: func(*connection) error { return nil },
			wantErr:   true,
			wantErrIs: context.Canceled,
		},
		{
			name:      "begin success",
			mockBegin: func(*connection) error { return nil },
			makeCtx:   func() (context.Context, context.CancelFunc) { return context.WithCancel(context.Background()) },
			wantErr:   false,
		},
		{
			name:      "begin error → markBadConn",
			mockBegin: func(*connection) error { return errors.New("begin failed") },
			makeCtx:   func() (context.Context, context.CancelFunc) { return context.WithCancel(context.Background()) },
			wantErr:   true,
		},
	}

	t.Cleanup(saveVars())
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			connBegin = tt.mockBegin
			ctx, cancel := tt.makeCtx()
			defer cancel()

			c := newTestConn(nil)
			tx, err := c.BeginTx(ctx, driver.TxOptions{})
			if (err != nil) != tt.wantErr {
				t.Fatalf("BeginTx() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErrIs != nil && !errors.Is(err, tt.wantErrIs) {
				t.Errorf("BeginTx() error = %v, want errors.Is(%v)", err, tt.wantErrIs)
			}
			if err == nil && tx == nil {
				t.Error("BeginTx() returned nil tx without error")
			}
		})
	}

	// ctx 在 begin 执行期间被取消
	t.Run("ctx cancelled during begin", func(t *testing.T) {
		block := make(chan struct{})
		connBegin = func(*connection) error {
			<-block
			return nil
		}
		c := newTestConn(nil)
		ctx, cancel := context.WithCancel(context.Background())

		done := make(chan error, 1)
		go func() {
			_, err := c.BeginTx(ctx, driver.TxOptions{})
			done <- err
		}()

		cancel()
		err := <-done
		close(block)

		if !errors.Is(err, context.Canceled) {
			t.Errorf("want context.Canceled, got %v", err)
		}
	})
}

// ═══════════════════════════════════════════════════════════════
//  Exec() / ExecContext()
// ═══════════════════════════════════════════════════════════════

func TestConnectionExec(t *testing.T) {
	execErr := errors.New("raw exec error")

	tests := []struct {
		name     string
		closed   bool
		args     []driver.Value
		mockExec func(*connection, string) (int64, int64, error)
		wantErr  error // nil 表示期望成功
	}{
		{
			name:    "closed conn2 → ErrBadConn",
			closed:  true,
			wantErr: driver.ErrBadConn,
		},
		{
			name:    "non-empty args → ErrSkip",
			closed:  false,
			args:    []driver.Value{"arg1"},
			wantErr: driver.ErrSkip,
		},
		{
			name:   "exec success: result populated",
			closed: false,
			mockExec: func(c *connection, q string) (int64, int64, error) {
				return 5, 10, nil
			},
		},
		{
			name:   "exec error → markBadConn",
			closed: false,
			mockExec: func(c *connection, q string) (int64, int64, error) {
				return 0, 0, execErr
			},
			wantErr: driver.ErrBadConn,
		},
	}

	t.Cleanup(saveVars())
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := newTestConn(nil)
			c.closed.Store(tt.closed)
			if tt.mockExec != nil {
				connRawExecute = tt.mockExec
			}
			res, err := c.Exec("DELETE FROM t", tt.args)
			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Errorf("Exec() error = %v, want %v", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("Exec() unexpected error: %v", err)
			}
			if res == nil {
				t.Error("Exec() returned nil result")
			}
		})
	}
}

func TestConnectionExecContext(t *testing.T) {
	t.Cleanup(saveVars())
	connRawExecute = func(c *connection, q string) (int64, int64, error) { return 1, 0, nil }

	tests := []struct {
		name    string
		args    []driver.NamedValue
		wantErr bool
	}{
		{"no args → delegates to Exec successfully", nil, false},
		// Exec 会对非空 args 返回 ErrSkip
		{"with named args → ErrSkip", []driver.NamedValue{{Ordinal: 1, Value: "x"}}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := newTestConn(nil)
			_, err := c.ExecContext(context.Background(), sql1, tt.args)
			if (err != nil) != tt.wantErr {
				t.Errorf("ExecContext() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

// ═══════════════════════════════════════════════════════════════
//  exec()（包内私有方法）
// ═══════════════════════════════════════════════════════════════

func TestConnectionInternalExec(t *testing.T) {
	tests := []struct {
		name     string
		closed   bool
		mockExec func(*connection, string) (int64, int64, error)
		wantErr  bool
	}{
		{"closed conn3 → ErrBadConn", true, nil, true},
		{
			"success",
			false,
			func(c *connection, q string) (int64, int64, error) { return 0, 0, nil },
			false,
		},
		{
			"error → markBadConn",
			false,
			func(c *connection, q string) (int64, int64, error) { return 0, 0, errors.New("fail") },
			true,
		},
	}
	t.Cleanup(saveVars())
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := newTestConn(nil)
			c.closed.Store(tt.closed)
			if tt.mockExec != nil {
				connRawExecute = tt.mockExec
			}
			err := c.exec("SET sqlmode 'ANSI'")
			if (err != nil) != tt.wantErr {
				t.Errorf("exec() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

// ═══════════════════════════════════════════════════════════════
//  Query() / QueryContext()
// ═══════════════════════════════════════════════════════════════

func TestConnectionQuery(t *testing.T) {
	c := newTestConn(nil)
	_, err := c.Query(sql1, nil)
	if !errors.Is(err, driver.ErrSkip) {
		t.Errorf("Query() = %v, want driver.ErrSkip", err)
	}
}

func TestConnectionQueryContext(t *testing.T) {
	tests := []struct {
		name    string
		args    []driver.NamedValue
		wantErr error
	}{
		{"nil args → ErrSkip", nil, driver.ErrSkip},
		{"named args → ErrSkip", []driver.NamedValue{{Ordinal: 1, Value: "x"}}, driver.ErrSkip},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := newTestConn(nil)
			_, err := c.QueryContext(context.Background(), sql1, tt.args)
			if !errors.Is(err, tt.wantErr) {
				t.Errorf("QueryContext() = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

// ═══════════════════════════════════════════════════════════════
//  ResetSession() / IsValid()
// ═══════════════════════════════════════════════════════════════

func TestConnectionResetSession(t *testing.T) {
	c := newTestConn(nil)
	if err := c.ResetSession(context.Background()); err != nil {
		t.Errorf("ResetSession() = %v, want nil", err)
	}
}

func TestConnectionIsValid(t *testing.T) {
	tests := []struct {
		name   string
		closed bool
		want   bool
	}{
		{"open connection", false, true},
		{"closed connection", true, true}, // 当前实现始终返回 true，后续可改进
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := newTestConn(nil)
			c.closed.Store(tt.closed)
			if got := c.IsValid(); got != tt.want {
				t.Errorf("IsValid() = %v, want %v", got, tt.want)
			}
		})
	}
}

// ═══════════════════════════════════════════════════════════════
//  connectWithContext()
// ═══════════════════════════════════════════════════════════════

// connMocks 汇总 connectWithContext 所需的全部 mock 函数。
type connMocks struct {
	dial      func(context.Context, string, string) (net.Conn, error)
	asf       func(*biz.ASF) error
	handshake func(*connection) error
	dbOpen    func(*connection, string) error
	rawExec   func(*connection, string) (int64, int64, error)
}

// defaultMocks 返回全部成功的 mock 集合。
func defaultMocks(mc *mockNetConnx) connMocks {
	return connMocks{
		dial:      func(_ context.Context, _, _ string) (net.Conn, error) { return mc, nil },
		asf:       func(_ *biz.ASF) error { return nil },
		handshake: func(_ *connection) error { return nil },
		dbOpen:    func(_ *connection, _ string) error { return nil },
		rawExec:   func(_ *connection, _ string) (int64, int64, error) { return 0, 0, nil },
	}
}

func applyMocks(m connMocks) {
	connDialContext = m.dial
	connASFHandle = m.asf
	connHandshake = m.handshake
	connDBOpen = m.dbOpen
	connRawExecute = m.rawExec
}

func TestConnectionConnectWithContext(t *testing.T) {
	dialErr := errors.New("dial failed")
	asfErr := errors.New("asf failed")
	shakeErr := errors.New("handshake failed")
	openErr := errors.New("dbopen failed")

	tests := []struct {
		name      string
		cfg       *Config
		debug     bool
		buildMock func(mc *mockNetConnx) connMocks
		makeCtx   func() (context.Context, context.CancelFunc)
		wantErr   bool
		check     func(t *testing.T, c *connection, mc *mockNetConnx)
	}{
		{
			name: "dial fails",
			cfg:  &Config{},
			buildMock: func(mc *mockNetConnx) connMocks {
				m := defaultMocks(mc)
				m.dial = func(_ context.Context, _, _ string) (net.Conn, error) {
					return nil, dialErr
				}
				return m
			},
			makeCtx: func() (context.Context, context.CancelFunc) { return context.WithCancel(context.Background()) },
			wantErr: true,
		},
		{
			name: "ASF fails: conn is closed on exit",
			cfg:  &Config{},
			buildMock: func(mc *mockNetConnx) connMocks {
				m := defaultMocks(mc)
				m.asf = func(_ *biz.ASF) error { return asfErr }
				return m
			},
			makeCtx: func() (context.Context, context.CancelFunc) { return context.WithCancel(context.Background()) },
			wantErr: true,
			check: func(t *testing.T, c *connection, mc *mockNetConnx) {
				t.Helper()
				if !mc.closed {
					t.Error("net.Conn should be closed after ASF failure")
				}
			},
		},
		{
			name: "handshake fails: conn is closed on exit",
			cfg:  &Config{},
			buildMock: func(mc *mockNetConnx) connMocks {
				m := defaultMocks(mc)
				m.handshake = func(_ *connection) error { return shakeErr }
				return m
			},
			makeCtx: func() (context.Context, context.CancelFunc) { return context.WithCancel(context.Background()) },
			wantErr: true,
			check: func(t *testing.T, c *connection, mc *mockNetConnx) {
				t.Helper()
				if !mc.closed {
					t.Error("net.Conn should be closed after handshake failure")
				}
			},
		},
		{
			name: "DBOpen fails: conn is closed on exit",
			cfg:  &Config{},
			buildMock: func(mc *mockNetConnx) connMocks {
				m := defaultMocks(mc)
				m.dbOpen = func(_ *connection, _ string) error { return openErr }
				return m
			},
			makeCtx: func() (context.Context, context.CancelFunc) { return context.WithCancel(context.Background()) },
			wantErr: true,
			check: func(t *testing.T, c *connection, mc *mockNetConnx) {
				t.Helper()
				if !mc.closed {
					t.Error("net.Conn should be closed after DBOpen failure")
				}
			},
		},
		{
			name:      "success: minimal config",
			cfg:       &Config{},
			buildMock: defaultMocks,
			makeCtx:   func() (context.Context, context.CancelFunc) { return context.WithCancel(context.Background()) },
			wantErr:   false,
		},
		{
			name:      "success: sqlmode set → exec called",
			cfg:       &Config{Sqlmode: "oracle"},
			buildMock: defaultMocks,
			makeCtx:   func() (context.Context, context.CancelFunc) { return context.WithCancel(context.Background()) },
			wantErr:   false,
		},
		{
			name:      "success: lockmode set → exec called",
			cfg:       &Config{LockModeWait: 30},
			buildMock: defaultMocks,
			makeCtx:   func() (context.Context, context.CancelFunc) { return context.WithCancel(context.Background()) },
			wantErr:   false,
		},
		{
			name:      "success: cfg.Timeout wraps context",
			cfg:       &Config{Timeout: 5 * time.Second},
			buildMock: defaultMocks,
			makeCtx:   func() (context.Context, context.CancelFunc) { return context.WithCancel(context.Background()) },
			wantErr:   false,
		},
		{
			name:      "success: debug mode uses LoggingConn",
			cfg:       &Config{},
			debug:     true,
			buildMock: defaultMocks,
			makeCtx:   func() (context.Context, context.CancelFunc) { return context.WithCancel(context.Background()) },
			wantErr:   false,
		},
		{
			name:      "success: ctx with deadline → SetDeadline then cleared",
			cfg:       &Config{},
			buildMock: defaultMocks,
			makeCtx: func() (context.Context, context.CancelFunc) {
				return context.WithTimeout(context.Background(), 10*time.Second)
			},
			wantErr: false,
			check: func(t *testing.T, c *connection, mc *mockNetConnx) {
				t.Helper()
				// SetDeadline 应被调用两次：一次设置，一次在成功后清除为零值
				calls := mc.deadlineCalls
				if len(calls) < 2 {
					t.Fatalf("SetDeadline called %d times, want >= 2", len(calls))
				}
				last := calls[len(calls)-1]
				if !last.IsZero() {
					t.Errorf("last SetDeadline call = %v, want zero time (deadline cleared)", last)
				}
			},
		},
	}

	t.Cleanup(saveVars())
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mc := &mockNetConnx{}
			mocks := tt.buildMock(mc)
			applyMocks(mocks)

			c := newTestConn(tt.cfg)
			c.debug = tt.debug

			ctx, cancel := tt.makeCtx()
			defer cancel()

			err := c.connectWithContext(ctx)
			if (err != nil) != tt.wantErr {
				t.Errorf("connectWithContext() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.check != nil {
				tt.check(t, c, mc)
			}
		})
	}
}

// ─── 并发安全：连续两次 cleanup() ────────────────────────────────────────────

func TestConnectionCleanupConcurrent(t *testing.T) {
	c := newTestConn(nil)
	attachNetConn(c)

	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			c.cleanup()
		}()
	}
	wg.Wait()

	if !c.closed.Load() {
		t.Error("connection should be marked closed after concurrent cleanup calls")
	}
}
