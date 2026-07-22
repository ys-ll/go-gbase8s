// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package biz

import (
	"gitee.com/GBase8s/go-gbase8s/internal/protocol"
	"gitee.com/GBase8s/go-gbase8s/internal/protocol/bidir"
	"gitee.com/GBase8s/go-gbase8s/internal/protocol/cs"
	"gitee.com/GBase8s/go-gbase8s/internal/transport"
	"gitee.com/GBase8s/go-gbase8s/internal/util"
)

type RawQuery struct {
	executor PipeExecutor
	op       util.ErrCtx
}

func NewRawQuery(conn transport.Transport) *RawQuery {
	return &RawQuery{
		executor: NewPipeline(conn),
		op:       util.Op("raw_query_handle"),
	}
}

// 仅支持单条数据的查询， 多条走prepare逻辑
func (r *RawQuery) Handle(sql string) ([][]byte, error) {
	resp, err := r.executor.Execute(
		cs.NewCommandMsg(sql),
		cs.NewNdescribeMsg(),
		// cs.NewRetTypeMsg(Fields),
		cs.NewExselectMsg(),
		cs.NewReleaseMsg(),
		bidir.NewEof(),
	)
	if err != nil {
		return nil, r.op.Wrap(util.KindProtocol, "failed to execute query", err)
	}

	var descResp *protocol.DescResponse
	var tupleResp *protocol.TupleList
	for _, response := range resp {
		switch r := response.(type) {
		case *protocol.DescResponse:
			descResp = r
		case *protocol.TupleList:
			tupleResp = r
		default:
			continue
		}
	}
	if descResp != nil && tupleResp != nil {
		var res [][]byte
		for _, v := range descResp.Fields {
			res = append(res, tupleResp.Tuples[0].FieldsData[v.Offset:v.Offset+v.Len])
		}
		return res, nil
	} else {
		return nil, r.op.New(util.KindTypeMismatch, "unexpected response type, expected *DescResponse or *TupleList")
	}
}
