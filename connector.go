// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package gbase8s

import (
	"context"
	"database/sql/driver"
)

type connector struct {
	cfg *Config
}

func newConnector(cfg *Config) *connector {
	return &connector{
		cfg: cfg,
	}
}

func (c *connector) Driver() driver.Driver {
	return &Gbase8sDriver{}
}

func (c *connector) Connect(ctx context.Context) (driver.Conn, error) {
	conn := newConnection(c)

	// Connect to Server
	err := conn.connectWithContext(ctx)
	if err != nil {
		return nil, err
	}
	return conn, nil
}
