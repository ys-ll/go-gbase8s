package gbase8s

import (
	"context"
	"database/sql"
	"database/sql/driver"
)

const driverName = "gbase8snew" //todo

type Gbase8sDriver struct{}

func init() {
	if driverName != "" {
		sql.Register(driverName, &Gbase8sDriver{})
	}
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
