// rollback.go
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
	err := NewPipeline(r.Conn).ExecuteSimple(
		ComposeMessages(
			cs.NewRbworkMsg(),
			bidir.NewEof(),
		),
		[]ResponseHandler{
			expectXactStat(),
			expectEof(),
		},
	)
	if err != nil {
		return util.Wrap("rollback_handle", util.KindProtocol,
			"failed to execute rollback", err, false, nil)
	}
	return nil
}
