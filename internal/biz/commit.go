package biz

import (
	"github.com/maktub/go-gbase8s/internal/protocol/bidir"
	"github.com/maktub/go-gbase8s/internal/protocol/cs"
	"github.com/maktub/go-gbase8s/internal/util"
)

type Commit struct {
	Conn util.Transport
}

func (c *Commit) Handle() error {
	return NewPipeline(c.Conn).ExecuteSimple(
		ComposeMessages(
			cs.NewCmmtworkMsg(),
			bidir.NewEof(),
		),
		[]ResponseHandler{
			expectXactStat(),
			expectEof(),
		},
	)
}
