package biz

import (
	"fmt"

	"github.com/maktub/go-gbase8s/internal"
	"github.com/maktub/go-gbase8s/internal/protocol"
	"github.com/maktub/go-gbase8s/internal/protocol/bidir"
	"github.com/maktub/go-gbase8s/internal/protocol/cs"
)

type ExecInput struct {
	Conn internal.Transport
}

func (e *ExecInput) Handle(stmtID uint16) (*protocol.IdescResponse, error) {
	resp, err := NewPipeline(e.Conn).Execute(
		ComposeMessages(
			cs.NewIdMsg(stmtID),
			cs.NewCidescribeMsg(),
			bidir.NewEof(),
		),

		[]ResponseHandler{
			expectIdescribe(),
			expectEof(),
		},
	)
	if err != nil {
		return nil, fmt.Errorf("exec input: failed to execute pipeline: %w", err)
	}

	if len(resp) == 0 {
		return nil, fmt.Errorf("exec input: empty response array")
	}
	idescResp, ok := resp[0].(*protocol.IdescResponse)
	if !ok {
		return nil, fmt.Errorf("exec input: unexpected response type, expected *protocol.IdescResponse")
	}
	return idescResp, nil
}
