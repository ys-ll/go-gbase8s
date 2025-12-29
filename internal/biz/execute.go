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

// insertdone + xactstat + done + cost + eof
func (e *Execute) Handle(stmtID uint16, desc *protocol.IdescResponse, args []any) (affectedRow int64, insertId int64, err error) {
	cbackFunc := func(str string) (string, error) {
		return (&largeData{Conn: e.Conn}).handleBlob(str)

	}

	resp, err := NewPipeline(e.Conn).Execute(
		cs.NewIdMsg(stmtID),
		cs.NewBindMsg(args, desc, cbackFunc),
		cs.NewBBindMsg(args, desc),
		cs.NewExecuteMsg(),
		bidir.NewEof(),
	)
	if err != nil {
		err = util.Wrap("execute_handle", util.KindProtocol, "failed to execute pipeline", err)
		return
	}
	var refSerialID, serialID int64
	for _, response := range resp {
		switch r := response.(type) {
		case *protocol.InsertDoneResponse:
			refSerialID = int64(r.RefSerialID)
			if refSerialID == 0 {
				refSerialID = int64(r.SerialID)
			}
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
