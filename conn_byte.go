// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package gbase8s

import (
	"fmt"
	"io"
	"time"
)

type writerFlusher interface {
	Write([]byte) (int, error)
	Flush() error
}

// WriteMessage sends a message over the connection.
func (c *connection) WriteMessage(msg []byte) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.cfg.WriteTimeout != 0 {
		if err := c.conn.SetWriteDeadline(time.Now().Add(c.cfg.WriteTimeout)); err != nil {
			return fmt.Errorf("failed to set write deadline: %w", err)
		}
	}

	if _, err := c.writer.Write(msg); err != nil {
		return fmt.Errorf("failed to write message: %w", err)
	}

	if err := c.writer.Flush(); err != nil {
		return fmt.Errorf("failed to flush writer: %w", err)
	}

	return nil
}

func (c *connection) ReadN(n int) ([]byte, error) {
	if n <= 0 {
		return []byte{}, nil
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	if c.cfg.ReadTimeout != 0 {
		if err := c.conn.SetReadDeadline(time.Now().Add(c.cfg.ReadTimeout)); err != nil {
			return nil, fmt.Errorf("failed to set read deadline(ReadN): %w", err)
		}
	}

	out := make([]byte, 0, n)

	// ① unread
	if len(c.unread) > 0 {
		k := min(len(c.unread), n)

		out = append(out, c.unread[:k]...)
		c.unread = c.unread[k:]
		n -= k
	}

	// ② socket
	if n > 0 {
		buf := make([]byte, n)

		if _, err := io.ReadFull(c.reader, buf); err != nil {
			return nil, fmt.Errorf("failed to read %d bytes: %w", n, err)
		}

		out = append(out, buf...)
	}

	return out, nil
}

func (c *connection) ReadFull(buf []byte) error {
	if len(buf) == 0 {
		return nil
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	if c.cfg.ReadTimeout != 0 {
		if err := c.conn.SetReadDeadline(time.Now().Add(c.cfg.ReadTimeout)); err != nil {
			return fmt.Errorf("failed to set read deadline(ReadFull): %w", err)
		}
	}

	n := len(buf)
	pos := 0

	// ① unread
	if len(c.unread) > 0 {
		k := min(len(c.unread), n)

		copy(buf, c.unread[:k])

		c.unread = c.unread[k:]
		pos += k
		n -= k
	}

	// ② socket
	if n > 0 {
		if _, err := io.ReadFull(c.reader, buf[pos:]); err != nil {
			return fmt.Errorf("failed to read into buffer: %w", err)
		}
	}

	return nil
}

func (c *connection) PeekN(n int) ([]byte, error) {
	if n == 0 {
		return []byte{}, nil
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	if c.cfg.ReadTimeout != 0 {
		if err := c.conn.SetReadDeadline(time.Now().Add(c.cfg.ReadTimeout)); err != nil {
			return nil, fmt.Errorf("failed to set read deadline(PeekN): %w", err)
		}
	}

	data, err := c.reader.Peek(n)
	if err != nil {
		return nil, fmt.Errorf("failed to peek %d bytes: %w", n, err)
	}

	return data, nil
}

func (c *connection) Unread(b []byte) error {
	if len(b) == 0 {
		return nil
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	c.unread = append(b, c.unread...)

	return nil
}
