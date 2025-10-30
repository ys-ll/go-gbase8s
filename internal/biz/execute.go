package biz

import (
	"fmt"

	"github.com/maktub/go-gbase8s/internal"
	"github.com/maktub/go-gbase8s/internal/protocol"
	"github.com/maktub/go-gbase8s/internal/protocol/bidir"
	"github.com/maktub/go-gbase8s/internal/protocol/cs"
)

type Execute struct {
	Conn internal.Transport
}

func (e *Execute) Handle(stmtID uint16) (*protocol.DoneResponse, error) {
	return e.HandleBind(stmtID, nil, nil)
}

func (e *Execute) HandleBind(stmtID uint16, fieldInfo []protocol.IdescFieldInfo, args []any) (*protocol.DoneResponse, error) {
	resp, err := NewPipeline(e.Conn).Execute(
		ComposeMessages(
			cs.NewIdMsg(stmtID),
			cs.NewBindMsg(fieldInfo, args), // bind 内部判断是否添加
			cs.NewExecuteMsg(),
			bidir.NewEof(),
		),

		[]ResponseHandler{
			expectOptIndoneAndDoneCostEof(),
		},
	)
	if err != nil {
		return nil, fmt.Errorf("execute: failed to execute pipeline: %w", err)
	}
	if len(resp) == 0 {
		return nil, fmt.Errorf("execute: empty response array")
	}
	responseMap, ok := resp[0].(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("execute: unexpected response type at index 0, expected map[string]interface{}, got %T", resp[0])
	}
	doneRespInterface, exists := responseMap["done"]
	if !exists {
		return nil, fmt.Errorf("execute: 'done' key not found in response map")
	}
	doneResp, ok := doneRespInterface.(*protocol.DoneResponse)
	if !ok {
		return nil, fmt.Errorf("execute: unexpected response type for 'done' key, expected *protocol.DoneResponse, got %T", doneRespInterface)
	}
	return doneResp, nil
}
