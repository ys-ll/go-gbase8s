package biz

import (
	"fmt"

	"github.com/maktub/go-gbase8s/internal"
	"github.com/maktub/go-gbase8s/internal/protocol"
	"github.com/maktub/go-gbase8s/internal/protocol/bidir"
	"github.com/maktub/go-gbase8s/internal/protocol/cs"
)

type Fetch struct {
	Conn internal.Transport
}

func (f *Fetch) Handle(stmtID uint16, data []protocol.DescFieldInfo) ([]*protocol.TupleResponse, error) {
	resp, err := NewPipeline(f.Conn).Execute(
		ComposeMessages(
			cs.NewIdMsg(stmtID),
			cs.NewRetTypeMsg(data),
			cs.NewNfetchMsg(),
			bidir.NewEof(),
		),

		[]ResponseHandler{
			expectTuple(),
			expectOptIndoneAndDoneCostEof(),
		},
	)
	if err != nil {
		return nil, fmt.Errorf("tuple: failed to execute pipeline: %w", err)
	}

	if len(resp) == 0 {
		return nil, fmt.Errorf("tuple: empty response array")
	}
	tupleResp, ok := resp[0].([]*protocol.TupleResponse)
	if !ok {
		return nil, fmt.Errorf("tuple: unexpected response type, expected *protocol.TupleResponse")
	}
	return tupleResp, nil
}
