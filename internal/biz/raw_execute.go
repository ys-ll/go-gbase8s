// execute.go
package biz

import (
	"github.com/maktub/go-gbase8s/internal/protocol"
	"github.com/maktub/go-gbase8s/internal/protocol/bidir"
	"github.com/maktub/go-gbase8s/internal/protocol/cs"
	"github.com/maktub/go-gbase8s/internal/util"
)

type RawExecute struct {
	Conn util.Transport
}

func (r *RawExecute) Handle(sql string) (affectedRow int64, insertId int64, err error) {
	resp, err := NewPipeline(r.Conn).Execute(
		ComposeMessages(
			cs.NewCommandMsg(sql),
			cs.NewNdescribeMsg(),
			cs.NewExecuteMsg(),
			cs.NewReleaseMsg(),
			bidir.NewEof(),
		),
		[]ResponseHandler{
			expectDescribe(),
			expectInsertDone(),
			expectXactStat(),
			expectDone(),
			expectCost(),
			expectEof(),
		},
	)
	if err != nil {
		err = util.Wrap("execute_handle", util.KindProtocol, "failed to execute pipeline", err, false, nil)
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
