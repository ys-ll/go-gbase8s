// begin.go
package biz

import (
	"github.com/maktub/go-gbase8s/internal/protocol/bidir"
	"github.com/maktub/go-gbase8s/internal/protocol/cs"
	"github.com/maktub/go-gbase8s/internal/util"
)

type Begin struct {
	Conn util.Transport
}

func (b *Begin) Handle() error {
	err := NewPipeline(b.Conn).ExecuteSimple(
		ComposeMessages(
			cs.NewBeginMsg(),
			bidir.NewEof(),
		),
		[]ResponseHandler{
			expectXactStat(),
			expectEof(),
		},
	)
	if err != nil {
		return util.Wrap("begin_handle", util.KindProtocol,
			"failed to execute begin transaction", err, false, nil)
	}
	return nil
}
