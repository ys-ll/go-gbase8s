package biz

import (
	"github.com/maktub/go-gbase8s/internal/protocol/bidir"
	"github.com/maktub/go-gbase8s/internal/protocol/cs"
	"github.com/maktub/go-gbase8s/internal/util"
)

type Rollback struct {
	Conn util.Transport
}

func (r *Rollback) Handle() error {
	return NewPipeline(r.Conn).ExecuteSimple(
		ComposeMessages(
			cs.NewRbworkMsg(),
			bidir.NewEof(),
		),
		[]ResponseHandler{
			expectXactStat(),
			expectEof(),
		},
	)
}
