// query.go
package biz

import (
	"github.com/maktub/go-gbase8s/internal/protocol"
	"github.com/maktub/go-gbase8s/internal/protocol/bidir"
	"github.com/maktub/go-gbase8s/internal/protocol/cs"
	"github.com/maktub/go-gbase8s/internal/util"
)

type RawQuery struct {
	Conn util.Transport
}

// 仅支持单条数据的查询， 多条走prepare逻辑
func (r *RawQuery) Handle(sql string) ([][]byte, error) {
	resp, err := NewPipeline(r.Conn).Execute(
		ComposeMessages(
			cs.NewCommandMsg(sql),
			cs.NewNdescribeMsg(),
			// cs.NewRetTypeMsg(Fields),
			cs.NewExselectMsg(),
			cs.NewReleaseMsg(),
			bidir.NewEof(),
		),
		[]ResponseHandler{
			expectDescribe(),
			expectTuple(),
			expectDone(),
			expectCost(),
			expectEof(),
		},
	)
	if err != nil {
		return nil, util.Wrap("raw_query_handle", util.KindProtocol, "failed to execute query", err, false, nil)
	}
	if len(resp) == 0 {
		return nil, util.New("raw_query_handle", util.KindProtocol, "empty response array")
	}
	descResp, ok := resp[0].(*protocol.DescResponse)
	if !ok {
		return nil, util.New("raw_query_handle", util.KindTypeMismatch,
			"unexpected response type, expected []*protocol.TupleResponse")
	}
	tupleResp, ok := resp[1].(*protocol.TupleList)
	if !ok {
		return nil, util.New("raw_query_handle", util.KindTypeMismatch,
			"unexpected response type, expected []*protocol.TupleResponse")
	}
	var res [][]byte
	for _, v := range descResp.Fields {
		res = append(res, tupleResp.Tuples[0].FieldsData[v.Offset:v.Offset+v.Len])
	}
	return res, nil
}
