// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package gbase8s

import (
	"context"
	"database/sql"
	"database/sql/driver"

	"github.com/maktub/go-gbase8s/internal/protocol"
)

const driverName = "gbase8snew"

type Gbase8sDriver struct{}

func init() {
	if driverName != "" {
		sql.Register(driverName, &Gbase8sDriver{})
	}
	protocol.InitGbaseGoTrace()
}

func (g Gbase8sDriver) OpenConnector(dsn string) (driver.Connector, error) {
	cfg, err := ParseDSN(dsn)
	if err != nil {
		return nil, err
	}
	return newConnector(cfg), nil
}

func (g Gbase8sDriver) Open(dsn string) (driver.Conn, error) {
	connector, err := g.OpenConnector(dsn)
	if err != nil {
		return nil, err
	}
	return connector.Connect(context.Background())
}

func NewConnector(cfg *Config) (driver.Connector, error) {
	cfg = cfg.Clone()
	return newConnector(cfg), nil
}
