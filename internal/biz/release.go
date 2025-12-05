// release.go
package biz

import (
	"github.com/maktub/go-gbase8s/internal/protocol/bidir"
	"github.com/maktub/go-gbase8s/internal/protocol/cs"
	"github.com/maktub/go-gbase8s/internal/util"
)

type Release struct {
	Conn util.Transport
}

func (r *Release) Handle(stmtID uint16) error {
	err := NewPipeline(r.Conn).ExecuteSimple(
		ComposeMessages(
			cs.NewIdMsg(stmtID),
			cs.NewReleaseMsg(),
			bidir.NewEof(),
		),
		[]ResponseHandler{
			expectEof(),
		},
	)
	if err != nil {
		return util.Wrap("release_handle", util.KindProtocol,
			"failed to execute release", err, false, map[string]interface{}{
				"stmt_id": stmtID,
			})
	}
	return nil
}
