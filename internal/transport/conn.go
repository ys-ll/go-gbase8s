// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package transport

import (
	"bufio"
	"context"
	"crypto/tls"
	"fmt"
	"io"
	"net"
	"sync"
	"time"
)

type conn struct {
	mu           sync.Mutex
	netConn      net.Conn
	reader       *bufio.Reader
	unread       []byte
	readTimeout  time.Duration
	writeTimeout time.Duration
}

type Options struct {
	KeepAlive    time.Duration
	TLSConfig    *tls.Config
	WireTrace    bool
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
}

// Dial 建立连接并返回一个 Transport,TLS/日志包装都在这里内部完成,调用方完全不感知
func Dial(ctx context.Context, network, addr string, opts Options) (Transport, error) {
	netConn, err := (&net.Dialer{KeepAlive: opts.KeepAlive}).DialContext(ctx, network, addr)
	if err != nil {
		return nil, err
	}

	if opts.TLSConfig != nil {
		netConn = tls.Client(netConn, opts.TLSConfig)
		// 如果需要,这里做 tls握手: netConn.(*tls.Conn).HandshakeContext(ctx)
	}

	if opts.WireTrace {
		netConn = &wireTraceConn{Conn: netConn}
	}

	return &conn{
		netConn:      netConn,
		reader:       bufio.NewReader(netConn),
		readTimeout:  opts.ReadTimeout,
		writeTimeout: opts.WriteTimeout,
	}, nil
}

func (c *conn) WriteMessage(msg []byte) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.writeTimeout != 0 {
		if err := c.netConn.SetWriteDeadline(time.Now().Add(c.writeTimeout)); err != nil {
			return fmt.Errorf("failed to set write deadline: %w", err)
		}
	}

	if _, err := c.netConn.Write(msg); err != nil {
		return fmt.Errorf("failed to write message: %w", err)
	}

	return nil
}

func (c *conn) ReadN(n int) ([]byte, error) {
	if n <= 0 {
		return []byte{}, nil
	}
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.readTimeout != 0 {
		if err := c.netConn.SetReadDeadline(time.Now().Add(c.readTimeout)); err != nil {
			return nil, fmt.Errorf("failed to set read deadline(ReadN): %w", err)
		}
	}

	out := make([]byte, n)
	pos := 0

	if len(c.unread) > 0 {
		pos = copy(out, c.unread)
		if pos == len(c.unread) {
			c.unread = nil
		} else {
			c.unread = c.unread[pos:]
		}
	}

	if pos < n {
		if _, err := io.ReadFull(c.reader, out[pos:]); err != nil {
			return nil, fmt.Errorf("failed to read %d bytes: %w", n-pos, err)
		}
	}

	return out, nil
}
func (c *conn) Close() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.netConn == nil {
		return nil
	}
	err := c.netConn.Close()
	c.netConn = nil
	return err
}
func (c *conn) Unread(b []byte) error {
	if len(b) == 0 {
		return nil
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	newUnread := make([]byte, len(b)+len(c.unread))
	copy(newUnread, b)
	copy(newUnread[len(b):], c.unread)

	c.unread = newUnread
	return nil
}

// SetDeadline 暴露给上层watcher在取消时调用,用来打断阻塞的Read/Write
func (c *conn) SetDeadline(t time.Time) error { return c.netConn.SetDeadline(t) }
