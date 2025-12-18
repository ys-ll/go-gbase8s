// query.go
package biz

import (
	"github.com/maktub/go-gbase8s/internal/protocol"
	"github.com/maktub/go-gbase8s/internal/protocol/bidir"
	"github.com/maktub/go-gbase8s/internal/protocol/cs"
	"github.com/maktub/go-gbase8s/internal/util"
)

type Query struct {
	Conn util.Transport
}

// describe + eof
func (q *Query) Handle(stmtID uint16, desc *protocol.IdescResponse, args []any) error {
	err := NewPipeline(q.Conn).ExecuteSimple(
		cs.NewIdMsg(stmtID),
		cs.NewCurnameMsg(),
		cs.NewBindMsg(args, desc),
		cs.NewOpenMsg(),
		bidir.NewEof(),
	)
	if err != nil {
		return util.Wrap("query_handle", util.KindProtocol,
			"failed to execute query", err, false, map[string]interface{}{
				"stmt_id": stmtID,
			})
	}
	return nil
}
