// stmtinput.go
package biz

import (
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
		return nil, util.Wrap("stmt_input_handle", util.KindProtocol,
			"failed to execute pipeline", err, false, map[string]interface{}{
				"stmt_id": stmtID,
			})
	}

	if len(resp) == 0 {
		return nil, util.New("stmt_input_handle", util.KindProtocol,
			"empty response array")
	}
	idescResp, ok := resp[0].(*protocol.IdescResponse)
	if !ok {
		return nil, util.Newf("stmt_input_handle", util.KindTypeMismatch,
			"unexpected response type, expected *protocol.IdescResponse, got %T", resp[0])
	}
	return idescResp, nil
}
