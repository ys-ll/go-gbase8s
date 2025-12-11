// execute.go
package biz

import (
	"github.com/maktub/go-gbase8s/internal/protocol"
	"github.com/maktub/go-gbase8s/internal/protocol/bidir"
	"github.com/maktub/go-gbase8s/internal/protocol/cs"
	"github.com/maktub/go-gbase8s/internal/util"
)

type Execute struct {
	Conn util.Transport
}

func (e *Execute) Handle(stmtID uint16, desc *protocol.IdescResponse, args []any) (*protocol.DoneResponse, error) {
	resp, err := NewPipeline(e.Conn).Execute(
		ComposeMessages(
			cs.NewIdMsg(stmtID),
			cs.NewBindMsg(args, desc),
			cs.NewBBindMsg(args, desc),
			cs.NewExecuteMsg(),
			bidir.NewEof(),
		),

		[]ResponseHandler{
			expectInsertDone(),
			expectDone(),
			expectCost(),
			expectEof(),
		},
	)
	if err != nil {
		return nil, util.Wrap("execute_handle", util.KindProtocol,
			"failed to execute pipeline", err, false, map[string]interface{}{
				"stmt_id": stmtID,
			})
	}
	if len(resp) == 0 {
		return nil, util.New("execute_handle", util.KindProtocol,
			"empty response array")
	}

	for _, response := range resp {
		switch r := response.(type) {
		case *protocol.DoneResponse:
			return r, nil
		default:
			continue
		}
	}
	return nil, util.Newf("execute_handle", util.KindTypeMismatch, "expected *protocol.DoneResponse")
}
