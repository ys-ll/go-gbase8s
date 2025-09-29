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
	closed   atomic.Bool // set when conn is closed, before closech is closed
}

func newConnection(cfg *Config, connector *connector) (*Connection, error) {
	c := &Connection{
		cfg:       cfg,
		connector: connector,
	}
	c.debug = os.Getenv("GBASE_DEBUG") == "1"
	return c, nil
}

// Ping verifies the Connection is still alive
func (c *Connection) Ping(ctx context.Context) error {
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

	//panic("not implemented") // TODO: Implement
}

func (c *Connection) cleanup() {
	if c.closed.Swap(true) {
		return
	}
	// Makes cleanup idempotent
	close(c.closech)
}

// func (c *Connection) cancel(err error) {
// 	c.canceled.Set(err)
// 	c.cleanup()
// }

// finish is called when the query has succeeded.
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

func (c *Connection) watchCancel(ctx context.Context) error {
	// if mc.watching {
	// 	// Reach here if canceled,
	// 	// so the connection is already invalid
	// 	mc.cleanup()
	// 	return nil
	// }
	// // When ctx is already cancelled, don't watch it.
	// if err := ctx.Err(); err != nil {
	// 	return err
	// }
	// // When ctx is not cancellable, don't watch it.
	// if ctx.Done() == nil {
	// 	return nil
	// }
	// // When watcher is not alive, can't watch it.
	// if mc.watcher == nil {
	// 	return nil
	// }

	// mc.watching = true
	// mc.watcher <- ctx
	return nil
}

func (c *Connection) Close() error {
	return c.conn.Close()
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
		conn:       c,
		stmtType:   resp.StmtType,
		desc:       resp,
		stmtID:     resp.StmtID,
		paramCount: int(resp.BindNum),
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
	panic("not implemented") // TODO: Implement
}

func (c *Connection) BeginTx(ctx context.Context, opts driver.TxOptions) (driver.Tx, error) {
	panic("not implemented") // TODO: Implement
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
	panic("not implemented") // TODO: Implement
}

func (c *Connection) IsValid() bool {
	return true
	panic("not implemented") // TODO: Implement
}

var _ driver.SessionResetter = &Connection{}
var _ driver.Validator = &Connection{}
