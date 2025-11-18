package gbase8s

import (
	"bufio"
	"context"
	"database/sql/driver"
	"net"
	"os"
	"sync"
	"sync/atomic"

	"github.com/maktub/go-gbase8s/internal/biz"
)

var debugMode = os.Getenv("GBASE_DEBUG") == "1"

type Connection struct {
	cfg       *Config
	conn      net.Conn
	connector *connector
	mu        sync.Mutex
	reader    *bufio.Reader
	writer    *bufio.Writer
	debug     bool

	closech chan struct{}
	closed  atomic.Bool // set when conn is closed
}

func newConnection(cfg *Config, connector *connector) (*Connection, error) {
	c := &Connection{
		cfg:       cfg,
		connector: connector,
		closech:   make(chan struct{}),
		debug:     debugMode,
	}
	return c, nil
}

func (c *Connection) error() error {
	if c.closed.Load() {
		return ErrInvalidConn
	}
	return nil
}

func (c *Connection) cleanup() {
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

func (c *Connection) markBadConn(err error) error {
	if c == nil {
		return err
	}
	if err != errBadConnNoWrite {
		return err
	}
	return driver.ErrBadConn
}

// Ping verifies the Connection is still alive
func (c *Connection) Ping(ctx context.Context) error {
	// todo
	return nil
	if c.closed.Load() {
		return driver.ErrBadConn
	}

	ping := biz.Ping{
		Conn: c,
	}
	// 应该传入 ctx 给 Handle，让它能感知取消
	return ping.Handle()
}

func (c *Connection) Close() (err error) {
	if c.closed.Load() {
		return nil
	}
	err = (&biz.Exits{Conn: c}).Handle() // 最后返回，下面还要继续清理

	c.cleanup()
	return err
}

func (c *Connection) Prepare(query string) (driver.Stmt, error) {
	if c.closed.Load() {
		return nil, driver.ErrBadConn
	}

	resp, err := (&biz.Prepare{Conn: c}).Handle(query)
	if err != nil {
		return nil, c.markBadConn(err)
	}

	stmt := &stmt{
		conn:     c,
		stmtType: resp.StmtType,
		desc:     resp,
		stmtID:   resp.StmtID,
		paramNum: int(resp.BindNum),
	}
	return stmt, nil
}

func (c *Connection) PrepareContext(ctx context.Context, query string) (driver.Stmt, error) {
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

func (c *Connection) Begin() (driver.Tx, error) {
	return c.begin(false)
}

func (c *Connection) BeginTx(ctx context.Context, opts driver.TxOptions) (driver.Tx, error) {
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

func (c *Connection) begin(readOnly bool) (driver.Tx, error) {
	if c.closed.Load() {
		return nil, driver.ErrBadConn
	}

	// var q string //todo 是否支持
	// if readOnly {
	// 	q = "START TRANSACTION READ ONLY"
	// } else {
	// 	q = "START TRANSACTION"
	// }
	// err := c.exec(q)

	err := (&biz.Begin{Conn: c}).Handle()
	if err != nil {
		return nil, c.markBadConn(err)
	}
	return &tx{c}, nil
}

func (c *Connection) Exec(query string, args []driver.Value) (driver.Result, error) {
	return nil, driver.ErrSkip
}

func (c *Connection) ExecContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Result, error) {
	return nil, driver.ErrSkip
}

func (c *Connection) Query(query string, args []driver.Value) (driver.Rows, error) {
	return nil, driver.ErrSkip
}

func (c *Connection) QueryContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	return nil, driver.ErrSkip
}

func (c *Connection) ResetSession(ctx context.Context) error {
	return nil
}

func (c *Connection) IsValid() bool {
	return true
}

var _ driver.SessionResetter = &Connection{}
var _ driver.Validator = &Connection{}
