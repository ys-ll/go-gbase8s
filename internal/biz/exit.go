// exit.go
package biz

import (
	"github.com/maktub/go-gbase8s/internal/protocol/bidir"
	"github.com/maktub/go-gbase8s/internal/util"
)

type Exits struct {
	Conn util.Transport
}

func (e *Exits) Handle() error {
	err := NewPipeline(e.Conn).ExecuteSimple(
		ComposeMessages(
			bidir.NewExit(),
		),
		[]ResponseHandler{
			expectExit(),
		},
	)
	if err != nil {
		return util.Wrap("exit_handle", util.KindProtocol,
			"failed to execute exit", err, false, nil)
	}
	return nil
}
