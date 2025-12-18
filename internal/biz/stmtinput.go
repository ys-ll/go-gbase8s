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

// idescribe + eof
func (s *StmtInput) Handle(stmtID uint16) (*protocol.IdescResponse, error) {
	resp, err := NewPipeline(s.Conn).Execute(
		cs.NewIdMsg(stmtID),
		cs.NewCidescribeMsg(),
		bidir.NewEof(),
	)
	if err != nil {
		return nil, util.Wrap("stmt_input_handle", util.KindProtocol,
			"failed to execute pipeline", err, false, map[string]interface{}{
				"stmt_id": stmtID,
			})
	}

	var idescResp *protocol.IdescResponse
	for _, response := range resp {
		switch r := response.(type) {
		case *protocol.IdescResponse:
			idescResp = r
		default:
			continue
		}
	}
	if idescResp == nil {
		return nil, util.New("stmt_input_handle", util.KindTypeMismatch,
			"unexpected response type, expected []*protocol.IdescResponse")
	}
	return idescResp, nil
}
