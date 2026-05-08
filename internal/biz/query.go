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

type Query struct {
	Conn util.Transport
}

// describe + eof
func (q *Query) Handle(stmtID uint16, idesc *protocol.IdescResponse, args []any) (desc *protocol.DescResponse, err error) {
	cbackFunc := func(str string) ([]byte, error) {
		return (&LargeData{Conn: q.Conn}).HandleWriteData(str)
	}
	resp, err := NewPipeline(q.Conn).Execute(
		cs.NewIdMsg(stmtID),
		cs.NewCurnameMsg(),
		cs.NewBindMsg(args, idesc, cbackFunc),
		cs.NewOpenMsg(),
		bidir.NewEof(),
	)
	if err != nil {
		return nil, util.Wrap("query_handle", util.KindProtocol, "failed to execute query", err)
	}
	for _, response := range resp {
		switch r := response.(type) {
		case *protocol.DescResponse:
			desc = r
		default:
			continue
		}
	}
	return
}
