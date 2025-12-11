// fetch.go
package biz

import (
	"github.com/maktub/go-gbase8s/internal/protocol"
	"github.com/maktub/go-gbase8s/internal/protocol/bidir"
	"github.com/maktub/go-gbase8s/internal/protocol/cs"
	"github.com/maktub/go-gbase8s/internal/util"
)

type Fetch struct {
	Conn util.Transport
}

func (f *Fetch) Handle(stmtID uint16, desc *protocol.DescResponse) ([]*protocol.TupleResponse, error) {
	resp, err := NewPipeline(f.Conn).Execute(
		ComposeMessages(
			cs.NewIdMsg(stmtID),
			cs.NewRetTypeMsg(desc.Fields),
			cs.NewNfetchMsg(desc.TupleSize),
			bidir.NewEof(),
		),

		[]ResponseHandler{
			expectTuple(),
			expectDone(),
			expectCost(),
			expectEof(),
		},
	)
	if err != nil {
		return nil, util.Wrap("fetch_handle", util.KindProtocol,
			"failed to execute pipeline", err, false, map[string]interface{}{
				"stmt_id": stmtID,
			})
	}

	if len(resp) == 0 {
		return nil, util.New("fetch_handle", util.KindProtocol, "empty response array")
	}
	tupleResp, ok := resp[0].(*protocol.TupleList)
	if !ok {
		return nil, util.New("fetch_handle", util.KindTypeMismatch,
			"unexpected response type, expected []*protocol.TupleResponse")
	}
	return tupleResp.Tuples, nil
}
