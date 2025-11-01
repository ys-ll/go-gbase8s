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
	conn, err := newConnection(c.cfg, c)
	if err != nil {
		return nil, err
	}

	// Connect to Server  DialFunc
	err = conn.connectWithContext(ctx)
	if err != nil {
		return nil, err
	}

	return conn, nil
}
