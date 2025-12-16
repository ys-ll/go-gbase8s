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

func (e *Execute) Handle(stmtID uint16, desc *protocol.IdescResponse, args []any) (affectedRow int64, insertId int64, err error) {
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
			expectXactStat(), // todo  新的mysql模式乱七八糟的
			expectDone(),
			expectCost(),
			expectEof(),
		},
	)
	if err != nil {
		err = util.Wrap("execute_handle", util.KindProtocol, "failed to execute pipeline", err, false, map[string]interface{}{
			"stmt_id": stmtID,
		})
		return
	}
	if len(resp) == 0 {
		err = util.New("execute_handle", util.KindProtocol, "empty response array")
		return
	}

	var refSerialID, serialID int64
	for _, response := range resp {
		switch r := response.(type) {
		case *protocol.InsertDoneResponse:
			refSerialID = int64(r.RefSerialID)
		case *protocol.DoneResponse:
			affectedRow = int64(r.Rows)
			serialID = int64(r.SerialID)
		default:
			continue
		}
	}
	if refSerialID != 0 {
		insertId = refSerialID
	} else {
		insertId = serialID
	}
	return
}
