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

type Query struct {
	executor    PipeExecutor
	op          util.ErrCtx
	LargeWriter func(string) ([]byte, error)
}

func NewQuery(conn transport.Transport, writer func(string) ([]byte, error)) *Query {
	return &Query{
		executor:    NewPipeline(conn),
		LargeWriter: writer,
		op:          util.Op("query_handle"),
	}
}

func (q *Query) Handle(stmtID uint16, idesc *protocol.IdescResponse, args []any) (desc *protocol.DescResponse, err error) {
	cbackFunc := func(str string) ([]byte, error) {
		return q.LargeWriter(str)
	}
	resp, err := q.executor.Execute(
		cs.NewIdMsg(stmtID),
		cs.NewCurnameMsg(),
		cs.NewBindMsg(args, idesc, cbackFunc),
		cs.NewOpenMsg(),
		bidir.NewEof(),
	)
	if err != nil {
		return nil, q.op.Wrap(util.KindProtocol, "failed to execute query", err)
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
