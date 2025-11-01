package gbase8s

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"net"
	"time"

	"github.com/maktub/go-gbase8s/internal/biz"
	"github.com/maktub/go-gbase8s/internal/protocol/asf"
)

func (c *Connection) connectWithContext(ctx context.Context) error {
	// 1. 超时控制（统一使用 context）
	dctx := ctx
	var cancel context.CancelFunc
	if c.cfg.Timeout > 0 {
		dctx, cancel = context.WithTimeout(ctx, c.cfg.Timeout)
	} else {
		dctx, cancel = context.WithCancel(ctx)
	}
	defer cancel()

	// 2. 建立网络连接
	conn, err := (&net.Dialer{
		KeepAlive: 30 * time.Second,
	}).DialContext(dctx, "tcp", c.cfg.Addr)
	if err != nil {
		return fmt.Errorf("connect to %s failed: %w", c.cfg.Addr, err)
	}

	// 3. 资源清理保障
	// Call startWatcher for context support (From Go 1.8)
	c.startWatcher()
	if err := c.watchCancel(dctx); err != nil {
		c.cleanup()
		return err
	}
	defer c.finish()

	// success := false
	// defer func() {
	// 	if !success {
	// 		conn.Close()
	// 	}
	// }()

	if c.debug {
		conn = &LoggingConn{Conn: conn}
	}

	// 4. 初始化 I/O
	c.conn = conn
	c.reader = bufio.NewReader(conn)
	c.writer = bufio.NewWriter(conn)

	// 5. 认证与初始化
	asf := biz.ASF{
		Conn: c,
		PF: asf.PF{
			Name:    c.cfg.User,
			Pwd:     c.cfg.Passwd,
			SrvName: c.cfg.GbasedbtServer,
			DBName:  c.cfg.DBName,
			Params:  c.cfg.Params,
		},
	}
	if err := asf.Handle(); err != nil {
		return fmt.Errorf("authentication failed: %w", err)
	}

	if err = (&biz.Handshake{Conn: c}).Handle(); err != nil {
		return fmt.Errorf("protocols handshake failed: %w", err)
	}

	if err = (&biz.DBOpen{Conn: c}).Handle(c.cfg.DBName); err != nil {
		return fmt.Errorf("opendb failed: %w", err)
	}

	// 6. 标记成功，防止 defer 关闭
	// success = true
	return nil
}

// WriteMessage sends a message over the Connection.
func (c *Connection) WriteMessage(msg []byte) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.cfg.WriteTimeout != 0 {
		if err := c.conn.SetWriteDeadline(time.Now().Add(c.cfg.WriteTimeout)); err != nil {
			return fmt.Errorf("set write deadline: %w", err)
		}
	}
	if _, err := c.writer.Write(msg); err != nil {
		return fmt.Errorf("write payload: %w", err)
	}
	if err := c.writer.Flush(); err != nil {
		return fmt.Errorf("flush writer: %w", err)
	}
	return nil
}

func (c *Connection) ReadN(n int) ([]byte, error) {
	if n <= 0 {
		return []byte{}, nil
	}
	if c.cfg.ReadTimeout != 0 {
		if err := c.conn.SetReadDeadline(time.Now().Add(c.cfg.ReadTimeout)); err != nil {
			return nil, fmt.Errorf("set read deadline: %w", err)
		}
	}
	buf := make([]byte, n)
	if _, err := io.ReadFull(c.reader, buf); err != nil {
		return nil, fmt.Errorf("read %d bytes: %w", n, err)
	}
	return buf, nil
}

func (c *Connection) ReadFull(buf []byte) error {
	if len(buf) == 0 {
		return nil
	}
	if c.cfg.ReadTimeout != 0 {
		if err := c.conn.SetReadDeadline(time.Now().Add(c.cfg.ReadTimeout)); err != nil {
			return fmt.Errorf("set read deadline: %w", err)
		}
	}
	if _, err := io.ReadFull(c.reader, buf); err != nil {
		return fmt.Errorf("read into buffer: %w", err)
	}
	return nil
}

func (c *Connection) PeekN(n uint16) ([]byte, error) {
	if n == 0 {
		return []byte{}, nil
	}
	if c.cfg.ReadTimeout != 0 {
		if err := c.conn.SetReadDeadline(time.Now().Add(c.cfg.ReadTimeout)); err != nil {
			return nil, fmt.Errorf("set read deadline: %w", err)
		}
	}
	return c.reader.Peek(int(n))
}
