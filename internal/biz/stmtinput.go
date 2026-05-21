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

type StmtInput struct {
	Executor PipeExecutor
}

func NewStmtInput(conn util.Transport) *StmtInput {
	return &StmtInput{
		Executor: NewPipeline(conn),
	}
}

// idescribe + eof
func (s *StmtInput) Handle(stmtID uint16) (*protocol.IdescResponse, error) {
	resp, err := s.Executor.Execute(
		cs.NewIdMsg(stmtID),
		cs.NewCidescribeMsg(),
		bidir.NewEof(),
	)
	if err != nil {
		return nil, util.Wrap("stmt_input_handle", util.KindProtocol, "failed to execute pipeline", err)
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
		return nil, util.New("stmt_input_handle", util.KindTypeMismatch, "unexpected response type, expected []*protocol.IdescResponse")
	}
	return idescResp, nil
}
