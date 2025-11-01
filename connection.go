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

type Connection struct {
	cfg       *Config
	conn      net.Conn
	reader    *bufio.Reader
	writer    *bufio.Writer
	debug     bool
	connector *connector
	mu        sync.Mutex // protect write operations

	// for context support (Go 1.8+)
	watching bool
	watcher  chan<- context.Context
	closech  chan struct{}
	finished chan<- struct{}
	canceled atomicError
	closed   atomic.Bool // set when conn is closed, before closech is closed
}

func newConnection(cfg *Config, connector *connector) (*Connection, error) {
	c := &Connection{
		cfg:       cfg,
		connector: connector,
		closech:   make(chan struct{}),
	}
	c.debug = os.Getenv("GBASE_DEBUG") == "1"
	return c, nil
}

func (c *Connection) cleanup() {
	if c.closed.Swap(true) {
		return
	}
	close(c.closech)
}

func (c *Connection) cancel(err error) {
	c.canceled.Set(err)
	c.cleanup()
}

func (c *Connection) finish() {
	if !c.watching || c.finished == nil {
		return
	}
	select {
	case c.finished <- struct{}{}:
		c.watching = false
	case <-c.closech:
	}
}

func (c *Connection) startWatcher() {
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

func (c *Connection) watchCancel(ctx context.Context) error {
	if c.watching {
		c.cleanup()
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

func (c *Connection) markBadConn(err error) error {
	if c == nil {
		return err
	}
	if err != errBadConnNoWrite {
		return err
	}
	return driver.ErrBadConn
}

func (c *Connection) error() error {
	if c.closed.Load() {
		if err := c.canceled.Value(); err != nil {
			return err
		}
		return ErrInvalidConn
	}
	return nil
}

// Ping verifies the Connection is still alive
func (c *Connection) Ping(ctx context.Context) error {
	// todo
	return nil
	if c.closed.Load() {
		return driver.ErrBadConn
	}

	// if err := c.watchCancel(ctx); err != nil {
	// 	return
	// }
	// defer c.finish()

	// handleOk := c.clearResult()
	// if err := c.writeCommandPacket(comPing); err != nil {
	// 	return err
	// }

	// return handleOk.readResultOK()

	ping := biz.Ping{
		Conn: c,
	}
	err := ping.Handle()
	if err != nil {
		return err
	}
	return nil
}

func (c *Connection) Close() (err error) {
	if !c.closed.Load() {
		// todo 关闭链接
		// err = c.writeCommandPacket(comQuit)
	}

	c.cleanup()
	return
}

func (c *Connection) Prepare(query string) (driver.Stmt, error) {
	if c.closed.Load() {
		return nil, driver.ErrBadConn
	}

	prepare := biz.Prepare{
		Conn: c,
	}
	resp, err := prepare.Handle(query)
	if err != nil {
		return nil, err
	}

	stmt := &stmt{
		conn:     c,
		stmtType: resp.StmtType,
		desc:     resp,
		stmtID:   resp.StmtID,
		paramNum: int(resp.BindNum),
	}
	return stmt, err
}

func (c *Connection) PrepareContext(ctx context.Context, query string) (driver.Stmt, error) {
	if err := c.watchCancel(ctx); err != nil {
		return nil, err
	}

	stmt, err := c.Prepare(query)
	c.finish()
	if err != nil {
		return nil, err
	}

	select {
	default:
	case <-ctx.Done():
		stmt.Close()
		return nil, ctx.Err()
	}
	return stmt, nil
}

func (c *Connection) Begin() (driver.Tx, error) {
	return c.begin(false)
}

func (c *Connection) BeginTx(ctx context.Context, opts driver.TxOptions) (driver.Tx, error) {
	if c.closed.Load() {
		return nil, driver.ErrBadConn
	}

	if err := c.watchCancel(ctx); err != nil {
		return nil, err
	}
	defer c.finish()

	// todo 设置事务隔离级别  //todo mapIsolationLevel 随便映射的
	// if sql.IsolationLevel(opts.Isolation) != sql.LevelDefault {
	// 	level, err := mapIsolationLevel(opts.Isolation)
	// 	if err != nil {
	// 		return nil, err
	// 	}
	// 	// todo 设置事务隔离级别
	// 	err = c.exec("SET TRANSACTION ISOLATION LEVEL " + level)
	// 	if err != nil {
	// 		return nil, err
	// 	}
	// }

	return c.begin(opts.ReadOnly)
}

func (c *Connection) begin(readOnly bool) (driver.Tx, error) {
	if c.closed.Load() {
		return nil, driver.ErrBadConn
	}
	var q string //todo
	if readOnly {
		q = "START TRANSACTION READ ONLY"
	} else {
		q = "START TRANSACTION"
	}

	// err := c.exec(q) // todo start协议
	var err error //todo
	_ = q         //todo

	if err == nil {
		return &tx{c}, err
	}
	return nil, c.markBadConn(err)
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
