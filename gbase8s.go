// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package gbase8s

import (
	"context"
	"database/sql"
	"database/sql/driver"
)

const driverName = "gbase8s"

var (
	_ driver.Driver        = (*gbase8sDriver)(nil)
	_ driver.DriverContext = (*gbase8sDriver)(nil)
)

type gbase8sDriver struct{}

func init() {
	sql.Register(driverName, &gbase8sDriver{})
}

func (g gbase8sDriver) OpenConnector(dsn string) (driver.Connector, error) {
	cfg, err := parseDSN(dsn)
	if err != nil {
		return nil, err
	}

	return newConnector(cfg), nil
}

func (g gbase8sDriver) Open(dsn string) (driver.Conn, error) {
	connector, err := g.OpenConnector(dsn)
	if err != nil {
		return nil, err
	}

	return connector.Connect(context.Background())
}

func NewConnector(cfg *Config) (driver.Connector, error) {
	if cfg == nil {
		return nil, ErrNilConfig
	}

	cfg = cfg.Clone()

	return newConnector(cfg), nil
}
