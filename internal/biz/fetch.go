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

// tuple + done	+ cost + eof
func (f *Fetch) Handle(stmtID uint16, desc *protocol.DescResponse) ([]*protocol.TupleResponse, error) {
	// Validate input parameters
	if desc == nil {
		return nil, util.New("fetch_handle", util.KindProtocol, "description response cannot be nil")
	}
	resp, err := NewPipeline(f.Conn).Execute(
		cs.NewIdMsg(stmtID),
		cs.NewRetTypeMsg(desc.Fields),
		cs.NewNfetchMsg(desc.TupleSize),
		bidir.NewEof(),
	)
	if err != nil {
		return nil, util.Wrap("fetch_handle", util.KindProtocol, "failed to execute fetch pipeline",
			err, false, map[string]interface{}{
				"stmt_id":     stmtID,
				"field_count": len(desc.Fields),
				"tuple_size":  desc.TupleSize,
			})
	}

	for _, response := range resp {
		switch r := response.(type) {
		case *protocol.TupleList:
			if r.Tuples == nil {
				return []*protocol.TupleResponse{}, nil
			}
			return r.Tuples, nil
		default:
			continue
		}
	}

	return []*protocol.TupleResponse{}, nil
}
