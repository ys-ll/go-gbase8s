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
			expectOptIndoneAndDoneCostEof(),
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
	responseMap, ok := resp[0].(map[string]interface{})
	if !ok {
		return nil, util.Newf("execute_handle", util.KindTypeMismatch,
			"unexpected response type at index 0, expected map[string]interface{}, got %T", resp[0])
	}
	doneRespInterface, exists := responseMap["done"]
	if !exists {
		return nil, util.New("execute_handle", util.KindProtocol,
			"'done' key not found in response map")
	}
	doneResp, ok := doneRespInterface.(*protocol.DoneResponse)
	if !ok {
		return nil, util.Newf("execute_handle", util.KindTypeMismatch,
			"unexpected response type for 'done' key, expected *protocol.DoneResponse, got %T", doneRespInterface)
	}
	return doneResp, nil
}
