package biz

import (
	"fmt"
	"github.com/maktub/go-gbase8s/internal/util"
)

const pingMsg = "select 1 from dual"

type Ping struct {
	Conn util.Transport
}

func (p *Ping) Handle() error {
	prepare := Prepare{
		Conn: p.Conn,
	}
	_, err := prepare.Handle(pingMsg)
	if err != nil {
		return fmt.Errorf("ping write failed: %w", err)
	}
	return err
}
