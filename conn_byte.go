package gbase8s

import (
	"fmt"
	"io"
	"time"
)

// WriteMessage sends a message over the Connection.
func (c *Connection) WriteMessage(msg []byte) error {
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

func (c *Connection) ReadN(n int) ([]byte, error) {
	if n <= 0 {
		return []byte{}, nil
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.cfg.ReadTimeout != 0 {
		if err := c.conn.SetReadDeadline(time.Now().Add(c.cfg.ReadTimeout)); err != nil {
			return nil, fmt.Errorf("failed to set read deadline: %w", err)
		}
	}
	buf := make([]byte, n)
	if _, err := io.ReadFull(c.reader, buf); err != nil {
		return nil, fmt.Errorf("failed to read %d bytes: %w", n, err)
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
			return fmt.Errorf("failed to set read deadline: %w", err)
		}
	}
	if _, err := io.ReadFull(c.reader, buf); err != nil {
		return fmt.Errorf("failed to read into buffer: %w", err)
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
			return nil, fmt.Errorf("failed to set read deadline: %w", err)
		}
	}
	data, err := c.reader.Peek(n)
	if err != nil {
		return nil, fmt.Errorf("failed to peek %d bytes: %w", n, err)
	}
	return data, nil
}
