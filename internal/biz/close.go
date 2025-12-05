// close.go
package biz

import (
	"github.com/maktub/go-gbase8s/internal/protocol/bidir"
	"github.com/maktub/go-gbase8s/internal/protocol/cs"
	"github.com/maktub/go-gbase8s/internal/util"
)

type Close struct {
	Conn util.Transport
}

func (c *Close) Handle(stmtID uint16) error {
	err := NewPipeline(c.Conn).ExecuteSimple(
		ComposeMessages(
			cs.NewIdMsg(stmtID),
			cs.NewCloseMsg(),
			bidir.NewEof(),
		),
		[]ResponseHandler{
			expectEof(),
		},
	)
	if err != nil {
		return util.Wrap("close_handle", util.KindProtocol,
			"failed to execute close statement", err, false, map[string]interface{}{
				"stmt_id": stmtID,
			})
	}
	return nil
}
