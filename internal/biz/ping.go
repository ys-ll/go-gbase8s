// ping.go
package biz

import (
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
	_, _, err := prepare.Handle(pingMsg)
	if err != nil {
		return util.Wrap("ping_handle", util.KindProtocol,
			"ping write failed", err, false, nil)
	}
	return nil
}
