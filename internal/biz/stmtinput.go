package biz

import (
	"fmt"

	"github.com/maktub/go-gbase8s/internal/protocol"
	"github.com/maktub/go-gbase8s/internal/protocol/bidir"
	"github.com/maktub/go-gbase8s/internal/protocol/cs"
	"github.com/maktub/go-gbase8s/internal/util"
)

type StmtInput struct {
	Conn util.Transport
}

func (s *StmtInput) Handle(stmtID uint16) (*protocol.IdescResponse, error) {
	resp, err := NewPipeline(s.Conn).Execute(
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
		return nil, fmt.Errorf("stmt input: failed to execute pipeline: %w", err)
	}

	if len(resp) == 0 {
		return nil, fmt.Errorf("stmt input: empty response array")
	}
	idescResp, ok := resp[0].(*protocol.IdescResponse)
	if !ok {
		return nil, fmt.Errorf("stmt input: unexpected response type, expected *protocol.IdescResponse")
	}
	return idescResp, nil
}
