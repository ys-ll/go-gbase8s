// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package biz

import (
	"gitee.com/GBase8s/go-gbase8s/internal/protocol"
	"gitee.com/GBase8s/go-gbase8s/internal/protocol/bidir"
	"gitee.com/GBase8s/go-gbase8s/internal/protocol/cs"
	"gitee.com/GBase8s/go-gbase8s/internal/util"
)

type Fetch struct {
	Executor PipeExecutor
}

func NewFetch(conn util.Transport) *Fetch {
	return &Fetch{
		Executor: NewPipeline(conn),
	}
}

// tuple + done	+ cost + eof
func (f *Fetch) Handle(stmtID uint16, desc *protocol.DescResponse) ([]*protocol.TupleResponse, error) {
	// Validate input parameters
	if desc == nil {
		return nil, util.New("fetch_handle", util.KindProtocol, "description response cannot be nil")
	}
	resp, err := f.Executor.Execute(
		cs.NewIdMsg(stmtID),
		cs.NewRetTypeMsg(desc.Fields),
		cs.NewNfetchMsg(desc.TupleSize),
		bidir.NewEof(),
	)
	if err != nil {
		return nil, util.Wrap("fetch_handle", util.KindProtocol, "failed to execute fetch pipeline", err)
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
