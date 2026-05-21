// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package gbase8s

import (
	"context"
	"database/sql/driver"
	"errors"
	"testing"
)

func TestNewConnectorInternal(t *testing.T) {
	cfg := &Config{
		Addr:   "127.0.0.1:9088",
		DBName: "testdb",
		User:   "test",
		Passwd: "test",
	}

	c := newConnector(cfg)

	if c == nil {
		t.Fatal("expected connector")
	}

	if c.cfg != cfg {
		t.Fatal("config not assigned")
	}
}

func TestConnectorDriver(t *testing.T) {
	c := &connector{}

	d := c.Driver()

	if d == nil {
		t.Fatal("expected driver")
	}

	if _, ok := d.(*gbase8sDriver); !ok {
		t.Fatalf("unexpected driver type: %T", d)
	}
}

func TestConnectorConnect(t *testing.T) {
	old := connectorConnect

	defer func() {
		connectorConnect = old
	}()

	t.Run("connect failed", func(t *testing.T) {
		expected := errors.New("connect failed")

		connectorConnect = func(c *connector, ctx context.Context) (driver.Conn, error) {
			return nil, expected
		}

		c := &connector{
			cfg: &Config{},
		}

		conn, err := c.Connect(context.Background())

		if !errors.Is(err, expected) {
			t.Fatalf("want %v got %v", expected, err)
		}

		if conn != nil {
			t.Fatal("expected nil conn")
		}
	})

	t.Run("connect success", func(t *testing.T) {
		expectedConn := &connection{}

		connectorConnect = func(c *connector, ctx context.Context) (driver.Conn, error) {
			return expectedConn, nil
		}

		c := &connector{
			cfg: &Config{},
		}

		conn, err := c.Connect(context.Background())

		if err != nil {
			t.Fatalf("unexpected err: %v", err)
		}

		if conn != expectedConn {
			t.Fatal("unexpected conn")
		}
	})
}
