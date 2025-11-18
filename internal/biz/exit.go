package biz

import (
	"github.com/maktub/go-gbase8s/internal/protocol/bidir"
	"github.com/maktub/go-gbase8s/internal/util"
)

type Exits struct {
	Conn util.Transport
}

func (e *Exits) Handle() error {
	return NewPipeline(e.Conn).ExecuteSimple(
		ComposeMessages(
			bidir.NewExit(),
			// bidir.NewEof(),
		),
		[]ResponseHandler{
			expectExit(),
		},
	)
}
