// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package gbase8s

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"net"
	"sync/atomic"
	"time"

	"gitee.com/GBase8s/go-gbase8s/internal/biz"
	"gitee.com/GBase8s/go-gbase8s/internal/protocol"
	"gitee.com/GBase8s/go-gbase8s/internal/protocol/asf"
	"gitee.com/GBase8s/go-gbase8s/internal/transport"
	"gitee.com/GBase8s/go-gbase8s/internal/util"
)

const (
	defaultNetwork   = "tcp"
	defaultKeepAlive = 30 * time.Second
)

var (
	_ driver.SessionResetter = (*connection)(nil)
	_ driver.Validator       = (*connection)(nil)
	_ driver.ExecerContext   = (*connection)(nil)
	_ driver.Pinger          = (*connection)(nil)

	connDialContext = func(ctx context.Context, network string, addr string) (net.Conn, error) {
		return (&net.Dialer{KeepAlive: defaultKeepAlive}).DialContext(ctx, network, addr)
	}

	connASFHandle = func(c *connection) error {
		pf := asf.PF{
			Name:    c.cfg.User,
			Pwd:     c.cfg.Passwd,
			SrvName: c.cfg.GbasedbtServer,
			DBName:  c.cfg.DBName,
			Params:  c.cfg.Params,
		}
		return biz.NewASF(c, pf).Handle()
	}

	connHandshake = func(c *connection) error {
		return biz.NewHandshake(c).Handle()
	}

	connDBOpen = func(c *connection, db string) error {
		return biz.NewDBOpen(c).Handle(db)
	}

	connPing = func(c *connection) error {
		return biz.NewPing(c).Handle()
	}

	connBegin = func(c *connection) error {
		return biz.NewBegin(c).Handle()
	}

	connPrepare = func(c *connection, query string) (*protocol.DescResponse, *protocol.IdescResponse, error) {
		return biz.NewPrepare(c).Handle(query)
	}

	connRawExecute = func(c *connection, query string) (int64, int64, error) {
		return biz.NewRawExecute(c).Handle(query)
	}

	connExits = func(c *connection) error {
		return biz.NewExits(c).Handle()
	}

	// 支持的 sqlmode 白名单
	validSqlMode = map[string]struct{}{
		"oracle": {},
		"mysql":  {},
	}
)

type atomicErr struct {
	v atomic.Value
}

type errHolder struct {
	err error
}

func (ae *atomicErr) Set(err error) {
	ae.v.Store(errHolder{err: err})
}
func (ae *atomicErr) Value() error {
	if h, ok := ae.v.Load().(errHolder); ok {
		return h.err
	}
	return nil
}

type connection struct {
	cfg *Config
	transport.Transport
	watcher  chan<- context.Context
	watching bool
	finished chan<- struct{}
	closech  chan struct{}
	closed   atomic.Bool
	canceled atomicErr
}

func newConnection(connector *connector) *connection {
	return &connection{
		cfg:     connector.cfg,
		closech: make(chan struct{}),
	}
}

func (c *connection) Close() (err error) {
	if !c.closed.Load() {
		err = connExits(c)
	}
	c.discard()
	return err
}

func (c *connection) Ping(ctx context.Context) (err error) {
	if c.closed.Load() {
		return driver.ErrBadConn
	}

	if err = c.watchContext(ctx); err != nil {
		return
	}
	defer c.stopWatching()

	return connPing(c)
}

func (c *connection) Prepare(query string) (driver.Stmt, error) {
	if c.closed.Load() {
		return nil, driver.ErrBadConn
	}

	resp, iresp, err := connPrepare(c, query)
	if err != nil {
		return nil, c.markBadConn(err)
	}

	stmt := &stmt{
		conn:     c,
		desc:     resp,
		idesc:    iresp,
		stmtID:   resp.StmtID,
		paramNum: int(resp.BindNum),
	}
	return stmt, nil
}

func (c *connection) PrepareContext(ctx context.Context, query string) (driver.Stmt, error) {
	if err := c.watchContext(ctx); err != nil {
		return nil, err
	}

	stmt, err := c.Prepare(query)
	c.stopWatching()
	if err != nil {
		return nil, err
	}

	select {
	case <-ctx.Done():
		stmt.Close()
		return nil, ctx.Err()
	default:
	}
	return stmt, nil
}

func (c *connection) Begin() (driver.Tx, error) {
	return c.beginWithOptions(driver.TxOptions{})
}

func (c *connection) BeginTx(ctx context.Context, opts driver.TxOptions) (driver.Tx, error) {
	if c.closed.Load() {
		return nil, driver.ErrBadConn
	}

	if err := c.watchContext(ctx); err != nil {
		return nil, err
	}
	defer c.stopWatching()

	return c.beginWithOptions(opts)
}

// beginWithOptions 开启事务并下发只读/隔离级别选项；
// GBase 8s 不支持对应选项时明确报错，而非静默接受
func (c *connection) beginWithOptions(opts driver.TxOptions) (driver.Tx, error) {
	if c.closed.Load() {
		return nil, driver.ErrBadConn
	}

	if err := connBegin(c); err != nil {
		return nil, c.markBadConn(err)
	}

	// 下发失败时回滚事务，避免残留半开事务
	fail := func(err error) (driver.Tx, error) {
		_, _, _ = connRawExecute(c, "ROLLBACK WORK")
		return nil, c.markBadConn(err)
	}

	if opts.ReadOnly {
		if _, _, err := connRawExecute(c, "SET TRANSACTION READ ONLY"); err != nil {
			return fail(fmt.Errorf("gbase8s: begin read-only transaction: %w", err))
		}
	}

	switch sql.IsolationLevel(opts.Isolation) {
	case sql.LevelDefault:
	case sql.LevelReadUncommitted:
		if _, _, err := connRawExecute(c, "SET ISOLATION TO DIRTY READ"); err != nil {
			return fail(fmt.Errorf("gbase8s: set isolation dirty read: %w", err))
		}
	case sql.LevelReadCommitted:
		if _, _, err := connRawExecute(c, "SET ISOLATION TO COMMITTED READ"); err != nil {
			return fail(fmt.Errorf("gbase8s: set isolation committed read: %w", err))
		}
	case sql.LevelRepeatableRead, sql.LevelSerializable:
		// GBase 8s 无 SERIALIZABLE 关键字（实测报 -201），
		// 其最高隔离级别 REPEATABLE READ 语义与 SERIALIZABLE 等价
		if _, _, err := connRawExecute(c, "SET ISOLATION TO REPEATABLE READ"); err != nil {
			return fail(fmt.Errorf("gbase8s: set isolation repeatable read: %w", err))
		}
	case sql.LevelSnapshot, sql.LevelLinearizable:
		return fail(fmt.Errorf("gbase8s: unsupported transaction isolation level %d", opts.Isolation))
	default:
		return fail(fmt.Errorf("gbase8s: unsupported transaction isolation level %d", opts.Isolation))
	}

	return &tx{c}, nil
}

func (c *connection) ExecContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Result, error) {
	dargs, err := namedValueToValue(args)
	if err != nil {
		return nil, err
	}

	if err := c.watchContext(ctx); err != nil {
		return nil, err
	}
	defer c.stopWatching()

	return c.Exec(query, dargs)

}

func (c *connection) Exec(query string, args []driver.Value) (driver.Result, error) {
	if c.closed.Load() {
		return nil, driver.ErrBadConn
	}
	if len(args) != 0 {
		return nil, driver.ErrSkip
	}

	affectedRow, insertId, err := connRawExecute(c, query)
	if err != nil {
		return nil, c.markBadConn(err)
	}

	result := result{
		affectedRow: affectedRow,
		insertId:    insertId,
	}
	return &result, nil
}

func (c *connection) exec(query string) error {
	if c.closed.Load() {
		return driver.ErrBadConn
	}

	_, _, err := connRawExecute(c, query)
	return c.markBadConn(err)
}
func (c *connection) Query(query string, args []driver.Value) (driver.Rows, error) {
	return nil, driver.ErrSkip
}

func (c *connection) QueryContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	return nil, driver.ErrSkip
}

func (c *connection) ResetSession(ctx context.Context) error {
	if c.closed.Load() {
		return ErrInvalidConn
	}
	return nil
}

func (c *connection) IsValid() bool {
	return !c.closed.Load() && !c.IsClosed()
}

func (c *connection) connectWithContext(ctx context.Context) error {
	tmctx := ctx
	if c.cfg.Timeout > 0 {
		var cancel context.CancelFunc
		tmctx, cancel = context.WithTimeout(ctx, c.cfg.Timeout)
		defer cancel()
	}

	t, err := transport.Dial(tmctx, defaultNetwork, c.cfg.Addr, transport.Options{
		KeepAlive:    defaultKeepAlive,
		TLSConfig:    c.cfg.TLSConfig, // todo 如果以后要支持TLS,这里传进去就行
		WireTrace:    c.cfg.WireTrace,
		ReadTimeout:  c.cfg.ReadTimeout,
		WriteTimeout: c.cfg.WriteTimeout,
		Location:     c.cfg.Loc,
	})
	if err != nil {
		return fmt.Errorf("connect database at %s failed: %w", c.cfg.Addr, err)
	}

	c.Transport = t

	c.startCancelWatcher()
	if err := c.watchContext(ctx); err != nil {
		c.discard()
		return err
	}
	defer c.stopWatching() // 新增：用defer，确保函数任何返回路径都会清理watching状态

	if err = connASFHandle(c); err != nil {
		c.discard()
		return fmt.Errorf("authentication failed: %w", util.PublicError(err))
	}

	if err = connHandshake(c); err != nil {
		c.discard()
		return fmt.Errorf("handshake failed: %w", util.PublicError(err))
	}

	if err = connDBOpen(c, c.cfg.DBName); err != nil {
		c.discard()
		return fmt.Errorf("open database %q failed: %w", c.cfg.DBName, util.PublicError(err))
	}

	if c.cfg.Sqlmode != "" {
		if _, ok := validSqlMode[c.cfg.Sqlmode]; ok {
			if err = c.exec(fmt.Sprintf("SET ENVIRONMENT sqlmode '%s'", c.cfg.Sqlmode)); err != nil {
				c.Close()
				return fmt.Errorf("set sqlmode %q failed: %w", c.cfg.Sqlmode, err)
			}
		}
	}

	if c.cfg.LockModeWait > 0 {
		if err = c.exec(fmt.Sprintf("SET LOCK MODE TO WAIT %d", c.cfg.LockModeWait)); err != nil {
			c.Close()
			return fmt.Errorf("set lock mode failed: %w", err)
		}
	}

	return nil
}

func (c *connection) markBadConn(err error) error {
	if err == nil {
		return nil
	}
	var driverErr *util.DriverError
	if errors.As(err, &driverErr) {
		if ok := util.IsBadConnCode(driverErr.Code); ok {
			return driver.ErrBadConn
		}
		return util.PublicError(err)
	}
	return err
}

func (c *connection) closedErr() error {
	if c.closed.Load() {
		if err := c.canceled.Value(); err != nil {
			return err
		}
		return ErrInvalidConn
	}
	return nil
}

func (c *connection) discard() {
	if c.closed.Swap(true) {
		return
	}

	close(c.closech)

	t := c.Transport
	if t == nil {
		return
	}
	t.Close()
}

func (c *connection) cancel(err error) {
	c.canceled.Set(err)
	c.discard()
}

func (c *connection) stopWatching() {
	if !c.watching || c.finished == nil {
		return
	}
	select {
	case c.finished <- struct{}{}:
		c.watching = false
	case <-c.closech:
	}
}

func (c *connection) watchContext(ctx context.Context) error {
	if c.watching {
		c.discard()
		return nil
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if ctx.Done() == nil {
		return nil
	}
	if c.watcher == nil {
		return nil
	}
	c.watching = true
	c.watcher <- ctx
	return nil
}

func (c *connection) startCancelWatcher() {
	watcher := make(chan context.Context, 1)
	c.watcher = watcher
	finished := make(chan struct{})
	c.finished = finished
	go func() {
		for {
			var ctx context.Context
			select {
			case ctx = <-watcher:
			case <-c.closech:
				return
			}

			select {
			case <-ctx.Done():
				c.cancel(ctx.Err())
			case <-finished:
			case <-c.closech:
				return
			}
		}
	}()
}
