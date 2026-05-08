// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package gbase8s

import (
	"bufio"
	"context"
	"database/sql/driver"
	"errors"
	"fmt"
	"log"
	"net"
	"sync"
	"sync/atomic"
	"time"

	"gitee.com/GBase8s/go-gbase8s/internal/biz"
	"gitee.com/GBase8s/go-gbase8s/internal/protocol/asf"
	"gitee.com/GBase8s/go-gbase8s/internal/util"
)

type connection struct {
	cfg       *Config
	conn      net.Conn
	connector *connector
	mu        sync.Mutex
	reader    *bufio.Reader
	writer    *bufio.Writer
	debug     bool

	unread []byte // 👈 新增：协议层退回缓冲

	closech chan struct{}
	closed  atomic.Bool
}

func newConnection(connector *connector) *connection {
	cfg := connector.cfg
	c := &connection{
		cfg:       cfg,
		connector: connector,
		closech:   make(chan struct{}),
		debug:     cfg.EnableLog,
	}
	return c
}

func (c *connection) error() error {
	if c.closed.Load() {
		return ErrInvalidConn
	}
	return nil
}

func (c *connection) cleanup() {
	if c.closed.Swap(true) {
		return
	}
	close(c.closech)

	c.mu.Lock()
	defer c.mu.Unlock()
	if c.conn != nil {
		_ = c.conn.Close()
	}
}

func (c *connection) markBadConn(err error) error {
	if c == nil {
		return err
	}
	var driverErr *util.DriverError // todo 判断有问题  什情况下重试 逻辑没有给出
	if errors.As(err, &driverErr) && driverErr.Kind != util.KindTimeout {
		//log.Printf("[ERROR] failed to %s; detail error is %+v", util.PublicError(err), err) //todo 什么时候显示加开关
		return util.PublicError(err)
	}
	return driver.ErrBadConn
}

// Ping verifies the connection is still alive
func (c *connection) Ping(ctx context.Context) error {
	if c.closed.Load() {
		return driver.ErrBadConn
	}

	// 应该传入 ctx 给 Handle，让它能感知取消
	return (&biz.Ping{Conn: c}).Handle()
}

func (c *connection) Close() (err error) {
	if c.closed.Load() {
		return nil
	}
	err = (&biz.Exits{Conn: c}).Handle() // 最后返回，下面还要继续清理

	c.cleanup()
	return err
}

func (c *connection) Prepare(query string) (driver.Stmt, error) {
	if c.closed.Load() {
		return nil, driver.ErrBadConn
	}

	resp, iresp, err := (&biz.Prepare{Conn: c}).Handle(query)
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
	if c.closed.Load() {
		return nil, driver.ErrBadConn
	}

	stmtCh := make(chan struct {
		stmt driver.Stmt
		err  error
	}, 1)

	go func() {
		stmt, err := c.Prepare(query)
		stmtCh <- struct {
			stmt driver.Stmt
			err  error
		}{stmt, err}
	}()

	select {
	case res := <-stmtCh:
		if res.err != nil {
			return nil, res.err
		}
		return res.stmt, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func (c *connection) Begin() (driver.Tx, error) {
	return c.begin(false)
}

func (c *connection) BeginTx(ctx context.Context, opts driver.TxOptions) (driver.Tx, error) {
	if c.closed.Load() {
		return nil, driver.ErrBadConn
	}

	// 设置事务隔离级别  是否支持 ？？？
	txCh := make(chan struct {
		tx  driver.Tx
		err error
	}, 1)

	go func() {
		tx, err := c.begin(opts.ReadOnly)
		txCh <- struct {
			tx  driver.Tx
			err error
		}{tx, err}
	}()

	select {
	case res := <-txCh:
		return res.tx, res.err
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func (c *connection) begin(readOnly bool) (driver.Tx, error) {
	if c.closed.Load() {
		return nil, driver.ErrBadConn
	}
	_ = readOnly // 是否支持
	err := (&biz.Begin{Conn: c}).Handle()
	if err != nil {
		return nil, c.markBadConn(err)
	}
	return &tx{c}, nil
}

func (c *connection) ExecContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Result, error) {
	dargs, err := namedValueToValue(args)
	if err != nil {
		return nil, err
	}
	return c.Exec(query, dargs)
}
func (c *connection) Exec(query string, args []driver.Value) (driver.Result, error) {
	if c.closed.Load() {
		return nil, driver.ErrBadConn
	}
	if len(args) != 0 {
		return nil, driver.ErrSkip
	}

	rawExecute := &biz.RawExecute{Conn: c}
	affectedRow, insertId, err := rawExecute.Handle(query)
	if err != nil {
		return nil, c.markBadConn(err)
	}

	result := result{
		affectedRow: affectedRow,
		insertId:    insertId,
	}
	return &result, nil
}

// 方便自己执行sql
func (c *connection) exec(query string) error {
	if c.closed.Load() {
		return driver.ErrBadConn
	}

	rawExecute := &biz.RawExecute{Conn: c}
	_, _, err := rawExecute.Handle(query)
	if err != nil {
		return c.markBadConn(err)
	}
	return nil
}

func (c *connection) Query(query string, args []driver.Value) (driver.Rows, error) {
	return nil, driver.ErrSkip
}

func (c *connection) QueryContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	dargs, err := namedValueToValue(args)
	if err != nil {
		return nil, err
	}
	return c.Query(query, dargs)
}

func (c *connection) ResetSession(ctx context.Context) error {
	return nil
}

func (c *connection) IsValid() bool {
	return true
}

var _ driver.SessionResetter = &connection{}
var _ driver.Validator = &connection{}

// Dial → SetDeadline → InitIO → Auth → Handshake → ClearDeadline → Return
func (c *connection) connectWithContext(ctx context.Context) error {
	// 1. timeout (逻辑不变)
	if c.cfg.Timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, c.cfg.Timeout)
		defer cancel()
	}

	// 2. dial
	conn, err := (&net.Dialer{
		KeepAlive: 30 * time.Second,
	}).DialContext(ctx, "tcp", c.cfg.Addr)
	if err != nil {
		return fmt.Errorf("failed to connect to database at %s: %w", c.cfg.Addr, err)
	}

	if c.debug {
		conn = &LoggingConn{Conn: conn}
	}

	// 3. ensure close on fail
	success := false
	defer func() {
		if !success {
			conn.Close()
		}
	}()

	if deadline, ok := ctx.Deadline(); ok {
		// 这样 authenticate 和 handshake 里的 Read/Write 就会受这个时间控制
		conn.SetDeadline(deadline)
		defer func() {
			if success {
				conn.SetDeadline(time.Time{}) // 清除超时设置，恢复正常长连接状态
			}
		}()
	}

	// 4. init io
	c.conn = conn
	c.reader = bufio.NewReader(conn)
	c.writer = bufio.NewWriter(conn)

	// 5. do handshake
	asfHandler := biz.ASF{
		Conn: c,
		PF: asf.PF{
			Name:    c.cfg.User,
			Pwd:     c.cfg.Passwd,
			SrvName: c.cfg.GbasedbtServer,
			DBName:  c.cfg.DBName,
			Params:  c.cfg.Params,
		},
	}
	if err := asfHandler.Handle(); err != nil {
		log.Printf("[ERROR] authentication failed for user %s at %s: %v", c.cfg.User, c.cfg.Addr, err)
		return fmt.Errorf("authentication failed: %w", util.PublicError(err))
	}

	if err = (&biz.Handshake{Conn: c}).Handle(); err != nil {
		log.Printf("[ERROR] handshake failed at %s: %+v", c.cfg.Addr, err)
		return fmt.Errorf("handshake failed: %w", util.PublicError(err))
	}

	if err = (&biz.DBOpen{Conn: c}).Handle(c.cfg.DBName); err != nil {
		log.Printf("[ERROR] failed to open database %q at %s: %v", c.cfg.DBName, c.cfg.Addr, err)
		return fmt.Errorf("failed to open database %q: %w", c.cfg.DBName, util.PublicError(err))
	}

	c.exec("set environment sqlmode 'oracle'")
	if c.cfg.LockModeWait > 0 {
		c.exec(fmt.Sprintf("SET LOCK MODE TO WAIT %d", c.cfg.LockModeWait))
	}

	success = true
	return nil
}
