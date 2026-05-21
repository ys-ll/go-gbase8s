// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package gbase8s

import (
	"context"
	"database/sql/driver"
	"errors"
	"fmt"
	"testing"
)

func TestGBase8sDriverOpenConnector(t *testing.T) {
	t.Run("parse dsn failed", func(t *testing.T) {
		d := gbase8sDriver{}

		_, err := d.OpenConnector(":::invalid:::")

		if err == nil {
			t.Fatal("expected error")
		}
	})

	t.Run("success", func(t *testing.T) {
		d := gbase8sDriver{}

		connector, err := d.OpenConnector(
			fmt.Sprintf("gbase8s://%s:%s@127.0.0.1:9088/testdb1", testUser, testPwd),
		)

		if err != nil {
			t.Fatalf("case:oc:success unexpected err: %v", err)
		}

		if connector == nil {
			t.Fatal("case:oc:success expected connector")
		}
	})
}

func TestGBase8sDriverOpen(t *testing.T) {
	oldConnect := connectorConnect
	defer func() {
		connectorConnect = oldConnect
	}()

	t.Run("open connector failed", func(t *testing.T) {
		d := gbase8sDriver{}

		_, err := d.Open(":::invalid:::")

		if err == nil {
			t.Fatal("oc expected error")
		}
	})

	t.Run("connect failed", func(t *testing.T) {
		expected := errors.New("connect failed")

		connectorConnect = func(c *connector, ctx context.Context) (driver.Conn, error) {
			return nil, expected
		}

		d := gbase8sDriver{}

		_, err := d.Open(
			fmt.Sprintf("gbase8s://%s:%s@127.0.0.1:9088/testdb2", testUser, testPwd),
		)

		if !errors.Is(err, expected) {
			t.Fatalf("want %v got %v", expected, err)
		}
	})

	t.Run("success", func(t *testing.T) {
		connectorConnect = func(c *connector, ctx context.Context) (driver.Conn, error) {
			return &connection{}, nil
		}

		d := gbase8sDriver{}

		conn, err := d.Open(
			fmt.Sprintf("gbase8s://%s:%s@127.0.0.1:9088/testdb0", testUser, testPwd),
		)

		if err != nil {
			t.Fatalf("case:do:success unexpected err: %v", err)
		}

		if conn == nil {
			t.Fatal("case:do:success expected conn")
		}
	})
}

func TestNewConnector(t *testing.T) {
	t.Run("nil config", func(t *testing.T) {
		_, err := NewConnector(nil)

		if err == nil {
			t.Fatal("expected error")
		}

		if err.Error() != "gbase8s: config must not be nil" {
			t.Fatalf("unexpected err: %v", err)
		}
	})

	t.Run("success", func(t *testing.T) {
		cfg := &Config{
			Addr:   "127.0.0.1:9088",
			DBName: "testdb",
			User:   "test",
			Passwd: "test",
		}

		connectorIface, err := NewConnector(cfg)

		if err != nil {
			t.Fatalf("unexpected err: %v", err)
		}

		if connectorIface == nil {
			t.Fatal("case:nc:success expected connector")
		}

		c, ok := connectorIface.(*connector)
		if !ok {
			t.Fatal("case:nc:success expected *connector")
		}

		if c.cfg == cfg {
			t.Fatal("case:nc:success config should be cloned")
		}
	})

}
