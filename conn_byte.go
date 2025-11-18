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

// Dial → SetDeadline → InitIO → Auth → Handshake → ClearDeadline → Return
func (c *Connection) connectWithContext(ctx context.Context) error {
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
		return fmt.Errorf("connect to %s failed: %w", c.cfg.Addr, err)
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
		return fmt.Errorf("authentication failed: %w", err)
	}

	if err = (&biz.Handshake{Conn: c}).Handle(); err != nil {
		return fmt.Errorf("protocols handshake failed: %w", err)
	}

	if err = (&biz.DBOpen{Conn: c}).Handle(c.cfg.DBName); err != nil {
		return fmt.Errorf("failed to open db %q: %w", c.cfg.DBName, err)
	}

	success = true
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
	c.mu.Lock()
	defer c.mu.Unlock()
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
	c.mu.Lock()
	defer c.mu.Unlock()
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

func (c *Connection) PeekN(n int) ([]byte, error) {
	if n == 0 {
		return []byte{}, nil
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.cfg.ReadTimeout != 0 {
		if err := c.conn.SetReadDeadline(time.Now().Add(c.cfg.ReadTimeout)); err != nil {
			return nil, fmt.Errorf("set read deadline: %w", err)
		}
	}
	data, err := c.reader.Peek(n)
	if err != nil {
		return nil, fmt.Errorf("peek %d bytes: %w", n, err)
	}
	return data, nil
}
